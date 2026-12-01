package handlers

import (
	"fmt"
	"net/http"

	"github.com/AyuorusAguilar/Biscord/internal/db"
	"github.com/AyuorusAguilar/Biscord/internal/logging"
	"github.com/AyuorusAguilar/Biscord/internal/state"
)

func PostMessage(w http.ResponseWriter, r *http.Request, s state.State) {
	userID, err := getId(w, r, s)
	if err != nil {
		return /* getId already handled the error */
	}
	// Reading request or whatever idk im tired of this stuff
	type expectedRequestBody struct {
		Channel   int64  `json:"channel"`
		ReciverID int64  `json:"userid"`
		Content   string `json:"content"`
	}
	var req expectedRequestBody
	if UnmarshallJson(r.Body, &req) != nil {
		logging.InnerLog("Error! Couldn't parse request body")
		WriteError(w, 400, "Invalid Request Body")
		return
	}
	// Validate request
	if req.Content == "" {
		logging.InnerLog("Error! One or more request fields are empty")
		WriteError(w, 400, "Invalid Request Body: One or more request fields are empty")
		return
	}
	if req.Channel == 0 && req.ReciverID == 0 {
		logging.InnerLog("Error! Both channel and Id fields are empty")
		WriteError(w, 400, "Invalid Request Body: Both channel and Id fields are empty")
		return
	}
	var channelID int64 = req.Channel

	// Case: the user doesn't know the channelid because its the first message
	// in this conversation or simply doesn't know it for some reason. Ideally,
	// this block will only be executed on the first message of a conversation
	if channelID == 0 {
		id1 := userID
		id2 := req.ReciverID
		if req.ReciverID < userID {
			id1 = req.ReciverID
			id2 = userID
		}
		// To do: Get the reciver settings for new chats and if the user is blocked
		channelID, err = s.Queries.GetDMChannelIdByMembersId(r.Context(), db.GetDMChannelIdByMembersIdParams{
			User1id: id1,
			User2id: id2,
		})
		logging.InnerLog(fmt.Sprintf("channelID: %d", channelID))
		if err != nil {
			channelID, err = s.Queries.CreateChannel(r.Context(), "DM")
			logging.InnerLog(fmt.Sprintf("Created channel. ID: %d", channelID))
			if err != nil {
				logging.InnerLog(fmt.Sprintf("Error trying to create a new dmchannel: %v", err))
				WriteError(w, 500, "A truly unexpected event...")
				return
			}
			_, err := s.Queries.CreateDMChannelRegistry(r.Context(), db.CreateDMChannelRegistryParams{
				Channelid: channelID,
				User1id:   id1,
				User2id:   id2,
			})
			if err != nil {
				logging.InnerLog(fmt.Sprintf("Error trying to register the new dmchannel: %v", err))
				WriteError(w, 500, "A truly unexpected event...")
				return
			}
		}

	} /* ChannelID validated */

	chanType, err := s.Queries.GetChannelType(r.Context(), channelID)
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error trying to get the type of channel: %v", err))
		WriteError(w, 500, "A truly unexpected event...")
		return
	}
	// Current DM validations:
	// - Is the user actually a member of this channel
	if chanType == "DM" {
		members, err := s.Queries.GetDMChannelMembersIdById(r.Context(), channelID)
		if err != nil {
			logging.InnerLog(fmt.Sprintf("Error trying to get dmChannel Members: %v", err))
			WriteError(w, 400, "Invalid Request Body")
			return
		}
		if members.User1id != userID && members.User2id != userID {
			logging.InnerLog(fmt.Sprintf("Error, request user doesn't match any channel member: %v", err))
			WriteError(w, http.StatusUnauthorized, "Unauthorized Request: You are not a member of this channel")
			return
		}
		// To do: Handle Blocking
		/* id1 := userID
		id2 := members.User2id
		if members.User1id < userID {
			id1 = members.User2id
			id2 = userID
		} */
	}
	// To do: Handle groups and server channels

	// Validation done, accepting request
	msg, err := s.Queries.SendMessage(r.Context(), db.SendMessageParams{
		Senderid:  userID,
		Channelid: channelID,
		Content:   req.Content,
	})
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error registering message on database: %v\n\n%v", err, map[string]any{
			"Senderid":  userID,
			"Channelid": req.Channel,
			"Content":   req.Content,
		}))
		WriteError(w, 500, "Unexpected error")
		return
	}
	// Success
	WriteJsonResponse(w, 200, map[string]string{
		"created_at": msg.CreatedAt.String()})
}
func GetMessagesFromChannel(w http.ResponseWriter, r *http.Request, s state.State) {
	// Auth
	userID, err := getId(w, r, s)
	if err != nil {
		return /* getId already handled the error */
	}
	// Reading request
	type expectedRequestBody struct {
		Channel   int64  `json:"channel"`
	}
	var req expectedRequestBody
	if UnmarshallJson(r.Body, &req) != nil {
		logging.InnerLog("Error!")
		WriteError(w, 400, "Invalid Request Body")
		return
	}
	// Validate request
	if req.Channel == 0 {
		logging.InnerLog("Error! channel field is empty")
		WriteError(w, 400, "Invalid Request Body: Channel field is empty")
		return
	}

	var channelID int64 = req.Channel

	chanType, err := s.Queries.GetChannelType(r.Context(), channelID)
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error trying to get the type of channel: %v", err))
		WriteError(w, 400, "Invalid Request Body: Channel Does not Exist")
		return
	}
	// Current DM validations:
	// - Is the user actually a member of this channel
	if chanType == "DM" {
		members, err := s.Queries.GetDMChannelMembersIdById(r.Context(), channelID)
		if err != nil {
			logging.InnerLog(fmt.Sprintf("Error trying to get dmChannel Members: %v", err))
			WriteError(w, 400, "Invalid Request Body")
			return
		}
		if members.User1id != userID && members.User2id != userID {
			logging.InnerLog(fmt.Sprintf("Error, request user doesn't match any channel member: %v", err))
			WriteError(w, http.StatusUnauthorized, "Unauthorized Request: You are not a member of this channel")
			return
		}
	}
	// To do: Handle groups and server channels
	
	// Validation done, accepting request
	msg, err := s.Queries.GetMessagesFromChannel(r.Context(), channelID)
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error registering message on database: %v", err))
		WriteError(w, 500, "Unexpected error")
		return
	}
	// Success
	WriteJsonResponse(w, 200, msg)
}

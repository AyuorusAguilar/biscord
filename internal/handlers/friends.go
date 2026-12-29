package handlers

import (
	"fmt"
	"net/http"

	"github.com/AyuorusAguilar/Biscord/internal/db"
	"github.com/AyuorusAguilar/Biscord/internal/logging"
	"github.com/AyuorusAguilar/Biscord/internal/state"
)

// AddFriend is a handler that lets the caller add
// someone as a *friend*. At the moment there isn't
// any validation. In the future, it's going to send
// a friend *request* first.
//
// It expects a header in the following format:
// "Authorization: Bearer <jwt>"
// It expects a request body in the following format:
//
//	{
//	 "userid": int64,}
//	}
//
// It just responds a 200 OK code on success.
func AddFriend(w http.ResponseWriter, r *http.Request, s *state.State) {
	// Authentication
	userID, err := getId(w, r, s)
	if err != nil {
		return /* getId already handled the error */
	}
	// Validation
	type expectedRequestBody struct {
		Target int64 `json:"userid"`
	}
	var req expectedRequestBody
	if UnmarshallJson(r.Body, &req) != nil {
		logging.InnerLog("Error! Couldn't parse request body")
		WriteError(w, 400, "Invalid Request Body")
		return
	}
	if req.Target == userID {
		logging.InnerLog("Error target == userid")
		WriteError(w, 400, "Invalid Request Body: You can't befriend yourself silly! xP")
		return
	}
	// Processing
	user1id := userID
	user2id := req.Target

	if req.Target < userID {
		user1id = req.Target
		user2id = userID
	}
	// Querie
	_, err = s.Queries.AddFriend(r.Context(), db.AddFriendParams{
		User1id: user1id,
		User2id: user2id,
	})
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error registering friend on database: %v", err))
		WriteError(w, 500, "Unexpected error")
		return
	}
	// Success
	logging.InnerLog(fmt.Sprintf("User with id %d successfully befriended user with id %d", userID, req.Target))
	w.WriteHeader(200)
}

// DeleteFriend is a handler that deletes a *friend*
// relation for the caller.<->
//
// It expects a header in the following format:
// "Authorization: Bearer <jwt>"
// It expects a request body in the following format:
//
//	{
//	 "userid": int64,}
//	}
//
// It just responds a 200 OK code on success.
func DeleteFriend(w http.ResponseWriter, r *http.Request, s *state.State) {
	// Authentication
	userID, err := getId(w, r, s)
	if err != nil {
		return /* getId already handled the error */
	}
	// Validation
	type expectedRequestBody struct {
		Target int64 `json:"userid"`
	}
	var req expectedRequestBody
	if UnmarshallJson(r.Body, &req) != nil {
		logging.InnerLog("Error! Couldn't parse request body")
		WriteError(w, 400, "Invalid Request Body")
		return
	}
	if req.Target == userID {
		logging.InnerLog("Error target == userid")
		WriteError(w, 400, "Invalid Request Body: You can't unfriend yourself silly! xP")
		return
	}
	// Processing
	user1id := userID
	user2id := req.Target

	if req.Target < userID {
		user1id = req.Target
		user2id = userID
	}
	// Querie
	_, err = s.Queries.DeleteFriend(r.Context(), db.DeleteFriendParams{
		User1id: user1id,
		User2id: user2id,
	})
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error registering friend on database: %v", err))
		WriteError(w, 500, "Unexpected error")
		return
	}
	// Success
	logging.InnerLog(fmt.Sprintf("User with id %d successfully unfriended user with id %d", userID, req.Target))
	w.WriteHeader(200)
}

// GetFriends is a handler that returns *ALL* users
// that share a *friend* relation with the caller.
// This will likely change in the future<->
//
// It expects a header in the following format:
// "Authorization: Bearer <jwt>"
// It expects a request body in the following format:
//
//	[{
//	 "ID": int64,
//	 "Username": string,
//	 "Profilepic": {
//		 "String": String,
//		 "Valid": false, (All this field does is expressing if the other field is empty))
//	   },
//	 "CreatedAt": Date,
//	 "Channelid": {
//		 "int64": int64,
//		 "Valid": bool, (All this field does is expressing if the other field is empty)
//	   },
//	},...]
//
// It responds a 200 OK  code on success.
func GetFriends(w http.ResponseWriter, r *http.Request, s *state.State) {
	// Authentication
	userID, err := getId(w, r, s)
	if err != nil {
		return /* getId already handled the error */
	}
	// Querie
	friends, err := s.Queries.GetFriends(r.Context(), userID)
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error registering friend on database: %v", err))
		WriteError(w, 500, "Unexpected error")
		return
	}
	// Success
	logging.InnerLog(fmt.Sprintf("Successfully served friends!: %v", friends))
	WriteJsonResponse(w, 200, friends)
}

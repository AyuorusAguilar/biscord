package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/AyuorusAguilar/Biscord/internal/db"
	"github.com/AyuorusAguilar/Biscord/internal/logging"
	"github.com/AyuorusAguilar/Biscord/internal/state"
	"github.com/gorilla/websocket"
)

// PostMessage is a handler that process a message.
// If the caller provides a channel id, the message
// will simply be validated and sended to that
// channel, ignoring any provided userid from the
// caller. Either way, if the doesn't provide a
// channel-id but a user-id, the server will check
// if a channel for a dm conversation between the
// caller and the remitent already exists and if it
// doesn't, it will create it. This is useful to
// start new conversations, but it makes the call a
// litte more expensive, so you should provide a
// channel-id every time you can.<->
//
// It expects a header in the following format:
// "Authorization: Bearer <jwt>"
//
// It expects a request body in the following format:
//
//	{
//	 "channel": int64,
//	 "userid": int64,
//	 "content": string,
//	}
//
// It returns a response in the following format:
//
//	{
//	 "ID" : int64,
//	 "Senderid" : int64,
//	 "Username" : string, (This is the sender username)
//	 "Content": string,
//	 "CreatedAt": Date,
//	 "CreatedChannelId": int64 (if the call didn't create any channel, this field's value is 0)
//	}
func PostMessage(w http.ResponseWriter, r *http.Request, s state.State) {
	userID, err := getId(w, r, s)
	if err != nil {
		return /* getId already handled the error */
	}
	sender, err := s.Queries.GetUserById(r.Context(), userID) /* To do (Check error) */
	username := sender.Username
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
		logging.InnerLog(fmt.Sprintf("The requested channelID didn't exist or it wasn't provided: %d", channelID))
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
	WriteJsonResponse(w, 200, map[string]any{
		"Id":               msg.ID,
		"Senderid":         msg.Senderid,
		"SenderUsername":   username,
		"Content":          msg.Content,
		"CreatedAt":        msg.CreatedAt,
		"CreatedChannelId": channelID})
}

// GetMessagesFromChannel is a handler that returns
// *ALL* messages in a conversation. This will likely
// change in the future.<->
//
// It expects a header in the following format:
// "Authorization: Bearer <jwt>"
//
// It expects a request body in the following format:
//
//	{
//	 "channel": int64,
//	}
//
// It returns a response in the following format:
//
//	{
//	 "ID": int64,
//	 "Senderid": int64,
//	 "Username": string, (This is the sender username)
//	 "Content": string,
//	 "CreatedAt": Date,
//	}
//
// Notice the capitalization. Unlike the other
// handlers, the fields it returns have the first
// letter capitalized. This is made this way because
// sqlc return the fields from the database this way
// and changing it would add more load to the server.
func GetMessagesFromChannel(w http.ResponseWriter, r *http.Request, s state.State) {
	// Auth
	userID, err := getId(w, r, s)
	if err != nil {
		return /* getId already handled the error */
	}
	// Reading request
	type expectedRequestBody struct {
		Channel int64 `json:"channel"`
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
	msgs, err := s.Queries.GetMessagesFromChannel(r.Context(), channelID)
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error getting messages from the database: %v", err))
		WriteError(w, 500, "Unexpected error")
		return
	}
	// Success
	logging.InnerLog(fmt.Sprintf("Successfully served messages!: %v", msgs))
	WriteJsonResponse(w, 200, msgs)
}

var upgraderidk = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true /* To do: Checar "El origen" de la conexión. Lo que sea que eso signifique */
	},
} 

func ChannelWebSocket(w http.ResponseWriter, r *http.Request, s state.State) {
	// Me estaba preguntando si podía ahcer que buena parte de el código de esta función se reciclara 
	// para hacer crear websockets más fácil, pero creo que no hacer falta, ya me preocuparé por eso
	// cuando tenga que crear websockets para otra cosa. Por ahora, no creo que la vista de amigos
	// necesite uno, así que lo único que requerirá websockets serán los mensajes.

	// Autenticación
	userID, err := getId(w, r, s)
	if err != nil {
		return /* getId already handled the error */
	}
	userObj, err := s.Queries.GetUserById(r.Context(), userID) /* I don't like making queries so often, but if I make this one here, then I don't need to modify the SendMessage one to always fetch the name like GetMessagesFromChannelDoes */

	// Reading request
	type expectedRequestBody struct {
		Channel   int64  `json:"channel"`
	}
	var req expectedRequestBody
	if UnmarshallJson(r.Body, &req) != nil {
		logging.InnerLog("Error! Couldn't parse request body")
		WriteError(w, 400, "Invalid Request Body")
		return
	}

	// Validations!
	// I'm going to assume that if this query fails, it means it doesn't exist, because that was totally intentional in the postMessage endpoint, of course
	chanType, err := s.Queries.GetChannelType(r.Context(), req.Channel)
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error trying to get the type of channel: %v", err))
		WriteError(w, 500, "Error assessing the channel, you sure it exists, buddy?")
		return
	}
	// Is the user actually a member of this channel?
	if chanType == "DM" {
		members, err := s.Queries.GetDMChannelMembersIdById(r.Context(), req.Channel)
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

	// Abrimos el websoke
	websoke, err := upgraderidk.Upgrade(w, r, nil)
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Eh, parece que no se pudo actualizar la request a websocket xd: %v", err))
		return
	}
	defer websoke.Close()
	defer logging.InnerLog("Se cerró el websocket del usuario con id %d")
	logging.InnerLog("Se abrió un websocket para el usuario con id %d")

	// Manejo de los pings
	// Creo que lo normal es que los pings los envíe el servidor, pero que le den, me gusta más así.
	websoke.SetPingHandler(func(appData string) error {
		logging.InnerLog("Recibimos un ping! Al parecer el cliente sigue vivo xdxd") /* Si no borro esto, el logging se va a llenar de basura xD De todas formas tengo que actualizar todos los logs porque el paquete que había hecho es una basura y ya hice uno mejor xD así que o le prestes mucha atención a los logs por ahora xP */
		websoke.SetReadDeadline(time.Now().Add(10 * time.Second)) /* To do: Hacer que el tiempo de espera sea confiigurable desde el env */

		err := websoke.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(2 * time.Second))
		/* To do: Porbablemente también debería hacer configurable el tiempo de escritura */
		return err
	})

	// Formato: Probablemente no haga fala comunicar otra cosa mas que mensajes, supongo(?
	type Message struct {
	Id        int64     `json:"ID"`
	SenderID  int64     `json:"Senderid"`
	Sender    string    `json:"Username"`
	Content   string    `json:"Content"`
	CreatedAt time.Time `json:"CreatedAt"`
	}

	var lastMsg Message

	// Bucle principal
	for {
		// Case: The user sends a message:
		// We read any content that the client sends
		err := websoke.ReadJSON(&lastMsg)
		if err != nil { 
			// There're probably better ways to handle errors, but I'l leave it like this for now
			// Also, I guess we're writting english again, huh.
			// ALSO, I've been commenting all the app in english, so actually, the weird thing is that I started to write spanish out of nowhere
			logging.InnerLog(fmt.Sprintf("Eh, parece que hubo un error al leer el último mensaje xd: %v", err))
			break
		}

		// WE process the data, it's probably a bad idea to trust the client with the metadata, so 
		// actually, all we care is the content of the message, which makes it specially weird that
		// I expect a whole *Message* object as input. Ruminating in all these things is what makes
		// my head hurt the most. Screw IA, even their pain is ours.<>
		msg, err := s.Queries.SendMessage(r.Context(), db.SendMessageParams{
			Senderid:  userID,
			Channelid: req.Channel,
			Content:   lastMsg.Content,
		})
		if err != nil {
			logging.InnerLog(fmt.Sprintf("Error registering message on database: %v\n\n%v", err, map[string]any{
				"Senderid":  userID,
				"Channelid": req.Channel,
				"Content":   lastMsg.Content,
			}))
			WriteError(w, 500, "Unexpected error, closing socket")
			return
		}
		// Success
		send := map[string]any{
			"Id":               msg.ID,
			"Senderid":         msg.Senderid,
			"SenderUsername":   userObj.Username, /* Somebody didn't update this querie! */
			"Content":          msg.Content,
			"CreatedAt":        msg.CreatedAt,
		}
		websoke.WriteJSON(send)
		logging.InnerLog(fmt.Sprintf("El último mensaje fue: %v", lastMsg))
	}
}
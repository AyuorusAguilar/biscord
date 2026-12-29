package handlers

import (
	"fmt"
	"net/http"

	"github.com/AyuorusAguilar/Biscord/internal/logging"
	"github.com/AyuorusAguilar/Biscord/internal/state"
)

// GetUserById is a handler that returns a user object.
//
// It expects a request body in the following format:
//
//	{
//	 "userid": int64,
//	}
//
// It returns a response in the following format:
//
//	{
//	 "username": string,
//	 "profilepic": []bytes (blob),
//	}
func GetUserById(w http.ResponseWriter, r *http.Request, s *state.State) {
	type expectedRequestBody struct {
		UserID int64 `json:"userid"`
	}
	var req expectedRequestBody
	if UnmarshallJson(r.Body, &req) != nil {
		logging.InnerLog("Error! Couldn't parse request body")
		WriteError(w, 400, "Invalid Request Body")
		return
	}
	// Validate request
	user, err := s.Queries.GetUserById(r.Context(), req.UserID)
	if err != nil {
		logging.InnerLog(fmt.Sprintf("Error getting user from database: %v", err))
		WriteError(w, 400, "Invalid userID")
		return
	}
	// Success!
	logging.InnerLog(fmt.Sprintf("Succesfully delivered user \"%s\"", user.Username))
	WriteJsonResponse(w, 201, map[string]any{
		"username":   user.Username,
		"profilepic": user.Profilepic,
	})
}

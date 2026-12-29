package handlers

import (
	"fmt"
	"net/http"

	"github.com/AyuorusAguilar/Biscord/internal/logging"
	"github.com/AyuorusAguilar/Biscord/internal/state"
)

// ResetAdmin empties all tables in the database
func ResetAdmin(w http.ResponseWriter, r *http.Request, s *state.State) {
	err := s.Queries.ResetDBMessages(r.Context())
	if err != nil {
		logging.Log(fmt.Sprintf("Error resetting messages table: %v", err))
	}
	err = s.Queries.ResetDBChannels(r.Context())
	if err != nil {
		logging.Log(fmt.Sprintf("Error resetting channels table: %v", err))
	}
	err = s.Queries.ResetDBUsers(r.Context())
	if err != nil {
		logging.Log(fmt.Sprintf("Error resetting users table: %v", err))
	}
	logging.InnerLog("DATABASE RESET")
}

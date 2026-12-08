package handlers

import (
	"net/http"

	"github.com/AyuorusAguilar/Biscord/internal/logging"
	"github.com/AyuorusAguilar/Biscord/internal/state"
)
// ResetAdmin empties all tables in the database
func ResetAdmin(w http.ResponseWriter, r *http.Request, s state.State) {
	s.Queries.ResetDBUsers(r.Context())
	s.Queries.ResetDBChannels(r.Context())
	s.Queries.ResetDBMessages(r.Context())
	logging.InnerLog("DATABASE RESET")
}
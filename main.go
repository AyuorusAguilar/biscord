package main

import (
	"database/sql"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/AyuorusAguilar/Biscord/internal/db"
	"github.com/AyuorusAguilar/Biscord/internal/handlers"
	"github.com/AyuorusAguilar/Biscord/internal/logging"
	"github.com/AyuorusAguilar/Biscord/internal/state"
	"github.com/joho/godotenv"
	_ "modernc.org/sqlite"
)

func main() {
	godotenv.Load()
	// Database connection
	database, err := sql.Open("sqlite", "./data.db")
	if err != nil {
		logging.Log("FATAL: Failed to open db connection!")
		os.Exit(1)
	}
	// Load env
	JWT_DURATION, err := strconv.ParseInt(os.Getenv("JWT_DURATION"), 10, 0)
	if err != nil {
		logging.Log("Error loading enviroment configuration. Unable to parse JWT_DURATION")
	}
	if JWT_DURATION == 0 {
		logging.Log("INVALID JWT DURATION")
	}

	SESSION_DURATION, err := strconv.ParseInt(os.Getenv("SESSION_DURATION"), 10, 0)
	if err != nil {
		logging.Log("Error loading enviroment configuration. Unable to parse JWT_DURATION")
	}
	if SESSION_DURATION == 0 {
		logging.Log("INVALID SESSION DURATION")
	}

	k := os.Getenv("JWT_DURATION")
	if k == "" {
		logging.Log("INVALID K value")
	}

	CLIENT_DIR := os.Getenv("CLIENT_DIR")
	if CLIENT_DIR == "" {
		logging.Log("INVALID CLIENT DIRECTORY")
	}
	// State declaration
	s := state.State{
		ClientDir:       CLIENT_DIR,
		K:               k,
		JWTDuration:     time.Duration(JWT_DURATION) * time.Minute,
		SessionDuration: time.Duration(SESSION_DURATION) * time.Minute,
		Queries:         db.New(database),
	}

	// Enable *ON DELETE CASCADE* behavior
	_, err = database.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		logging.InnerLog("Error executing PRAGMA querie")
		os.Exit(1)
	}
	// Log init
	os.Remove("log.txt")
	logging.Log("Booting...")
	// Multiplex initialization
	mux := http.NewServeMux()
	// FileServer routes
	mux.HandleFunc("/css/", logging.LogFileServerMiddleware("css", s))
	mux.HandleFunc("/js/", logging.LogFileServerMiddleware("js", s))
	mux.HandleFunc("/img/", logging.LogFileServerMiddleware("img", s))
	// Client routes
	route(mux, s)
	// Api routes
	//		Authentication
	mux.HandleFunc("/register", logging.LogApiMiddleware("/register", handlers.StateHandlerFuncMiddleware(s, handlers.RegisterUser)))
	mux.HandleFunc("/login", logging.LogApiMiddleware("/login", handlers.StateHandlerFuncMiddleware(s, handlers.LoginUser)))
	mux.HandleFunc("/auth", logging.LogApiMiddleware("/auth", handlers.StateHandlerFuncMiddleware(s, handlers.AuthRefreshUser)))
	mux.HandleFunc("/logout", logging.LogApiMiddleware("/login", handlers.StateHandlerFuncMiddleware(s, handlers.LogoutUser)))
	//		User
	mux.HandleFunc("GET /user/", logging.LogApiMiddleware("GET /user/", handlers.StateHandlerFuncMiddleware(s, handlers.GetUserById)))
	// 		Messages
	mux.HandleFunc("POST	/messages", logging.LogApiMiddleware("POST /messages", handlers.StateHandlerFuncMiddleware(s, handlers.PostMessage)))
	mux.HandleFunc("GET		/messages", logging.LogApiMiddleware("GET /messages", handlers.StateHandlerFuncMiddleware(s, handlers.GetMessagesFromChannel)))
	// 		Friends
	mux.HandleFunc("GET		/friends/", logging.LogApiMiddleware("GET /friends/", handlers.StateHandlerFuncMiddleware(s, handlers.GetFriends)))
	mux.HandleFunc("POST	/friends/", logging.LogApiMiddleware("POST /friends/{userid}", handlers.StateHandlerFuncMiddleware(s, handlers.AddFriend)))
	mux.HandleFunc("DELETE	/friends/", logging.LogApiMiddleware("DELETE /friends/{userid}", handlers.StateHandlerFuncMiddleware(s, handlers.DeleteFriend)))

	// Admin
	mux.HandleFunc("/reset", logging.LogApiMiddleware("/login", handlers.StateHandlerFuncMiddleware(s, handlers.ResetAdmin)))
	// Server configuraiton
	server := &http.Server{
		Addr:           ":8080",
		Handler:        mux,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	// Server Start
	logging.Log("Listening at Port 8080...")
	logging.Log("Check out http://localhost:8080/...\nLog:\n")
	server.ListenAndServe()
}

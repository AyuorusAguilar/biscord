package logging

import (
	"fmt"
	"net/http"
	"os"

	"github.com/AyuorusAguilar/Biscord/internal/state"
)
// Writes the passed string on the console and writes it on a
// log.txt file in the working directry
func Log(s string) {
	s = fmt.Sprintf("%s\n", s)
	logFile, err := os.OpenFile("log.txt", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("%s\n", "Logging failed!")
	}
	logFile.WriteString(s)
	fmt.Print(s)
}

// InnerLog just calls Log with a tab preceeding the passed string.
// This is intended to be used inside handlers to make the log more
// readable
func InnerLog(s string) {
	Log(fmt.Sprintf("- %s", s))
}

func LogFileServerMiddleware(dir string, s *state.State) http.HandlerFunc{
	actuaFunc := http.StripPrefix(fmt.Sprintf("/%s/", dir), http.FileServer(http.Dir(s.ClientDir+dir+"/")))
	return func(w http.ResponseWriter, r *http.Request) {
		Log(fmt.Sprintf("Served a file from /%s/", dir))
		actuaFunc.ServeHTTP(w, r)
	}
}

func LogApiMiddleware(endpoint string, handlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Log(fmt.Sprintf("Recived call to %s endpoint", endpoint))
		handlerFunc.ServeHTTP(w, r)
	}
}
// 
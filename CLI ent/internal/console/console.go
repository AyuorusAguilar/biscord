package console

import (
	"BiscordCLI/internal/state"
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

const banner string = `░██    ░██            ░██       ░██     ░██████      ░██                                           
░██    ░██                      ░██    ░██   ░██     ░██                                           
░██    ░██  ░███████  ░██ ░████████   ░██         ░████████ ░██░████ ░████████   ░████████ ░██░████
░██    ░██ ░██    ░██ ░██░██    ░██    ░████████     ░██    ░███     ░██    ░██ ░██    ░██ ░██ ░███
 ░██  ░██  ░██    ░██ ░██░██    ░██           ░██    ░██    ░██      ░██    ░██ ░██    ░██ ░██    
  ░██░██   ░██    ░██ ░██░██   ░███    ░██   ░██     ░██    ░██      ░██    ░██ ░██   ░███ ░██    
   ░███     ░███████  ░██ ░█████░██     ░██████       ░████ ░██      ░██    ░██  ░█████░██ ░██    
                                                                                       ░██        
                                                                                 ░███████         
                                                                                                   `

var action string
func StartConsole(s *state.State) {
	for {
		ClearScreen()
		ScreenFuncs[s.Screen](s)
		action = <-s.Keymon
		if action == "BACK" { /* Cambiar a Esc */
			// Go back a screen
		}
		f, ok := ScreenActions[s.Screen][action]
		if ok {
			f(s)
		}
	}
}

var ScreenFuncs = map[string]func(*state.State){
	"MainMenu": func(s *state.State) {
		final := banner + "\n"
		final += "Welcome to the Biscord CLI!\n"
		final += "Press C to c papu :v"
		final += "\tLogin\n"
		final += "L: Load Sequences file\n"
		final += "C: Settings!\n"
		fmt.Print(final)
	},
}
var ScreenActions = map[string]map[string]func(*state.State){
	"MainMenu": {
		"S": func(s *state.State) {
			if s.Sequences == nil {
				return
			}
			s.Screen = "PickSequence"
		},
		"C": func(s *state.State) {
			s.Screen = "Configuration"
		},
		"L": func(s *state.State) {
			s.Screen = "LoadRun"
		},
	},
}
func ClearScreen() {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	} else {
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
	}
}
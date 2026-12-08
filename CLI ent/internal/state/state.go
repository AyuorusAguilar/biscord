package state

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var configDir string = filepath.Join("resources", "config.json")

type State struct {
	Keymon chan string
	Screen string
	Cfg conf
}

func (s *State) SaveConf() error {
	return saveJSONFile(configDir, s.Cfg)
}

type conf struct{
	CleanScren bool
}

func NewState(keymon chan string) (State, error) {
	// config
	var config = conf{
		CleanScren: false,
	}
	err := openParseJSONFile(configDir, &config, true)
	if err != nil {
		return State{}, err
	}

	// sequences

	s := State{
		Cfg: config,
	}
	return s, nil
}

func openParseJSONFile(dir string, v any, create bool) error {
	flags := os.O_RDONLY | os.O_CREATE
	if !create {
		flags = 0
	}
	file, err := os.OpenFile(dir, flags, 0644)
	if err != nil {
		return fmt.Errorf("Error opening file: %v", err)
	}
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("Error reading file: %v", err)
	}
	json.Unmarshal(fileBytes, v)
	return nil
}

func saveJSONFile(dir string, data any) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	os.WriteFile(dir, bytes, 0644)
	return nil
}

/* func ScanJSONResources() ([]string, error) {
	files, err := os.ReadDir("./resources/")
	if err != nil {
		err = os.Mkdir("resources", 0644)
		if err != nil {
			return []string{}, fmt.Errorf("Error reading the resources directory")
		}
	}
	var names []string
	for _, f := range files {
		name := f.Name()
		if name != "config.json" && name[(len(name)-5):] == ".json" {
			names = append(names, name)
		}
	}
	return names, nil
} */

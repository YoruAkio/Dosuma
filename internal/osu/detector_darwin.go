//go:build darwin

package osu

import (
	"os"
	"path/filepath"
)

func detectOS() []DetectedClient {
	var clients []DetectedClient
	home, _ := os.UserHomeDir()

	appBundle := "/Applications/osu!.app"
	hasApp := false
	if fi, err := os.Stat(appBundle); err == nil && fi.IsDir() {
		hasApp = true
	}

	dataPath := ""
	if home != "" {
		candidate := filepath.Join(home, "Library", "Application Support", "osu")
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			dataPath = candidate
		}
	}

	if hasApp || dataPath != "" {
		clients = append(clients, DetectedClient{
			ID:         "darwin-osu-lazer",
			Name:       "osu! (lazer macOS)",
			Type:       ClientTypeLazer,
			OS:         "darwin",
			Executable: filepath.Join(appBundle, "Contents", "MacOS", "osu!"),
			SongsPath:  "",
			DataPath:   dataPath,
			IsRunning:  IsProcessRunning("osu!"),
		})
	}

	return clients
}

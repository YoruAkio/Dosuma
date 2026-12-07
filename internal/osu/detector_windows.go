//go:build windows

package osu

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func detectOS() []DetectedClient {
	var clients []DetectedClient

	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")
	home, _ := os.UserHomeDir()
	if localAppData == "" && home != "" {
		localAppData = filepath.Join(home, "AppData", "Local")
	}
	if appData == "" && home != "" {
		appData = filepath.Join(home, "AppData", "Roaming")
	}

	// 1. osu! stable detection via standard %LOCALAPPDATA%
	if localAppData != "" {
		stableRoot := filepath.Join(localAppData, "osu!")
		stableExe := filepath.Join(stableRoot, "osu!.exe")
		if _, err := os.Stat(stableExe); err == nil {
			songsDir := FindOsuStableSongDir(stableRoot)
			clients = append(clients, DetectedClient{
				ID:         "windows-osu-stable",
				Name:       "osu! (stable)",
				Type:       ClientTypeStable,
				OS:         "windows",
				Executable: stableExe,
				SongsPath:  songsDir,
				DataPath:   stableRoot,
				IsRunning:  IsProcessRunning("osu!.exe"),
			})
		}
	}

	// 2. osu! stable detection via Registry query (for custom install locations)
	hasStable := false
	for _, c := range clients {
		if c.Type == ClientTypeStable {
			hasStable = true
			break
		}
	}
	if !hasStable {
		cmd := exec.Command("reg", "query", `HKCU\Software\Classes\osu!\shell\open\command`, "/ve")
		hideConsoleWindow(cmd)
		if out, err := cmd.Output(); err == nil {
			text := string(out)
			if idx := strings.Index(text, "REG_SZ"); idx != -1 {
				val := strings.TrimSpace(text[idx+len("REG_SZ"):])
				if strings.HasPrefix(val, "\"") {
					if endIdx := strings.Index(val[1:], "\""); endIdx != -1 {
						exePath := val[1 : endIdx+1]
						if _, err := os.Stat(exePath); err == nil {
							root := filepath.Dir(exePath)
							songsDir := FindOsuStableSongDir(root)
							clients = append(clients, DetectedClient{
								ID:         "windows-osu-stable-custom",
								Name:       "osu! (stable custom path)",
								Type:       ClientTypeStable,
								OS:         "windows",
								Executable: exePath,
								SongsPath:  songsDir,
								DataPath:   root,
								IsRunning:  IsProcessRunning("osu!.exe"),
							})
						}
					}
				}
			}
		}
	}

	// 3. osu! lazer detection
	if localAppData != "" {
		lazerExes := []string{
			filepath.Join(localAppData, "osulazer", "osu!.exe"),
			filepath.Join(localAppData, "osu", "osu!.exe"),
		}
		var detectedLazerExe string
		for _, exe := range lazerExes {
			if _, err := os.Stat(exe); err == nil {
				detectedLazerExe = exe
				break
			}
		}

		lazerDataPath := ""
		if appData != "" {
			candidate := filepath.Join(appData, "osu")
			if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
				lazerDataPath = candidate
			}
		}

		if detectedLazerExe != "" || lazerDataPath != "" {
			clients = append(clients, DetectedClient{
				ID:         "windows-osu-lazer",
				Name:       "osu! (lazer)",
				Type:       ClientTypeLazer,
				OS:         "windows",
				Executable: detectedLazerExe,
				SongsPath:  "", // Lazer uses Realm DB and internal files/
				DataPath:   lazerDataPath,
				IsRunning:  IsProcessRunning("osu!.exe"),
			})
		}
	}

	return clients
}

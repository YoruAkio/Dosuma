//go:build !windows && !darwin

package osu

import (
	"os"
	"os/exec"
	"path/filepath"
)

func detectOS() []DetectedClient {
	var clients []DetectedClient
	home, _ := os.UserHomeDir()
	if home == "" {
		return clients
	}

	// 1. osu! lazer (Flatpak)
	flatpakData := filepath.Join(home, ".var", "app", "sh.ppy.osulazer", "data", "osu")
	flatpakInstalled := false
	if _, err := os.Stat(flatpakData); err == nil {
		flatpakInstalled = true
	} else if _, err := exec.LookPath("flatpak"); err == nil {
		cmd := exec.Command("flatpak", "info", "sh.ppy.osulazer")
		if err := cmd.Run(); err == nil {
			flatpakInstalled = true
		}
	}

	if flatpakInstalled {
		clients = append(clients, DetectedClient{
			ID:         "linux-osu-lazer-flatpak",
			Name:       "osu! (lazer Flatpak)",
			Type:       ClientTypeLazer,
			OS:         "linux",
			Executable: "flatpak run sh.ppy.osulazer",
			SongsPath:  "",
			DataPath:   flatpakData,
			IsRunning:  IsProcessRunning("osu!"),
		})
	}

	// 2. osu! lazer (Native / AppImage / System binary)
	nativeData := filepath.Join(home, ".local", "share", "osu")
	nativeExe := ""
	if path, err := exec.LookPath("osu-lazer"); err == nil {
		nativeExe = path
	} else if path, err := exec.LookPath("osu!"); err == nil {
		nativeExe = path
	} else {
		userBin := filepath.Join(home, ".local", "bin", "osu-lazer")
		if _, err := os.Stat(userBin); err == nil {
			nativeExe = userBin
		}
	}

	hasNativeData := false
	if fi, err := os.Stat(nativeData); err == nil && fi.IsDir() {
		hasNativeData = true
	}

	if nativeExe != "" || hasNativeData {
		clients = append(clients, DetectedClient{
			ID:         "linux-osu-lazer-native",
			Name:       "osu! (lazer Native)",
			Type:       ClientTypeLazer,
			OS:         "linux",
			Executable: nativeExe,
			SongsPath:  "",
			DataPath:   nativeData,
			IsRunning:  IsProcessRunning("osu-lazer") || IsProcessRunning("osu!"),
		})
	}

	// 3. osu! stable via Wine/Proton fallback
	winePaths := []string{
		filepath.Join(home, ".wine", "drive_c", "users", os.Getenv("USER"), "AppData", "Local", "osu!"),
		filepath.Join(home, ".wine", "drive_c", "osu!"),
		filepath.Join(home, ".local", "share", "osu-wine", "osu!"),
	}

	for _, wp := range winePaths {
		if fi, err := os.Stat(wp); err == nil && fi.IsDir() {
			stableExe := filepath.Join(wp, "osu!.exe")
			songsDir := FindOsuStableSongDir(wp)
			clients = append(clients, DetectedClient{
				ID:         "linux-osu-stable-wine",
				Name:       "osu! (stable via Wine)",
				Type:       ClientTypeStable,
				OS:         "linux",
				Executable: stableExe,
				SongsPath:  songsDir,
				DataPath:   wp,
				IsRunning:  IsProcessRunning("osu!.exe"),
			})
			break
		}
	}

	return clients
}

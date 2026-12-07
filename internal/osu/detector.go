package osu

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// DetectClients scans the host operating system for installed osu! stable and lazer instances
func DetectClients() []DetectedClient {
	return detectOS()
}

// ParseBeatmapDirFromConfig reads an osu!.<user>.cfg file to find BeatmapDirectory
func ParseBeatmapDirFromConfig(cfgPath string) string {
	file, err := os.Open(cfgPath)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "BeatmapDirectory") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				val := strings.TrimSpace(parts[1])
				val = strings.Trim(val, "\"")
				if val != "" {
					return val
				}
			}
		}
	}
	return ""
}

// FindOsuStableSongDir returns the resolved Songs directory for an osu! stable root directory
func FindOsuStableSongDir(osuRoot string) string {
	if osuRoot == "" {
		return ""
	}

	// 1. Check for osu!.<user>.cfg files
	entries, err := os.ReadDir(osuRoot)
	if err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, "osu!.") && strings.HasSuffix(name, ".cfg") {
				cfgPath := filepath.Join(osuRoot, name)
				customDir := ParseBeatmapDirFromConfig(cfgPath)
				if customDir != "" {
					if filepath.IsAbs(customDir) {
						return customDir
					}
					return filepath.Join(osuRoot, customDir)
				}
			}
		}
	}

	// 2. Default to Songs/ folder inside osuRoot
	songsDir := filepath.Join(osuRoot, "Songs")
	return songsDir
}

// IsProcessRunning performs a quick check to see if an executable is currently running
func IsProcessRunning(name string) bool {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("tasklist", "/FI", "IMAGENAME eq "+name)
		hideConsoleWindow(cmd)
	} else {
		cmd = exec.Command("pgrep", "-f", name)
	}
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return len(strings.TrimSpace(string(output))) > 0
}

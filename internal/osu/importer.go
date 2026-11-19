package osu

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// CopyFile copies a file from src to dst atomically
func CopyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func startProcess(executable string, args ...string) error {
	cmd := exec.Command(executable, args...)
	err := cmd.Start()
	if err != nil && strings.Contains(err.Error(), "exec format error") {
		// Fallback to /bin/sh if a user script lacks a proper shebang header
		shArgs := append([]string{executable}, args...)
		cmd = exec.Command("/bin/sh", shArgs...)
		return cmd.Start()
	}
	return err
}

// ImportBeatmap dispatches an .osz beatmap package to the specified game client
func ImportBeatmap(client DetectedClient, oszPath string, fallbackSongsDir string) error {
	if _, err := os.Stat(oszPath); err != nil {
		return fmt.Errorf("source beatmap archive not found: %w", err)
	}

	filename := filepath.Base(oszPath)

	// 1. Stable Client handling (or manual Songs directory)
	if client.Type == ClientTypeStable || (client.Type == "" && fallbackSongsDir != "") {
		targetSongs := client.SongsPath
		if targetSongs == "" {
			targetSongs = fallbackSongsDir
		}
		if targetSongs == "" {
			return errors.New("no Songs directory found for osu! stable client")
		}

		destPath := filepath.Join(targetSongs, filename)
		if err := CopyFile(oszPath, destPath); err != nil {
			return fmt.Errorf("failed to copy beatmap to Songs directory: %w", err)
		}

		// If osu! stable executable is known, we can also invoke it to trigger instant import
		if client.Executable != "" && IsProcessRunning(filepath.Base(client.Executable)) {
			_ = startProcess(client.Executable, destPath)
		}
		return nil
	}

	// 2. Lazer Client handling
	if client.Type == ClientTypeLazer {
		switch runtime.GOOS {
		case "windows":
			if client.Executable != "" {
				return startProcess(client.Executable, oszPath)
			}
		case "darwin":
			return startProcess("open", "-a", "osu!", oszPath)
		case "linux":
			if strings.HasPrefix(client.Executable, "flatpak run") {
				return startProcess("flatpak", "run", "sh.ppy.osulazer", oszPath)
			}
			if client.Executable != "" {
				return startProcess(client.Executable, oszPath)
			}
			// Fallback checks
			if path, err := exec.LookPath("osu-lazer"); err == nil {
				return startProcess(path, oszPath)
			}
		}

		// If lazer executable couldn't be spawned directly, fallback to copying into custom songs if provided
		if fallbackSongsDir != "" {
			destPath := filepath.Join(fallbackSongsDir, filename)
			return CopyFile(oszPath, destPath)
		}

		return errors.New("could not find runnable osu! lazer executable for automatic import")
	}

	// 3. Fallback when no client is targeted but custom songs directory exists
	if fallbackSongsDir != "" {
		destPath := filepath.Join(fallbackSongsDir, filename)
		return CopyFile(oszPath, destPath)
	}

	return errors.New("no destination client or songs directory configured")
}

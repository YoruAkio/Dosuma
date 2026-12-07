//go:build !windows

package osu

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func registerProtocolOS() error {
	switch runtime.GOOS {
	case "linux":
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		desktopDir := filepath.Join(home, ".local", "share", "applications")
		if err := os.MkdirAll(desktopDir, 0755); err != nil {
			return err
		}

		desktopFile := filepath.Join(desktopDir, "dosuma.desktop")
		content := fmt.Sprintf(`[Desktop Entry]
Name=Dosuma
GenericName=osu! Beatmap Downloader
Comment=Download and manage osu! beatmaps
Exec=%s %%u
Terminal=false
Type=Application
MimeType=x-scheme-handler/osu;
Categories=Utility;Game;
StartupNotify=true
`, exe)
		if err := os.WriteFile(desktopFile, []byte(content), 0644); err != nil {
			return err
		}

		// Clean up legacy scheme handler file if present
		_ = os.Remove(filepath.Join(desktopDir, "dosuma-scheme-handler.desktop"))

		_ = exec.Command("xdg-mime", "default", "dosuma.desktop", "x-scheme-handler/osu").Run()
		_ = exec.Command("update-desktop-database", desktopDir).Run()
		return nil

	case "darwin":
		// Handled via Info.plist inside the .app bundle on macOS
		return nil
	}

	return nil
}

func unregisterProtocolOS() error {
	if runtime.GOOS == "linux" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		desktopDir := filepath.Join(home, ".local", "share", "applications")
		_ = os.Remove(filepath.Join(desktopDir, "dosuma.desktop"))
		_ = os.Remove(filepath.Join(desktopDir, "dosuma-scheme-handler.desktop"))
		_ = exec.Command("update-desktop-database", desktopDir).Run()
	}
	return nil
}

func isProtocolRegisteredOS() bool {
	switch runtime.GOOS {
	case "linux":
		cmd := exec.Command("xdg-mime", "query", "default", "x-scheme-handler/osu")
		out, err := cmd.Output()
		if err != nil {
			return false
		}
		return strings.Contains(string(out), "dosuma")
	case "darwin":
		return true
	}
	return false
}

func isDefaultProtocolHandlerOS() bool {
	return isProtocolRegisteredOS()
}

func openDefaultAppsSettingsOS() error {
	return nil
}

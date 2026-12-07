package osu

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

var (
	idRegex = regexp.MustCompile(`^[0-9]+$`)
)

// ParseOsuURI extracts the kind ("s" for beatmapset, "b" for single beatmap) and numeric ID
func ParseOsuURI(raw string) (kind string, id int, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0, errors.New("empty URI")
	}

	// 1. Direct osu:// custom scheme
	if strings.HasPrefix(raw, "osu://") {
		u, err := url.Parse(raw)
		if err == nil {
			// e.g. osu://dl/12345 or osu://s/12345 or osu://b/12345
			host := strings.ToLower(u.Host)
			pathPart := strings.Trim(u.Path, "/")

			var targetKind string
			var idStr string

			if host == "dl" || host == "s" {
				targetKind = "s"
				idStr = pathPart
			} else if host == "b" {
				targetKind = "b"
				idStr = pathPart
			} else if host != "" && idRegex.MatchString(host) {
				// e.g. osu://12345
				targetKind = "s"
				idStr = host
			} else {
				// e.g. path like /s/12345
				parts := strings.Split(pathPart, "/")
				if len(parts) >= 2 {
					targetKind = parts[0]
					idStr = parts[1]
				}
			}

			if targetKind != "" && idRegex.MatchString(idStr) {
				num, _ := strconv.Atoi(idStr)
				return targetKind, num, nil
			}
		}

		// Fallback manual parse for non-standard osu:// syntax
		trimmed := strings.TrimPrefix(raw, "osu://")
		trimmed = strings.Trim(trimmed, "/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 {
			k := parts[0]
			val := parts[1]
			if (k == "s" || k == "dl") && idRegex.MatchString(val) {
				num, _ := strconv.Atoi(val)
				return "s", num, nil
			}
			if k == "b" && idRegex.MatchString(val) {
				num, _ := strconv.Atoi(val)
				return "b", num, nil
			}
		} else if len(parts) == 1 && idRegex.MatchString(parts[0]) {
			num, _ := strconv.Atoi(parts[0])
			return "s", num, nil
		}
	}

	// 2. Web URLs (e.g. https://osu.ppy.sh/beatmapsets/12345 or /b/12345)
	if strings.Contains(raw, "osu.ppy.sh") {
		u, err := url.Parse(raw)
		if err == nil {
			path := strings.Trim(u.Path, "/")
			parts := strings.Split(path, "/")
			if len(parts) >= 2 {
				if parts[0] == "beatmapsets" || parts[0] == "s" {
					if idRegex.MatchString(parts[1]) {
						num, _ := strconv.Atoi(parts[1])
						return "s", num, nil
					}
				} else if parts[0] == "b" {
					if idRegex.MatchString(parts[1]) {
						num, _ := strconv.Atoi(parts[1])
						return "b", num, nil
					}
				}
			}
		}
	}

	// 3. Raw numeric ID string
	if idRegex.MatchString(raw) {
		num, _ := strconv.Atoi(raw)
		return "s", num, nil
	}

	return "", 0, fmt.Errorf("unrecognized osu! URI format: %s", raw)
}

// RegisterProtocol associates the osu:// scheme with Dosuma on the host OS
func RegisterProtocol() error {
	switch runtime.GOOS {
	case "windows":
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		cmd1 := exec.Command("reg", "add", `HKCU\Software\Classes\osu`, "/ve", "/t", "REG_SZ", "/d", "URL:osu Protocol", "/f")
		hideConsoleWindow(cmd1)
		if err := cmd1.Run(); err != nil {
			return err
		}
		cmd2 := exec.Command("reg", "add", `HKCU\Software\Classes\osu`, "/v", "URL Protocol", "/t", "REG_SZ", "/d", "", "/f")
		hideConsoleWindow(cmd2)
		if err := cmd2.Run(); err != nil {
			return err
		}
		cmd3 := exec.Command("reg", "add", `HKCU\Software\Classes\osu\shell\open\command`, "/ve", "/t", "REG_SZ", "/d", fmt.Sprintf("\"%s\" \"%%1\"", exe), "/f")
		hideConsoleWindow(cmd3)
		return cmd3.Run()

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

// UnregisterProtocol removes the osu:// scheme association
func UnregisterProtocol() error {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("reg", "delete", `HKCU\Software\Classes\osu`, "/f")
		hideConsoleWindow(cmd)
		return cmd.Run()

	case "linux":
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		desktopDir := filepath.Join(home, ".local", "share", "applications")
		_ = os.Remove(filepath.Join(desktopDir, "dosuma.desktop"))
		_ = os.Remove(filepath.Join(desktopDir, "dosuma-scheme-handler.desktop"))
		_ = exec.Command("update-desktop-database", desktopDir).Run()
		return nil
	}
	return nil
}

// IsProtocolRegistered checks if Dosuma is registered as the handler for osu://
func IsProtocolRegistered() bool {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("reg", "query", `HKCU\Software\Classes\osu`)
		hideConsoleWindow(cmd)
		return cmd.Run() == nil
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

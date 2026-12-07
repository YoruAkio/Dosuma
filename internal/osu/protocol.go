package osu

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var (
	idRegex = regexp.MustCompile(`^[0-9]+$`)
)

// IsOsuURI reports whether raw begins with the osu:// custom scheme (case-insensitive).
func IsOsuURI(raw string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(raw)), "osu://")
}

// ParseOsuURI extracts the kind ("s" for beatmapset, "b" for single beatmap) and numeric ID
func ParseOsuURI(raw string) (kind string, id int, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0, errors.New("empty URI")
	}

	// 1. Direct osu:// custom scheme (case-insensitive scheme)
	if IsOsuURI(raw) {
		normalized := "osu://" + raw[len("osu://"):]
		u, err := url.Parse(normalized)
		if err == nil {
			// e.g. osu://dl/12345 or osu://s/12345 or osu://b/12345
			host := strings.ToLower(u.Host)
			pathPart := strings.Trim(u.Path, "/")

			var targetKind string
			var idStr string

			if host == "dl" || host == "s" || host == "beatmapsets" {
				targetKind = "s"
				idStr = pathPart
			} else if host == "b" || host == "beatmaps" {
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
					targetKind = strings.ToLower(parts[0])
					if targetKind == "dl" || targetKind == "beatmapsets" {
						targetKind = "s"
					} else if targetKind == "beatmaps" {
						targetKind = "b"
					}
					idStr = parts[1]
				}
			}

			if (targetKind == "s" || targetKind == "b") && idRegex.MatchString(idStr) {
				num, _ := strconv.Atoi(idStr)
				return targetKind, num, nil
			}
		}

		// Fallback manual parse for non-standard osu:// syntax
		trimmed := strings.TrimPrefix(normalized, "osu://")
		trimmed = strings.Trim(trimmed, "/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 {
			k := strings.ToLower(parts[0])
			val := parts[1]
			if (k == "s" || k == "dl" || k == "beatmapsets") && idRegex.MatchString(val) {
				num, _ := strconv.Atoi(val)
				return "s", num, nil
			}
			if (k == "b" || k == "beatmaps") && idRegex.MatchString(val) {
				num, _ := strconv.Atoi(val)
				return "b", num, nil
			}
		} else if len(parts) == 1 && idRegex.MatchString(parts[0]) {
			num, _ := strconv.Atoi(parts[0])
			return "s", num, nil
		}
	}

	// 2. Web URLs (e.g. https://osu.ppy.sh/beatmapsets/12345 or /b/12345)
	if strings.Contains(strings.ToLower(raw), "osu.ppy.sh") {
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
	return registerProtocolOS()
}

// UnregisterProtocol removes Dosuma's osu:// scheme association
func UnregisterProtocol() error {
	return unregisterProtocolOS()
}

// IsProtocolRegistered checks if Dosuma is registered as a handler for osu://
func IsProtocolRegistered() bool {
	return isProtocolRegisteredOS()
}

// IsDefaultProtocolHandler checks if Dosuma is the active default handler for osu://
func IsDefaultProtocolHandler() bool {
	return isDefaultProtocolHandlerOS()
}

// OpenDefaultAppsSettings opens the OS default apps settings UI (Windows)
func OpenDefaultAppsSettings() error {
	return openDefaultAppsSettingsOS()
}

//go:build windows

package osu

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	dosumaAppID         = "Dosuma"
	dosumaAppName       = "Dosuma"
	dosumaAppDesc       = "osu! Beatmap Downloader"
	dosumaProgID        = "Dosuma.Uri.osu"
	dosumaURLDesc       = "URL:osu Protocol"
	regSubKeyOsu        = `Software\Classes\osu`
	regSubKeyProgID     = `Software\Classes\` + dosumaProgID
	regSubKeyAppRoot    = `Software\Dosuma`
	regSubKeyCaps       = `Software\Dosuma\Capabilities`
	regSubKeyCapsURL    = `Software\Dosuma\Capabilities\URLAssociations`
	regSubKeyRegApps    = `Software\RegisteredApplications`
	regSubKeyUserChoice = `Software\Microsoft\Windows\Shell\Associations\UrlAssociations\osu\UserChoice`

	regOptionNonVolatile = 0
	keyRead              = 0x20019
	keyWrite             = 0x20006
	errorFileNotFound    = syscall.Errno(2)
	errorNoMoreItems     = syscall.Errno(259)

	shcneAssocChanged = 0x08000000
	shcnfIDList       = 0x0000
)

var (
	advapi32        = syscall.NewLazyDLL("advapi32.dll")
	regCreateKeyExW = advapi32.NewProc("RegCreateKeyExW")
	regSetValueExW  = advapi32.NewProc("RegSetValueExW")
	regDeleteValueW = advapi32.NewProc("RegDeleteValueW")
	regDeleteTreeW  = advapi32.NewProc("RegDeleteTreeW")
	regEnumValueW   = advapi32.NewProc("RegEnumValueW")

	shell32        = syscall.NewLazyDLL("shell32.dll")
	shChangeNotify = shell32.NewProc("SHChangeNotify")
)

type windowsRegLayout struct {
	root        syscall.Handle
	classesOsu  string
	progIDKey   string
	appRoot     string
	capsKey     string
	capsURLKey  string
	regAppsKey  string
	userChoice  string
	capsRelPath string
}

func defaultWindowsRegLayout() windowsRegLayout {
	return windowsRegLayout{
		root:        syscall.HKEY_CURRENT_USER,
		classesOsu:  regSubKeyOsu,
		progIDKey:   regSubKeyProgID,
		appRoot:     regSubKeyAppRoot,
		capsKey:     regSubKeyCaps,
		capsURLKey:  regSubKeyCapsURL,
		regAppsKey:  regSubKeyRegApps,
		userChoice:  regSubKeyUserChoice,
		capsRelPath: regSubKeyCaps,
	}
}

func registerProtocolOS() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := registerProtocolWindows(defaultWindowsRegLayout(), exe); err != nil {
		return err
	}
	notifyShellAssocChanged()
	return nil
}

func unregisterProtocolOS() error {
	exe, _ := os.Executable()
	if err := unregisterProtocolWindows(defaultWindowsRegLayout(), exe); err != nil {
		return err
	}
	notifyShellAssocChanged()
	return nil
}

func isProtocolRegisteredOS() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return isProtocolRegisteredWindows(defaultWindowsRegLayout(), exe)
}

func isDefaultProtocolHandlerOS() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return isDefaultProtocolHandlerWindows(defaultWindowsRegLayout(), exe)
}

func openDefaultAppsSettingsOS() error {
	cmd := exec.Command("explorer.exe", "ms-settings:defaultapps")
	hideConsoleWindow(cmd)
	return cmd.Start()
}

func formatProtocolCommand(exe string) string {
	return fmt.Sprintf("\"%s\" \"%%1\"", filepath.Clean(exe))
}

func formatDefaultIcon(exe string) string {
	return fmt.Sprintf("\"%s\",0", filepath.Clean(exe))
}

func registerProtocolWindows(layout windowsRegLayout, exe string) error {
	cleanExe := filepath.Clean(exe)
	command := formatProtocolCommand(cleanExe)
	icon := formatDefaultIcon(cleanExe)

	// 1. Register dedicated ProgID (Dosuma.Uri.osu) so Windows OpenWith picker
	// and Settings -> Default Apps can display and invoke Dosuma cleanly.
	progIDValues := []struct {
		subkey string
		name   string
		value  string
	}{
		{layout.progIDKey, "", dosumaURLDesc},
		{layout.progIDKey, "URL Protocol", ""},
		{layout.progIDKey, "FriendlyTypeName", dosumaAppName},
		{layout.progIDKey + `\DefaultIcon`, "", icon},
		{layout.progIDKey + `\Application`, "ApplicationName", dosumaAppName},
		{layout.progIDKey + `\Application`, "ApplicationDescription", dosumaAppDesc},
		{layout.progIDKey + `\Application`, "ApplicationIcon", icon},
		{layout.progIDKey + `\shell\open`, "FriendlyAppName", dosumaAppName},
		{layout.progIDKey + `\shell\open\command`, "", command},
	}
	for _, entry := range progIDValues {
		if err := regSetString(layout.root, entry.subkey, entry.name, entry.value); err != nil {
			return err
		}
	}

	// 2. Register Capabilities and RegisteredApplications so Windows lists Dosuma
	// in "How do you want to open this?" alongside osu! and osu!(lazer).
	capsValues := []struct {
		subkey string
		name   string
		value  string
	}{
		{layout.capsKey, "ApplicationName", dosumaAppName},
		{layout.capsKey, "ApplicationDescription", dosumaAppDesc},
		{layout.capsKey, "ApplicationIcon", icon},
		{layout.capsURLKey, "osu", dosumaProgID},
		{layout.regAppsKey, dosumaAppID, layout.capsRelPath},
	}
	for _, entry := range capsValues {
		if err := regSetString(layout.root, entry.subkey, entry.name, entry.value); err != nil {
			return err
		}
	}

	// 3. Ensure base HKCU\Software\Classes\osu protocol key exists and points to Dosuma
	// as the fallback command when Windows UserChoice is not locked to another app.
	if existingDesc, ok := regGetString(layout.root, layout.classesOsu, ""); !ok || strings.TrimSpace(existingDesc) == "" {
		if err := regSetString(layout.root, layout.classesOsu, "", dosumaURLDesc); err != nil {
			return err
		}
	}
	if err := regSetString(layout.root, layout.classesOsu, "URL Protocol", ""); err != nil {
		return err
	}
	if err := regSetString(layout.root, layout.classesOsu+`\DefaultIcon`, "", icon); err != nil {
		return err
	}
	if err := regSetString(layout.root, layout.classesOsu+`\shell\open`, "FriendlyAppName", dosumaAppName); err != nil {
		return err
	}
	if err := regSetString(layout.root, layout.classesOsu+`\shell\open\command`, "", command); err != nil {
		return err
	}

	return nil
}

func unregisterProtocolWindows(layout windowsRegLayout, exe string) error {
	if err := regDeleteValue(layout.root, layout.regAppsKey, dosumaAppID); err != nil {
		return err
	}
	if err := regDeleteTree(layout.root, layout.appRoot); err != nil {
		return err
	}
	if err := regDeleteTree(layout.root, layout.progIDKey); err != nil {
		return err
	}

	// Clean up base osu key entries only if they belong to Dosuma so osu! / osu!(lazer) remain intact.
	if cmdVal, ok := regGetString(layout.root, layout.classesOsu+`\shell\open\command`, ""); ok && looksLikeDosumaPath(cmdVal, exe) {
		_ = regDeleteTree(layout.root, layout.classesOsu+`\shell`)
	}
	if iconVal, ok := regGetString(layout.root, layout.classesOsu+`\DefaultIcon`, ""); ok && looksLikeDosumaPath(iconVal, exe) {
		_ = regDeleteTree(layout.root, layout.classesOsu+`\DefaultIcon`)
	}

	// Only remove the base HKCU\Software\Classes\osu key if no other registered app handles osu://
	// and no other shell handler remains under it.
	if !hasOtherOsuRegisteredApp(layout) {
		if _, hasOtherCmd := regGetString(layout.root, layout.classesOsu+`\shell\open\command`, ""); !hasOtherCmd {
			_ = regDeleteTree(layout.root, layout.classesOsu)
		}
	}

	return nil
}

func isProtocolRegisteredWindows(layout windowsRegLayout, exe string) bool {
	regCapsPath, ok := regGetString(layout.root, layout.regAppsKey, dosumaAppID)
	if !ok || !strings.EqualFold(regCapsPath, layout.capsRelPath) {
		return false
	}

	assocProgID, ok := regGetString(layout.root, layout.capsURLKey, "osu")
	if !ok || !strings.EqualFold(assocProgID, dosumaProgID) {
		return false
	}

	cmdVal, ok := regGetString(layout.root, layout.progIDKey+`\shell\open\command`, "")
	if !ok || !strings.EqualFold(strings.TrimSpace(cmdVal), formatProtocolCommand(exe)) {
		return false
	}

	if _, ok := regGetString(layout.root, layout.classesOsu, "URL Protocol"); !ok {
		return false
	}

	return true
}

func isDefaultProtocolHandlerWindows(layout windowsRegLayout, exe string) bool {
	if !isProtocolRegisteredWindows(layout, exe) {
		return false
	}

	// If Windows UserChoice is present, it takes precedence over HKCU\Software\Classes\osu.
	if progID, ok := regGetString(layout.root, layout.userChoice, "ProgId"); ok && strings.TrimSpace(progID) != "" {
		return strings.EqualFold(strings.TrimSpace(progID), dosumaProgID)
	}

	// Without UserChoice, Windows uses HKCU\Software\Classes\osu\shell\open\command.
	cmdVal, ok := regGetString(layout.root, layout.classesOsu+`\shell\open\command`, "")
	if !ok {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(cmdVal), formatProtocolCommand(exe))
}

func looksLikeDosumaPath(value, exe string) bool {
	lower := strings.ToLower(value)
	if exe != "" {
		cleanExe := strings.ToLower(filepath.Clean(exe))
		if strings.Contains(lower, cleanExe) {
			return true
		}
	}
	return strings.Contains(lower, "dosuma.exe") || strings.Contains(lower, "dosuma dev.exe")
}

func hasOtherOsuRegisteredApp(layout windowsRegLayout) bool {
	var hKey syscall.Handle
	subkeyPtr, err := syscall.UTF16PtrFromString(layout.regAppsKey)
	if err != nil {
		return false
	}
	if err := syscall.RegOpenKeyEx(layout.root, subkeyPtr, 0, keyRead, &hKey); err != nil {
		return false
	}
	defer syscall.RegCloseKey(hKey)

	for idx := uint32(0); ; idx++ {
		nameBuf := make([]uint16, 256)
		nameLen := uint32(len(nameBuf))
		var valType uint32
		dataBuf := make([]byte, 1024)
		dataLen := uint32(len(dataBuf))

		r1, _, _ := regEnumValueW.Call(
			uintptr(hKey),
			uintptr(idx),
			uintptr(unsafe.Pointer(&nameBuf[0])),
			uintptr(unsafe.Pointer(&nameLen)),
			0,
			uintptr(unsafe.Pointer(&valType)),
			uintptr(unsafe.Pointer(&dataBuf[0])),
			uintptr(unsafe.Pointer(&dataLen)),
		)
		errno := syscall.Errno(r1)
		if errno == errorNoMoreItems {
			break
		}
		if errno != 0 {
			continue
		}

		appName := syscall.UTF16ToString(nameBuf[:nameLen])
		if strings.EqualFold(appName, dosumaAppID) {
			continue
		}
		if valType != syscall.REG_SZ && valType != syscall.REG_EXPAND_SZ {
			continue
		}
		capsPath := utf16BytesToString(dataBuf[:dataLen])
		if capsPath == "" {
			continue
		}
		if progID, ok := regGetString(layout.root, capsPath+`\URLAssociations`, "osu"); ok && strings.TrimSpace(progID) != "" {
			return true
		}
	}
	return false
}

func notifyShellAssocChanged() {
	_, _, _ = shChangeNotify.Call(shcneAssocChanged, shcnfIDList, 0, 0)
}

func regSetString(root syscall.Handle, subkey, name, value string) error {
	subkeyPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return err
	}
	var hKey syscall.Handle
	var disposition uint32
	r1, _, _ := regCreateKeyExW.Call(
		uintptr(root),
		uintptr(unsafe.Pointer(subkeyPtr)),
		0,
		0,
		regOptionNonVolatile,
		keyWrite,
		0,
		uintptr(unsafe.Pointer(&hKey)),
		uintptr(unsafe.Pointer(&disposition)),
	)
	if r1 != 0 {
		return fmt.Errorf("RegCreateKeyExW(%s): %w", subkey, syscall.Errno(r1))
	}
	defer syscall.RegCloseKey(hKey)

	var namePtr *uint16
	if name != "" {
		namePtr, err = syscall.UTF16PtrFromString(name)
		if err != nil {
			return err
		}
	}
	encoded := utf16.Encode([]rune(value + "\x00"))
	byteLen := uint32(len(encoded) * 2)

	r1, _, _ = regSetValueExW.Call(
		uintptr(hKey),
		uintptr(unsafe.Pointer(namePtr)),
		0,
		syscall.REG_SZ,
		uintptr(unsafe.Pointer(&encoded[0])),
		uintptr(byteLen),
	)
	if r1 != 0 {
		return fmt.Errorf("RegSetValueExW(%s\\%s): %w", subkey, name, syscall.Errno(r1))
	}
	return nil
}

func regGetString(root syscall.Handle, subkey, name string) (string, bool) {
	subkeyPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return "", false
	}
	var hKey syscall.Handle
	if err := syscall.RegOpenKeyEx(root, subkeyPtr, 0, keyRead, &hKey); err != nil {
		return "", false
	}
	defer syscall.RegCloseKey(hKey)

	var namePtr *uint16
	if name != "" {
		namePtr, err = syscall.UTF16PtrFromString(name)
		if err != nil {
			return "", false
		}
	}

	var valType uint32
	var dataLen uint32
	if err := syscall.RegQueryValueEx(hKey, namePtr, nil, &valType, nil, &dataLen); err != nil {
		return "", false
	}
	if valType != syscall.REG_SZ && valType != syscall.REG_EXPAND_SZ {
		return "", false
	}
	if dataLen == 0 {
		return "", true
	}

	buf := make([]byte, dataLen)
	if err := syscall.RegQueryValueEx(hKey, namePtr, nil, &valType, &buf[0], &dataLen); err != nil {
		return "", false
	}
	return utf16BytesToString(buf[:dataLen]), true
}

func regDeleteValue(root syscall.Handle, subkey, name string) error {
	subkeyPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return err
	}
	var hKey syscall.Handle
	if err := syscall.RegOpenKeyEx(root, subkeyPtr, 0, keyWrite, &hKey); err != nil {
		if errors.Is(err, errorFileNotFound) {
			return nil
		}
		return err
	}
	defer syscall.RegCloseKey(hKey)

	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	r1, _, _ := regDeleteValueW.Call(uintptr(hKey), uintptr(unsafe.Pointer(namePtr)))
	if r1 != 0 && syscall.Errno(r1) != errorFileNotFound {
		return fmt.Errorf("RegDeleteValueW(%s\\%s): %w", subkey, name, syscall.Errno(r1))
	}
	return nil
}

func regDeleteTree(root syscall.Handle, subkey string) error {
	subkeyPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return err
	}
	r1, _, _ := regDeleteTreeW.Call(uintptr(root), uintptr(unsafe.Pointer(subkeyPtr)))
	if r1 != 0 && syscall.Errno(r1) != errorFileNotFound {
		return fmt.Errorf("RegDeleteTreeW(%s): %w", subkey, syscall.Errno(r1))
	}
	return nil
}

func utf16BytesToString(b []byte) string {
	if len(b) < 2 {
		return ""
	}
	u16 := make([]uint16, len(b)/2)
	for i := range u16 {
		u16[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	return syscall.UTF16ToString(u16)
}

//go:build windows

package osu

import (
	"fmt"
	"syscall"
	"testing"
	"time"
)

func newTestWindowsRegLayout(t *testing.T) (windowsRegLayout, string) {
	t.Helper()
	base := fmt.Sprintf(`Software\DosumaProtocolTest_%d`, time.Now().UnixNano())
	t.Cleanup(func() {
		_ = regDeleteTree(syscall.HKEY_CURRENT_USER, base)
	})

	capsPath := base + `\Dosuma\Capabilities`
	return windowsRegLayout{
		root:        syscall.HKEY_CURRENT_USER,
		classesOsu:  base + `\Classes\osu`,
		progIDKey:   base + `\Classes\` + dosumaProgID,
		appRoot:     base + `\Dosuma`,
		capsKey:     capsPath,
		capsURLKey:  capsPath + `\URLAssociations`,
		regAppsKey:  base + `\RegisteredApplications`,
		userChoice:  base + `\UrlAssociations\osu\UserChoice`,
		capsRelPath: capsPath,
	}, base
}

func TestWindowsProtocolRegistrationLifecycleWithOsuInstalled(t *testing.T) {
	layout, base := newTestWindowsRegLayout(t)
	exe := `C:\Users\Test\AppData\Local\Programs\Dosuma\Dosuma.exe`

	// Simulate osu!(lazer) and osu!(stable) already installed on Windows
	lazerCaps := base + `\ppy\osu\Capabilities`
	if err := regSetString(layout.root, layout.classesOsu, "", "URL:osu!"); err != nil {
		t.Fatal(err)
	}
	if err := regSetString(layout.root, layout.classesOsu, "URL Protocol", ""); err != nil {
		t.Fatal(err)
	}
	if err := regSetString(layout.root, lazerCaps+`\URLAssociations`, "osu", "osu.Uri.osu"); err != nil {
		t.Fatal(err)
	}
	if err := regSetString(layout.root, layout.regAppsKey, "osu", lazerCaps); err != nil {
		t.Fatal(err)
	}

	// Regression check: pre-existing osu key must NOT cause false-positive registration
	if isProtocolRegisteredWindows(layout, exe) {
		t.Fatalf("expected isProtocolRegisteredWindows to be false when only osu! is registered")
	}

	// Register Dosuma
	if err := registerProtocolWindows(layout, exe); err != nil {
		t.Fatalf("registerProtocolWindows failed: %v", err)
	}

	if !isProtocolRegisteredWindows(layout, exe) {
		t.Fatalf("expected isProtocolRegisteredWindows to be true after registration")
	}
	if !isDefaultProtocolHandlerWindows(layout, exe) {
		t.Fatalf("expected isDefaultProtocolHandlerWindows to be true when UserChoice is unset")
	}

	// Verify existing URL:osu! description was preserved
	if desc, ok := regGetString(layout.root, layout.classesOsu, ""); !ok || desc != "URL:osu!" {
		t.Errorf("expected base osu description to remain %q, got %q (ok=%v)", "URL:osu!", desc, ok)
	}

	// Verify RegisteredApplications, Capabilities, and ProgID
	if got, ok := regGetString(layout.root, layout.regAppsKey, dosumaAppID); !ok || got != layout.capsRelPath {
		t.Errorf("RegisteredApplications[%s] = %q (ok=%v), want %q", dosumaAppID, got, ok, layout.capsRelPath)
	}
	if got, ok := regGetString(layout.root, layout.capsURLKey, "osu"); !ok || got != dosumaProgID {
		t.Errorf("Capabilities\\URLAssociations[osu] = %q (ok=%v), want %q", got, ok, dosumaProgID)
	}
	if got, ok := regGetString(layout.root, layout.progIDKey+`\shell\open\command`, ""); !ok || got != formatProtocolCommand(exe) {
		t.Errorf("ProgID command = %q (ok=%v), want %q", got, ok, formatProtocolCommand(exe))
	}

	// Verify stale executable path is detected as not registered
	otherExe := `D:\Moved\Dosuma.exe`
	if isProtocolRegisteredWindows(layout, otherExe) {
		t.Errorf("expected isProtocolRegisteredWindows to be false when executable path moved")
	}

	// Verify Windows UserChoice overrides default status without breaking registered status
	if err := regSetString(layout.root, layout.userChoice, "ProgId", "osu.Uri.osu"); err != nil {
		t.Fatal(err)
	}
	if !isProtocolRegisteredWindows(layout, exe) {
		t.Errorf("expected isProtocolRegisteredWindows to stay true when UserChoice is osu.Uri.osu")
	}
	if isDefaultProtocolHandlerWindows(layout, exe) {
		t.Errorf("expected isDefaultProtocolHandlerWindows to be false when UserChoice is osu.Uri.osu")
	}

	if err := regSetString(layout.root, layout.userChoice, "ProgId", dosumaProgID); err != nil {
		t.Fatal(err)
	}
	if !isDefaultProtocolHandlerWindows(layout, exe) {
		t.Errorf("expected isDefaultProtocolHandlerWindows to be true when UserChoice is %s", dosumaProgID)
	}

	// Unregister Dosuma: must clean up Dosuma entries while preserving base osu key for osu!(lazer)
	if err := unregisterProtocolWindows(layout, exe); err != nil {
		t.Fatalf("unregisterProtocolWindows failed: %v", err)
	}
	if isProtocolRegisteredWindows(layout, exe) {
		t.Errorf("expected isProtocolRegisteredWindows to be false after unregister")
	}
	if _, ok := regGetString(layout.root, layout.regAppsKey, dosumaAppID); ok {
		t.Errorf("expected RegisteredApplications\\Dosuma to be deleted")
	}
	if _, ok := regGetString(layout.root, layout.progIDKey+`\shell\open\command`, ""); ok {
		t.Errorf("expected Dosuma.Uri.osu ProgID to be deleted")
	}
	if _, ok := regGetString(layout.root, layout.classesOsu+`\shell\open\command`, ""); ok {
		t.Errorf("expected Dosuma's fallback command under Classes\\osu to be removed")
	}
	if _, ok := regGetString(layout.root, layout.classesOsu, "URL Protocol"); !ok {
		t.Errorf("expected base Classes\\osu URL Protocol to remain intact for osu!(lazer)")
	}
}

func TestWindowsProtocolUnregisterDeletesBaseKeyWhenOnlyHandler(t *testing.T) {
	layout, _ := newTestWindowsRegLayout(t)
	exe := `C:\Users\Test\AppData\Local\Programs\Dosuma\Dosuma.exe`

	if err := registerProtocolWindows(layout, exe); err != nil {
		t.Fatalf("registerProtocolWindows failed: %v", err)
	}
	if err := unregisterProtocolWindows(layout, exe); err != nil {
		t.Fatalf("unregisterProtocolWindows failed: %v", err)
	}
	if _, ok := regGetString(layout.root, layout.classesOsu, "URL Protocol"); ok {
		t.Errorf("expected base Classes\\osu to be removed when no other osu handler is registered")
	}
}

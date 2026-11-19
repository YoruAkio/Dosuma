package osu

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"dosuma/internal/paths"
)

var (
	singleInstanceListener net.Listener
	onURIReceivedFunc      func(uri string)
	mu                     sync.Mutex
)

// TryForwardToExistingInstance checks if a Dosuma instance is already running.
// If running, it sends the argument URI to it and returns true (indicating caller should exit).
func TryForwardToExistingInstance(uri string) bool {
	if strings.TrimSpace(uri) == "" {
		return false
	}

	addr, network := getIPCAddress()
	conn, err := net.DialTimeout(network, addr, 600*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()

	_, err = fmt.Fprintf(conn, "%s\n", strings.TrimSpace(uri))
	return err == nil
}

// StartSingleInstanceListener starts listening for deep links sent from secondary instances
func StartSingleInstanceListener(onURI func(uri string)) error {
	mu.Lock()
	defer mu.Unlock()

	onURIReceivedFunc = onURI
	addr, network := getIPCAddress()

	if network == "unix" {
		_ = os.Remove(addr)
		_ = os.MkdirAll(filepath.Dir(addr), 0755)
	}

	l, err := net.Listen(network, addr)
	if err != nil {
		return err
	}
	singleInstanceListener = l

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go handleIPCConnection(conn)
		}
	}()

	return nil
}

// StopSingleInstanceListener closes the IPC listener socket
func StopSingleInstanceListener() {
	mu.Lock()
	defer mu.Unlock()
	if singleInstanceListener != nil {
		_ = singleInstanceListener.Close()
		addr, network := getIPCAddress()
		if network == "unix" {
			_ = os.Remove(addr)
		}
		singleInstanceListener = nil
	}
}

func handleIPCConnection(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	if scanner.Scan() {
		uri := strings.TrimSpace(scanner.Text())
		if uri != "" && onURIReceivedFunc != nil {
			onURIReceivedFunc(uri)
		}
	}
}

func getIPCAddress() (string, string) {
	if runtime.GOOS == "windows" {
		return "127.0.0.1:45731", "tcp"
	}
	dataDir, err := paths.AppDataRoot()
	if err != nil {
		return "/tmp/dosuma.sock", "unix"
	}
	return filepath.Join(dataDir, "dosuma.sock"), "unix"
}

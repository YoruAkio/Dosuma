package app

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/vorbis"

	"dosuma/internal/api"
)

const previewVolume = 0.5

var previewHTTPClient = &http.Client{Timeout: 15 * time.Second}

// previewPlayer owns the single audio preview stream and its temp file.
type previewPlayer struct {
	mu       sync.Mutex
	seq      uint64
	setID    int
	player   *audio.Player
	offEnd   func()
	tempPath string
}

// togglePreview starts the preview of set, or stops it when set is the one
// already playing or loading.
func (a *App) togglePreview(set api.Beatmapset) {
	if a == nil || a.playingSetID == nil {
		return
	}
	if a.preview == nil {
		a.preview = &previewPlayer{}
	}

	if set.ID != 0 && a.playingSetID.Peek() == set.ID {
		a.stopPreview()
		return
	}
	a.preview.mu.Lock()
	samePending := a.preview.setID == set.ID && a.preview.setID != 0
	a.preview.mu.Unlock()
	if samePending {
		a.stopPreview()
		return
	}

	a.stopPreview()
	if strings.TrimSpace(set.PreviewURL) == "" {
		return
	}

	a.preview.mu.Lock()
	a.preview.seq++
	token := a.preview.seq
	a.preview.setID = set.ID
	a.preview.mu.Unlock()
	go a.loadPreview(set, token)
}

// loadPreview downloads the preview mp3 and opens it as a stream player.
func (a *App) loadPreview(set api.Beatmapset, token uint64) {
	tempPath, err := downloadPreviewFile(set.PreviewURL)
	if err != nil {
		a.failPreview(token)
		return
	}

	file, err := os.Open(tempPath)
	if err != nil {
		_ = os.Remove(tempPath)
		a.failPreview(token)
		return
	}
	player, err := audio.OpenStream(file)
	if err != nil {
		_ = file.Close()
		_ = os.Remove(tempPath)
		a.failPreview(token)
		return
	}

	player.SetVolume(previewVolume)
	offEnd := player.OnEnd(func() {
		a.post(func() {
			a.finishPreview(token, player)
		})
	})

	p := a.preview
	p.mu.Lock()
	if p.seq != token {
		p.mu.Unlock()
		offEnd()
		player.Close()
		_ = os.Remove(tempPath)
		return
	}
	p.player = player
	p.offEnd = offEnd
	p.tempPath = tempPath
	p.mu.Unlock()

	a.post(func() {
		p.mu.Lock()
		active := p.seq == token && p.player == player
		p.mu.Unlock()
		if !active {
			return
		}
		player.Play()
		if a.playingSetID != nil {
			a.playingSetID.Set(set.ID)
		}
	})
}

// finishPreview clears a preview that reached its end, if it is still the
// active player.
func (a *App) finishPreview(token uint64, player *audio.Player) {
	p := a.preview
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.seq != token || p.player != player {
		p.mu.Unlock()
		return
	}
	offEnd := p.offEnd
	tempPath := p.tempPath
	p.seq++
	p.setID = 0
	p.player = nil
	p.offEnd = nil
	p.tempPath = ""
	p.mu.Unlock()

	if offEnd != nil {
		offEnd()
	}
	player.Close()
	if tempPath != "" {
		_ = os.Remove(tempPath)
	}
	if a.playingSetID != nil {
		a.playingSetID.Set(0)
	}
}

// failPreview clears the loading state when a preview cannot be opened.
func (a *App) failPreview(token uint64) {
	p := a.preview
	if p == nil {
		return
	}
	p.mu.Lock()
	current := p.seq == token
	if current {
		p.setID = 0
	}
	p.mu.Unlock()
	if !current {
		return
	}
	a.post(func() {
		p.mu.Lock()
		stillCurrent := p.seq == token
		p.mu.Unlock()
		if stillCurrent && a.playingSetID != nil {
			a.playingSetID.Set(0)
		}
	})
}

// stopPreview pauses and closes the current preview and removes its file.
func (a *App) stopPreview() {
	if a == nil {
		return
	}

	var player *audio.Player
	var offEnd func()
	var tempPath string
	if a.preview != nil {
		p := a.preview
		p.mu.Lock()
		p.seq++
		player = p.player
		offEnd = p.offEnd
		tempPath = p.tempPath
		p.setID = 0
		p.player = nil
		p.offEnd = nil
		p.tempPath = ""
		p.mu.Unlock()
	}

	if offEnd != nil {
		offEnd()
	}
	if player != nil {
		player.Pause()
		player.Stop()
		player.Close()
	}
	if tempPath != "" {
		_ = os.Remove(tempPath)
	}
	if a.playingSetID != nil {
		a.playingSetID.Set(0)
	}
}

// downloadPreviewFile fetches a preview into a temp mp3 file.
func downloadPreviewFile(rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", errors.New("empty preview URL")
	}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Dosuma/0.5.1")

	resp, err := previewHTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("preview returned HTTP %d", resp.StatusCode)
	}

	file, err := os.CreateTemp("", "dosuma-preview-*.mp3")
	if err != nil {
		return "", err
	}
	path := file.Name()
	if _, err := io.Copy(file, resp.Body); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return "", err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
}

package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"dosuma/internal/paths"
)

var sanitizeFilenameRegex = regexp.MustCompile(`[\\/:*?"<>|]`)

// SanitizeFilename cleans illegal characters for filesystem storage
func SanitizeFilename(name string) string {
	cleaned := sanitizeFilenameRegex.ReplaceAllString(name, "_")
	cleaned = strings.TrimSpace(cleaned)
	if len(cleaned) > 120 {
		cleaned = cleaned[:120]
	}
	return cleaned
}

type Manager struct {
	mu            sync.RWMutex
	items         map[int]*DownloadItem
	cancels       map[int]context.CancelFunc
	maxConcurrent int
	sem           chan struct{}
	client        *http.Client
	mirrors       []Mirror

	OnProgress  func(item DownloadItem)
	OnCompleted func(item DownloadItem)
}

func NewManager(maxConcurrent int) *Manager {
	if maxConcurrent < 1 {
		maxConcurrent = 3
	}
	return &Manager{
		items:         make(map[int]*DownloadItem),
		cancels:       make(map[int]context.CancelFunc),
		maxConcurrent: maxConcurrent,
		sem:           make(chan struct{}, maxConcurrent),
		client: &http.Client{
			Timeout: 5 * time.Minute,
		},
		mirrors: GetDefaultMirrors(),
	}
}

func (m *Manager) Enqueue(item DownloadItem) error {
	m.mu.Lock()
	existing, exists := m.items[item.SetID]
	if exists && (existing.Status == StatusDownloading || existing.Status == StatusPending) {
		m.mu.Unlock()
		return fmt.Errorf("download for beatmapset %d is already in progress", item.SetID)
	}

	item.Status = StatusPending
	item.CreatedAt = time.Now().Unix()
	itemCopy := item
	m.items[item.SetID] = &itemCopy

	ctx, cancel := context.WithCancel(context.Background())
	m.cancels[item.SetID] = cancel
	m.mu.Unlock()

	go m.runWorker(ctx, item.SetID)
	return nil
}

func (m *Manager) Cancel(setID int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	cancel, ok := m.cancels[setID]
	if ok {
		cancel()
		delete(m.cancels, setID)
	}

	item, exists := m.items[setID]
	if exists {
		if item.Status == StatusDownloading || item.Status == StatusPending {
			item.Status = StatusCancelled
			item.SpeedBytes = 0
			if m.OnProgress != nil {
				m.OnProgress(*item)
			}
			return true
		}
	}
	return false
}

func (m *Manager) List() []DownloadItem {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]DownloadItem, 0, len(m.items))
	for _, item := range m.items {
		result = append(result, *item)
	}
	return result
}

func (m *Manager) Get(setID int) (DownloadItem, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, ok := m.items[setID]
	if !ok {
		return DownloadItem{}, false
	}
	return *item, true
}

func (m *Manager) ClearCompleted() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, item := range m.items {
		if item.Status == StatusCompleted || item.Status == StatusCancelled || item.Status == StatusFailed {
			delete(m.items, id)
			delete(m.cancels, id)
		}
	}
}

func (m *Manager) runWorker(ctx context.Context, setID int) {
	// Acquire semaphore slot
	select {
	case m.sem <- struct{}{}:
		defer func() { <-m.sem }()
	case <-ctx.Done():
		m.markCancelled(setID)
		return
	}

	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok || item.Status == StatusCancelled {
		m.mu.Unlock()
		return
	}
	item.Status = StatusDownloading
	noVideo := item.NoVideo
	title := item.Title
	artist := item.Artist
	m.mu.Unlock()

	if m.OnProgress != nil {
		m.OnProgress(*item)
	}

	// Prepare download directory in app data
	dataDir, err := paths.AppDataRoot()
	if err != nil {
		m.markFailed(setID, "failed to get data directory: "+err.Error())
		return
	}
	dlDir := filepath.Join(dataDir, "downloads")
	if err := os.MkdirAll(dlDir, 0755); err != nil {
		m.markFailed(setID, "failed to create download directory: "+err.Error())
		return
	}

	safeName := fmt.Sprintf("%d %s - %s", setID, SanitizeFilename(artist), SanitizeFilename(title))
	tmpFile := filepath.Join(dlDir, fmt.Sprintf("%s.tmp", safeName))
	finalFile := filepath.Join(dlDir, fmt.Sprintf("%s.osz", safeName))

	var lastErr error
	downloaded := false

	// Cascade through mirrors
	for _, mirror := range m.mirrors {
		select {
		case <-ctx.Done():
			m.markCancelled(setID)
			_ = os.Remove(tmpFile)
			return
		default:
		}

		mirrorURL := mirror.URL(setID, noVideo)
		err := m.downloadFromURL(ctx, setID, mirrorURL, tmpFile)
		if err == nil {
			// Verify archive integrity
			if valErr := ValidateOszArchive(tmpFile); valErr == nil {
				downloaded = true
				break
			} else {
				lastErr = fmt.Errorf("mirror %s produced corrupted archive: %w", mirror.Name, valErr)
				_ = os.Remove(tmpFile)
			}
		} else {
			lastErr = fmt.Errorf("mirror %s failed: %w", mirror.Name, err)
			_ = os.Remove(tmpFile)
		}
	}

	if !downloaded {
		m.markFailed(setID, fmt.Sprintf("all mirrors failed to download set %d (last error: %v)", setID, lastErr))
		return
	}

	// Rename .tmp to .osz
	_ = os.Remove(finalFile) // overwrite existing if any
	if err := os.Rename(tmpFile, finalFile); err != nil {
		// Fallback to copy if rename across volumes fails
		if errCopy := copyAndDelete(tmpFile, finalFile); errCopy != nil {
			m.markFailed(setID, "failed to save final .osz archive: "+errCopy.Error())
			return
		}
	}

	m.markCompleted(setID, finalFile)
}

func (m *Manager) downloadFromURL(ctx context.Context, setID int, url string, tmpPath string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Dosuma/0.1.0 (osu beatmap downloader)")

	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	totalBytes := resp.ContentLength
	out, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	defer out.Close()

	buf := make([]byte, 32*1024)
	var downloadedBytes int64
	lastUpdate := time.Now()
	var bytesSinceLastUpdate int64

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := out.Write(buf[:n]); wErr != nil {
				return wErr
			}
			downloadedBytes += int64(n)
			bytesSinceLastUpdate += int64(n)

			now := time.Now()
			elapsed := now.Sub(lastUpdate)
			if elapsed >= 250*time.Millisecond {
				speed := int64(float64(bytesSinceLastUpdate) / elapsed.Seconds())
				m.updateProgress(setID, downloadedBytes, totalBytes, speed)
				lastUpdate = now
				bytesSinceLastUpdate = 0
			}
		}

		if rErr != nil {
			if rErr == io.EOF {
				m.updateProgress(setID, downloadedBytes, downloadedBytes, 0)
				break
			}
			return rErr
		}
	}

	return nil
}

func (m *Manager) updateProgress(setID int, bytesRead, totalBytes, speed int64) {
	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok || item.Status != StatusDownloading {
		m.mu.Unlock()
		return
	}

	item.BytesRead = bytesRead
	item.TotalBytes = totalBytes
	item.SpeedBytes = speed
	if totalBytes > 0 {
		item.Progress = (float64(bytesRead) / float64(totalBytes)) * 100.0
	}
	snapshot := *item
	m.mu.Unlock()

	if m.OnProgress != nil {
		m.OnProgress(snapshot)
	}
}

func (m *Manager) markCompleted(setID int, path string) {
	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok {
		m.mu.Unlock()
		return
	}
	item.Status = StatusCompleted
	item.Progress = 100.0
	item.SpeedBytes = 0
	item.SavedPath = path
	snapshot := *item
	delete(m.cancels, setID)
	m.mu.Unlock()

	if m.OnCompleted != nil {
		m.OnCompleted(snapshot)
	}
}

func (m *Manager) markFailed(setID int, errMsg string) {
	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok {
		m.mu.Unlock()
		return
	}
	item.Status = StatusFailed
	item.SpeedBytes = 0
	item.Error = errMsg
	snapshot := *item
	delete(m.cancels, setID)
	m.mu.Unlock()

	if m.OnProgress != nil {
		m.OnProgress(snapshot)
	}
}

func (m *Manager) markCancelled(setID int) {
	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok {
		m.mu.Unlock()
		return
	}
	item.Status = StatusCancelled
	item.SpeedBytes = 0
	snapshot := *item
	delete(m.cancels, setID)
	m.mu.Unlock()

	if m.OnProgress != nil {
		m.OnProgress(snapshot)
	}
}

func copyAndDelete(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	_ = in.Close()
	_ = os.Remove(src)
	return nil
}

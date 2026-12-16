package downloader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dosuma/internal/paths"
)

var sanitizeFilenameRegex = regexp.MustCompile(`[\\/:*?"<>|]`)

const (
	defaultMaxConcurrent    = 3
	queueStateVersion       = 1
	progressPersistInterval = time.Second
	downloadIdleTimeout     = 60 * time.Second
	downloadBufferSize      = 32 * 1024
)

var errRangeNotSatisfiable = errors.New("range not satisfiable")

// SanitizeFilename cleans illegal characters for filesystem storage.
func SanitizeFilename(name string) string {
	cleaned := sanitizeFilenameRegex.ReplaceAllString(name, "_")
	cleaned = strings.TrimSpace(cleaned)
	if len(cleaned) > 120 {
		cleaned = cleaned[:120]
	}
	return cleaned
}

type queueState struct {
	Version int            `json:"version"`
	Items   []DownloadItem `json:"items"`
}

// workerHandle ties a cancel func to one download attempt so stale workers
// cannot remove a newer attempt for the same set.
type workerHandle struct {
	gen    uint64
	cancel context.CancelFunc
}

type Manager struct {
	mu                sync.RWMutex
	items             map[int]*DownloadItem
	workers           map[int]*workerHandle
	generations       map[int]uint64
	generationCounter uint64

	maxConcurrent int
	activeWorkers int
	slotWait      chan struct{}

	client  *http.Client
	mirrors []Mirror

	statePath           string
	persistMu           sync.Mutex
	lastProgressPersist time.Time

	downloadDir string
	idleTimeout time.Duration

	OnProgress  func(item DownloadItem)
	OnCompleted func(item DownloadItem)
}

// NewManager creates a manager that persists queue state under the app data directory.
// It restores a previous queue when present and never starts downloads on its own.
func NewManager(maxConcurrent int) *Manager {
	statePath := ""
	if root, err := paths.AppDataRoot(); err == nil {
		statePath = filepath.Join(root, "downloads", "queue.json")
	}
	return NewManagerWithStatePath(maxConcurrent, statePath)
}

// NewManagerWithStatePath creates a manager with a custom state file.
// An empty path disables persistence.
func NewManagerWithStatePath(maxConcurrent int, statePath string) *Manager {
	if maxConcurrent < 1 {
		maxConcurrent = defaultMaxConcurrent
	}
	m := &Manager{
		items:         make(map[int]*DownloadItem),
		workers:       make(map[int]*workerHandle),
		generations:   make(map[int]uint64),
		maxConcurrent: maxConcurrent,
		slotWait:      make(chan struct{}),
		client:        newDownloadClient(),
		mirrors:       GetDefaultMirrors(),
		statePath:     statePath,
		idleTimeout:   downloadIdleTimeout,
	}
	m.loadState()
	return m
}

// newDownloadClient uses per-phase timeouts instead of a total request timeout,
// so slow but healthy downloads are not aborted.
func newDownloadClient() *http.Client {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          16,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ExpectContinueTimeout: time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
	}
	return &http.Client{Transport: transport}
}

// loadState restores persisted queue metadata. Restored pending/downloading
// items stay pending until ResumePending is called.
func (m *Manager) loadState() {
	if m.statePath == "" {
		return
	}
	data, err := os.ReadFile(m.statePath)
	if err != nil {
		return
	}
	var state queueState
	if err := json.Unmarshal(data, &state); err != nil {
		return
	}
	for _, item := range state.Items {
		if item.SetID <= 0 {
			continue
		}
		switch item.Status {
		case StatusCompleted, StatusFailed, StatusCancelled:
		default:
			item.Status = StatusPending
			item.SpeedBytes = 0
			item.Error = ""
			item.Progress = progressFromBytes(item.BytesRead, item.TotalBytes)
		}
		copied := item
		m.items[item.SetID] = &copied
	}
}

func progressFromBytes(bytesRead, totalBytes int64) float64 {
	if totalBytes <= 0 {
		return 0
	}
	progress := float64(bytesRead) / float64(totalBytes) * 100
	if progress > 100 {
		return 100
	}
	if progress < 0 {
		return 0
	}
	return progress
}

// Enqueue adds a download and starts a worker. Re-enqueueing a finished item
// resets it and keeps any resumable .tmp file on disk.
func (m *Manager) Enqueue(item DownloadItem) error {
	m.mu.Lock()
	existing, exists := m.items[item.SetID]
	if exists && (existing.Status == StatusPending || existing.Status == StatusDownloading) {
		m.mu.Unlock()
		return fmt.Errorf("download for beatmapset %d is already in progress", item.SetID)
	}

	item.Status = StatusPending
	item.Progress = 0
	item.BytesRead = 0
	item.TotalBytes = 0
	item.SpeedBytes = 0
	item.SavedPath = ""
	item.Error = ""
	item.CreatedAt = time.Now().Unix()
	copied := item
	m.items[item.SetID] = &copied

	gen := m.nextGenerationLocked(item.SetID)
	ctx, cancel := context.WithCancel(context.Background())
	m.workers[item.SetID] = &workerHandle{gen: gen, cancel: cancel}
	m.mu.Unlock()

	m.persist()
	go m.runWorker(ctx, item.SetID, gen)
	return nil
}

// ResumePending starts workers for restored or reloaded pending items and
// returns how many were started. Items already queued or downloading are skipped.
func (m *Manager) ResumePending() int {
	type pendingStart struct {
		setID int
		gen   uint64
		ctx   context.Context
	}

	m.mu.Lock()
	starts := make([]pendingStart, 0)
	for setID, item := range m.items {
		if item.Status != StatusPending {
			continue
		}
		if _, running := m.workers[setID]; running {
			continue
		}
		gen := m.nextGenerationLocked(setID)
		ctx, cancel := context.WithCancel(context.Background())
		m.workers[setID] = &workerHandle{gen: gen, cancel: cancel}
		starts = append(starts, pendingStart{setID: setID, gen: gen, ctx: ctx})
	}
	m.mu.Unlock()

	for _, start := range starts {
		go m.runWorker(start.ctx, start.setID, start.gen)
	}
	return len(starts)
}

// SetMaxConcurrent updates the slot limit immediately and wakes waiting workers.
func (m *Manager) SetMaxConcurrent(n int) {
	if n < 1 {
		n = 1
	}
	m.mu.Lock()
	m.maxConcurrent = n
	m.broadcastSlotsLocked()
	m.mu.Unlock()
}

// Cancel stops a pending or active download. Partial .tmp files are kept.
func (m *Manager) Cancel(setID int) bool {
	m.mu.Lock()
	item, exists := m.items[setID]
	if !exists || (item.Status != StatusPending && item.Status != StatusDownloading) {
		m.mu.Unlock()
		return false
	}

	item.Status = StatusCancelled
	item.SpeedBytes = 0
	snapshot := *item

	var cancel context.CancelFunc
	if handle, ok := m.workers[setID]; ok {
		cancel = handle.cancel
		delete(m.workers, setID)
	}
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	m.persist()
	m.notifyProgress(snapshot)
	return true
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

// ClearCompleted removes finished items and persists the empty state.
func (m *Manager) ClearCompleted() {
	var cancels []context.CancelFunc

	m.mu.Lock()
	for id, item := range m.items {
		if item.Status != StatusCompleted && item.Status != StatusCancelled && item.Status != StatusFailed {
			continue
		}
		delete(m.items, id)
		delete(m.generations, id)
		if handle, ok := m.workers[id]; ok {
			delete(m.workers, id)
			cancels = append(cancels, handle.cancel)
		}
	}
	m.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
	m.persist()
}

func (m *Manager) nextGenerationLocked(setID int) uint64 {
	m.generationCounter++
	m.generations[setID] = m.generationCounter
	return m.generationCounter
}

func (m *Manager) acquireSlot(ctx context.Context) error {
	for {
		m.mu.Lock()
		if m.activeWorkers < m.maxConcurrent {
			m.activeWorkers++
			m.mu.Unlock()
			return nil
		}
		wait := m.slotWait
		m.mu.Unlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-wait:
		}
	}
}

func (m *Manager) releaseSlot() {
	m.mu.Lock()
	if m.activeWorkers > 0 {
		m.activeWorkers--
	}
	m.broadcastSlotsLocked()
	m.mu.Unlock()
}

func (m *Manager) broadcastSlotsLocked() {
	close(m.slotWait)
	m.slotWait = make(chan struct{})
}

func (m *Manager) runWorker(ctx context.Context, setID int, gen uint64) {
	if err := m.acquireSlot(ctx); err != nil {
		m.markCancelled(setID, gen)
		m.finishWorker(setID, gen)
		return
	}
	defer m.releaseSlot()
	defer m.finishWorker(setID, gen)

	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok || m.generations[setID] != gen || item.Status != StatusPending {
		m.mu.Unlock()
		return
	}
	item.Status = StatusDownloading
	item.SpeedBytes = 0
	item.Error = ""
	noVideo := item.NoVideo
	title := item.Title
	artist := item.Artist
	snapshot := *item
	m.mu.Unlock()

	m.persist()
	m.notifyProgress(snapshot)

	dlDir, err := m.downloadDirectory()
	if err != nil {
		m.markFailed(setID, gen, "failed to get data directory: "+err.Error())
		return
	}
	if err := os.MkdirAll(dlDir, 0755); err != nil {
		m.markFailed(setID, gen, "failed to create download directory: "+err.Error())
		return
	}

	tmpFile, finalFile := downloadFilePaths(dlDir, setID, artist, title)
	mirrors := filterMirrorsForVideo(m.mirrors, noVideo)

	var lastErr error
	downloaded := false

	for _, mirror := range mirrors {
		if ctx.Err() != nil {
			m.markCancelled(setID, gen)
			return
		}

		mirrorURL := mirror.URL(setID, noVideo)
		err := m.downloadFromURL(ctx, setID, gen, mirrorURL, tmpFile)
		if err == nil {
			valErr := ValidateOszArchive(tmpFile)
			if valErr == nil {
				downloaded = true
				break
			}
			lastErr = fmt.Errorf("mirror %s produced corrupted archive: %w", mirror.Name, valErr)
			_ = os.Remove(tmpFile)
			continue
		}
		if ctx.Err() != nil {
			m.markCancelled(setID, gen)
			return
		}
		lastErr = fmt.Errorf("mirror %s failed: %w", mirror.Name, err)
	}

	if !downloaded {
		if lastErr == nil {
			lastErr = errors.New("no mirror available")
		}
		m.markFailed(setID, gen, fmt.Sprintf("all mirrors failed to download set %d (last error: %v)", setID, lastErr))
		return
	}

	_ = os.Remove(finalFile)
	if err := os.Rename(tmpFile, finalFile); err != nil {
		if errCopy := copyAndDelete(tmpFile, finalFile); errCopy != nil {
			m.markFailed(setID, gen, "failed to save final .osz archive: "+errCopy.Error())
			return
		}
	}
	m.markCompleted(setID, gen, finalFile)
}

func (m *Manager) downloadDirectory() (string, error) {
	if m.downloadDir != "" {
		return m.downloadDir, nil
	}
	root, err := paths.AppDataRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "downloads"), nil
}

func downloadFilePaths(dir string, setID int, artist, title string) (string, string) {
	safeName := fmt.Sprintf("%d %s - %s", setID, SanitizeFilename(artist), SanitizeFilename(title))
	return filepath.Join(dir, safeName+".tmp"), filepath.Join(dir, safeName+".osz")
}

// downloadFromURL resumes an existing .tmp when possible. A 416 response
// discards the partial file and retries once from scratch.
func (m *Manager) downloadFromURL(ctx context.Context, setID int, gen uint64, rawURL, tmpPath string) error {
	var offset int64
	if info, err := os.Stat(tmpPath); err == nil && info.Size() > 0 {
		offset = info.Size()
	}

	err := m.downloadAttempt(ctx, setID, gen, rawURL, tmpPath, offset)
	if errors.Is(err, errRangeNotSatisfiable) && offset > 0 {
		_ = os.Remove(tmpPath)
		return m.downloadAttempt(ctx, setID, gen, rawURL, tmpPath, 0)
	}
	return err
}

func (m *Manager) downloadAttempt(ctx context.Context, setID int, gen uint64, rawURL, tmpPath string, offset int64) error {
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Dosuma/0.1.0 (osu beatmap downloader)")
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusPartialContent:
	case http.StatusOK:
		// the mirror ignored Range; restart from zero
		offset = 0
	case http.StatusRequestedRangeNotSatisfiable:
		return errRangeNotSatisfiable
	default:
		return fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	totalBytes := int64(0)
	if resp.StatusCode == http.StatusPartialContent {
		if total, ok := totalFromContentRange(resp.Header.Get("Content-Range")); ok {
			totalBytes = total
		} else if resp.ContentLength >= 0 {
			totalBytes = offset + resp.ContentLength
		}
	} else if resp.ContentLength >= 0 {
		totalBytes = resp.ContentLength
	}

	flags := os.O_CREATE | os.O_WRONLY
	if offset > 0 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	out, err := os.OpenFile(tmpPath, flags, 0644)
	if err != nil {
		return err
	}
	defer out.Close()

	if offset > 0 {
		m.updateProgress(setID, gen, offset, totalBytes, 0)
	}

	var idleTimedOut atomic.Bool
	timer := time.AfterFunc(m.idleTimeout, func() {
		idleTimedOut.Store(true)
		cancel()
	})
	defer timer.Stop()

	buf := make([]byte, downloadBufferSize)
	downloadedBytes := offset
	lastUpdate := time.Now()
	var bytesSinceLastUpdate int64

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			timer.Reset(m.idleTimeout)
			if _, writeErr := out.Write(buf[:n]); writeErr != nil {
				return writeErr
			}
			downloadedBytes += int64(n)
			bytesSinceLastUpdate += int64(n)

			now := time.Now()
			elapsed := now.Sub(lastUpdate)
			if elapsed >= 250*time.Millisecond {
				speed := int64(float64(bytesSinceLastUpdate) / elapsed.Seconds())
				m.updateProgress(setID, gen, downloadedBytes, totalBytes, speed)
				lastUpdate = now
				bytesSinceLastUpdate = 0
			}
		}

		if readErr != nil {
			if readErr == io.EOF {
				m.updateProgress(setID, gen, downloadedBytes, totalBytes, 0)
				return nil
			}
			if idleTimedOut.Load() {
				return fmt.Errorf("download stalled: no data for %s", m.idleTimeout)
			}
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return readErr
		}
	}
}

func totalFromContentRange(value string) (int64, bool) {
	value = strings.TrimSpace(value)
	slash := strings.LastIndexByte(value, '/')
	if slash < 0 {
		return 0, false
	}
	totalText := strings.TrimSpace(value[slash+1:])
	if totalText == "" || totalText == "*" {
		return 0, false
	}
	total, err := strconv.ParseInt(totalText, 10, 64)
	if err != nil || total <= 0 {
		return 0, false
	}
	return total, true
}

func (m *Manager) updateProgress(setID int, gen uint64, bytesRead, totalBytes, speed int64) {
	if totalBytes < 0 {
		totalBytes = 0
	}

	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok || m.generations[setID] != gen || item.Status != StatusDownloading {
		m.mu.Unlock()
		return
	}

	item.BytesRead = bytesRead
	item.TotalBytes = totalBytes
	item.SpeedBytes = speed
	item.Progress = progressFromBytes(bytesRead, totalBytes)
	snapshot := *item

	persist := time.Since(m.lastProgressPersist) >= progressPersistInterval
	if persist {
		m.lastProgressPersist = time.Now()
	}
	m.mu.Unlock()

	m.notifyProgress(snapshot)
	if persist {
		m.persist()
	}
}

func (m *Manager) markCompleted(setID int, gen uint64, path string) {
	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok || m.generations[setID] != gen || item.Status != StatusDownloading {
		m.mu.Unlock()
		return
	}
	item.Status = StatusCompleted
	item.Progress = 100
	item.SpeedBytes = 0
	item.Error = ""
	item.SavedPath = path
	snapshot := *item
	m.mu.Unlock()

	m.persist()
	if m.OnCompleted != nil {
		m.OnCompleted(snapshot)
	}
}

func (m *Manager) markFailed(setID int, gen uint64, errMsg string) {
	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok || m.generations[setID] != gen || (item.Status != StatusPending && item.Status != StatusDownloading) {
		m.mu.Unlock()
		return
	}
	item.Status = StatusFailed
	item.SpeedBytes = 0
	item.Error = errMsg
	snapshot := *item
	m.mu.Unlock()

	m.persist()
	m.notifyProgress(snapshot)
}

func (m *Manager) markCancelled(setID int, gen uint64) {
	m.mu.Lock()
	item, ok := m.items[setID]
	if !ok || m.generations[setID] != gen || (item.Status != StatusPending && item.Status != StatusDownloading) {
		m.mu.Unlock()
		return
	}
	item.Status = StatusCancelled
	item.SpeedBytes = 0
	snapshot := *item
	m.mu.Unlock()

	m.persist()
	m.notifyProgress(snapshot)
}

func (m *Manager) finishWorker(setID int, gen uint64) {
	m.mu.Lock()
	handle, ok := m.workers[setID]
	if ok && handle.gen == gen {
		delete(m.workers, setID)
	}
	m.mu.Unlock()

	if ok && handle.gen == gen {
		handle.cancel()
	}
}

func (m *Manager) notifyProgress(item DownloadItem) {
	if m.OnProgress != nil {
		m.OnProgress(item)
	}
}

// persist snapshots the queue under the state lock, then writes outside it so
// disk I/O never blocks workers or API readers.
func (m *Manager) persist() {
	if m.statePath == "" {
		return
	}
	m.persistMu.Lock()
	defer m.persistMu.Unlock()

	m.mu.RLock()
	items := make([]DownloadItem, 0, len(m.items))
	for _, item := range m.items {
		items = append(items, *item)
	}
	m.mu.RUnlock()

	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt != items[j].CreatedAt {
			return items[i].CreatedAt < items[j].CreatedAt
		}
		return items[i].SetID < items[j].SetID
	})

	data, err := json.MarshalIndent(queueState{Version: queueStateVersion, Items: items}, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(m.statePath), 0755); err != nil {
		return
	}
	tmpPath := m.statePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return
	}
	if err := os.Rename(tmpPath, m.statePath); err != nil {
		_ = os.Remove(tmpPath)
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

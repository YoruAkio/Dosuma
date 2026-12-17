package downloader

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSanitizeFilename(t *testing.T) {
	input := `Camellia / feat. Nanahira: "Can You Understand?" <3 | *Special*`
	cleaned := SanitizeFilename(input)
	if cleaned == "" {
		t.Fatal("expected non-empty cleaned filename")
	}
	for _, bad := range []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"} {
		if contains := filepath.Clean(cleaned); filepath.Base(contains) != cleaned {
			t.Errorf("cleaned filename contains invalid path separators: %s", cleaned)
		}
		_ = bad
	}
}

func TestValidateOszArchive(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "dosuma-val-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// 1. Invalid / empty file
	emptyPath := filepath.Join(tmpDir, "empty.osz")
	if err := os.WriteFile(emptyPath, []byte("too short"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateOszArchive(emptyPath); err == nil {
		t.Error("expected error for tiny non-zip file, got nil")
	}

	// 2. Valid zip but no .osu files
	noOsuPath := filepath.Join(tmpDir, "no_osu.osz")
	createZip(t, noOsuPath, map[string]string{
		"bg.jpg": "image data filler content to pass 512 byte limit....................................................................................................................................................................................................................................................................................................................................................................................................................................................................................................................................",
	})
	if err := ValidateOszArchive(noOsuPath); err == nil {
		t.Error("expected error for zip missing .osu file, got nil")
	}

	// 3. Valid zip with .osu file
	validPath := filepath.Join(tmpDir, "valid.osz")
	createZip(t, validPath, map[string]string{
		"map.osu": "osu file format v14...............................................................................................................................................................................................................................................................................................................................................................................................................................................................................................................................",
	})
	if err := ValidateOszArchive(validPath); err != nil {
		t.Errorf("expected valid zip with .osu file to pass, got: %v", err)
	}
}

func createZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	w := zip.NewWriter(f)
	for name, content := range files {
		wf, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := wf.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

func validOszBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create("map.osu")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("osu file format v14\n" + strings.Repeat("x", 600))); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func newTestManager(t *testing.T, maxConcurrent int, statePath string) *Manager {
	t.Helper()
	m := NewManagerWithStatePath(maxConcurrent, statePath)
	m.downloadDir = t.TempDir()
	m.idleTimeout = 10 * time.Second
	return m
}

func setTestMirrors(m *Manager, urls ...string) {
	m.mirrors = make([]Mirror, 0, len(urls))
	for i, rawURL := range urls {
		url := rawURL
		m.mirrors = append(m.mirrors, Mirror{
			Name:            fmt.Sprintf("test-%d", i),
			SupportsNoVideo: true,
			URL: func(int, bool) string {
				return url
			},
		})
	}
}

func waitForCondition(t *testing.T, timeout time.Duration, description string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", description)
}

func requireItem(t *testing.T, m *Manager, setID int) DownloadItem {
	t.Helper()
	item, ok := m.Get(setID)
	if !ok {
		t.Fatalf("expected item %d to exist", setID)
	}
	return item
}

func readQueueState(t *testing.T, path string) queueState {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read queue state: %v", err)
	}
	var state queueState
	if err := json.Unmarshal(data, &state); err != nil {
		t.Fatalf("decode queue state: %v", err)
	}
	return state
}

func TestMirrorsForNoVideo(t *testing.T) {
	all := MirrorsFor(false)
	if len(all) == 0 {
		t.Fatal("expected default mirrors")
	}

	noVideo := MirrorsFor(true)
	if len(noVideo) == 0 {
		t.Fatal("expected no-video capable mirrors")
	}

	names := make([]string, 0, len(noVideo))
	for _, mirror := range noVideo {
		names = append(names, mirror.Name)
		if !mirror.SupportsNoVideo {
			t.Errorf("mirror %s cannot honor no-video requests", mirror.Name)
		}
		if mirror.Name == "BeatConnect" {
			t.Errorf("beatconnect should be skipped when no-video is requested")
		}
		url := mirror.URL(123, true)
		if mirror.Name == "Sayobot" {
			if !strings.Contains(url, "/mini/") {
				t.Errorf("sayobot no-video URL should use the mini path, got %s", url)
			}
			continue
		}
		if !strings.Contains(url, "noVideo") {
			t.Errorf("mirror %s no-video URL is missing a noVideo parameter: %s", mirror.Name, url)
		}
	}

	joined := strings.Join(names, ",")
	if !strings.Contains(joined, "osu.direct") {
		t.Errorf("expected osu.direct to support no-video, got %v", names)
	}
	if !strings.Contains(joined, "Catboy") || !strings.Contains(joined, "Nerinyan") || !strings.Contains(joined, "Sayobot") {
		t.Errorf("missing capable mirrors in cascade: %v", names)
	}
	wantOrder := []string{"osu.direct", "Nerinyan", "Sayobot", "Catboy (Mino)"}
	if len(names) != len(wantOrder) {
		t.Fatalf("unexpected no-video cascade length: %v", names)
	}
	for i, want := range wantOrder {
		if names[i] != want {
			t.Errorf("mirror order[%d] = %q, want %q", i, names[i], want)
		}
	}

	for _, mirror := range all {
		if mirror.Name == "BeatConnect" && mirror.SupportsNoVideo {
			t.Error("beatconnect should not claim no-video support")
		}
	}
}

func TestSetMaxConcurrentGrowsWaitingWorkers(t *testing.T) {
	m := NewManagerWithStatePath(1, "")
	if err := m.acquireSlot(context.Background()); err != nil {
		t.Fatalf("acquire first slot: %v", err)
	}

	waiting := make(chan error, 1)
	go func() {
		waiting <- m.acquireSlot(context.Background())
	}()

	select {
	case err := <-waiting:
		t.Fatalf("second slot acquired while max was 1: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	m.SetMaxConcurrent(2)
	select {
	case err := <-waiting:
		if err != nil {
			t.Fatalf("acquire after increasing concurrency: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiting worker did not start after increasing concurrency")
	}

	m.releaseSlot()
	m.releaseSlot()

	m.mu.RLock()
	active := m.activeWorkers
	m.mu.RUnlock()
	if active != 0 {
		t.Fatalf("expected no active slots after release, got %d", active)
	}
}

func TestSetMaxConcurrentShrinksWaitingWorkers(t *testing.T) {
	m := NewManagerWithStatePath(2, "")
	if err := m.acquireSlot(context.Background()); err != nil {
		t.Fatalf("acquire first slot: %v", err)
	}
	if err := m.acquireSlot(context.Background()); err != nil {
		t.Fatalf("acquire second slot: %v", err)
	}

	m.SetMaxConcurrent(1)
	m.releaseSlot()

	waiting := make(chan error, 1)
	go func() {
		waiting <- m.acquireSlot(context.Background())
	}()

	select {
	case err := <-waiting:
		t.Fatalf("worker started while one slot was still active after shrinking: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	m.releaseSlot()
	select {
	case err := <-waiting:
		if err != nil {
			t.Fatalf("acquire after freeing a slot: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiting worker did not start after a slot was freed")
	}
	m.releaseSlot()
}

func TestGenerationsStayUniqueAfterClearCompleted(t *testing.T) {
	m := NewManagerWithStatePath(1, "")
	m.mu.Lock()
	first := m.nextGenerationLocked(7)
	delete(m.generations, 7)
	second := m.nextGenerationLocked(7)
	m.mu.Unlock()
	if second <= first {
		t.Fatalf("generation was reused after clear: first=%d second=%d", first, second)
	}
}

func TestAcquireSlotRespectsCancellation(t *testing.T) {
	m := NewManagerWithStatePath(1, "")
	if err := m.acquireSlot(context.Background()); err != nil {
		t.Fatalf("acquire first slot: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	waiting := make(chan error, 1)
	go func() {
		waiting <- m.acquireSlot(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-waiting:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiting acquire did not observe cancellation")
	}

	m.releaseSlot()
	m.mu.RLock()
	active := m.activeWorkers
	m.mu.RUnlock()
	if active != 0 {
		t.Fatalf("expected no active slots, got %d", active)
	}
}

func TestManagerSetMaxConcurrentAppliesToActiveQueue(t *testing.T) {
	osz := validOszBytes(t)
	release := make(chan struct{})
	var mu sync.Mutex
	active, maxActive := 0, 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		active++
		if active > maxActive {
			maxActive = active
		}
		mu.Unlock()
		defer func() {
			mu.Lock()
			active--
			mu.Unlock()
		}()

		<-release
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(osz)
	}))
	defer srv.Close()

	m := newTestManager(t, 1, "")
	setTestMirrors(m, srv.URL)

	for id := 1; id <= 3; id++ {
		if err := m.Enqueue(DownloadItem{SetID: id, Title: fmt.Sprintf("Set %d", id), Artist: "Artist"}); err != nil {
			t.Fatalf("enqueue %d: %v", id, err)
		}
	}

	waitForCondition(t, 3*time.Second, "one active download", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return active == 1
	})

	m.SetMaxConcurrent(2)
	waitForCondition(t, 3*time.Second, "two active downloads", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return active == 2
	})

	m.SetMaxConcurrent(3)
	waitForCondition(t, 3*time.Second, "three active downloads", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return active == 3
	})

	close(release)
	for id := 1; id <= 3; id++ {
		setID := id
		waitForCondition(t, 5*time.Second, fmt.Sprintf("set %d completed", setID), func() bool {
			item, ok := m.Get(setID)
			return ok && item.Status == StatusCompleted
		})
	}

	mu.Lock()
	gotMax := maxActive
	mu.Unlock()
	if gotMax != 3 {
		t.Fatalf("expected concurrency to reach 3, got %d", gotMax)
	}
}

func TestManagerLoadsPersistedQueueWithoutAutoStart(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "queue.json")
	state := queueState{
		Version: queueStateVersion,
		Items: []DownloadItem{
			{SetID: 1, Title: "Pending", Artist: "A", Status: StatusPending, BytesRead: 50, TotalBytes: 200, SpeedBytes: 123, Error: "stale", CreatedAt: 1},
			{SetID: 2, Title: "Downloading", Artist: "B", Status: StatusDownloading, BytesRead: 100, TotalBytes: 400, SpeedBytes: 55, Error: "stale", CreatedAt: 2},
			{SetID: 3, Title: "Done", Artist: "C", Status: StatusCompleted, Progress: 100, SavedPath: "/tmp/done.osz", CreatedAt: 3},
			{SetID: 4, Title: "Failed", Artist: "D", Status: StatusFailed, Error: "boom", CreatedAt: 4},
			{SetID: 5, Title: "Cancelled", Artist: "E", Status: StatusCancelled, CreatedAt: 5},
		},
	}
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, data, 0644); err != nil {
		t.Fatal(err)
	}

	m := newTestManager(t, 2, statePath)

	pending := requireItem(t, m, 1)
	if pending.Status != StatusPending || pending.SpeedBytes != 0 || pending.Error != "" {
		t.Fatalf("unexpected restored pending item: %+v", pending)
	}
	if pending.BytesRead != 50 || pending.TotalBytes != 200 || pending.Progress != 25 {
		t.Fatalf("pending resume metadata was not preserved: %+v", pending)
	}

	downloading := requireItem(t, m, 2)
	if downloading.Status != StatusPending || downloading.SpeedBytes != 0 || downloading.Error != "" {
		t.Fatalf("downloading item was not restored as pending: %+v", downloading)
	}
	if downloading.BytesRead != 100 || downloading.TotalBytes != 400 || downloading.Progress != 25 {
		t.Fatalf("downloading resume metadata was not preserved: %+v", downloading)
	}

	if item := requireItem(t, m, 3); item.Status != StatusCompleted || item.SavedPath != "/tmp/done.osz" {
		t.Fatalf("completed item was not restored: %+v", item)
	}
	if item := requireItem(t, m, 4); item.Status != StatusFailed || item.Error != "boom" {
		t.Fatalf("failed item was not restored: %+v", item)
	}
	if item := requireItem(t, m, 5); item.Status != StatusCancelled {
		t.Fatalf("cancelled item was not restored: %+v", item)
	}

	var requests atomic.Int32
	osz := validOszBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer srv.Close()
	setTestMirrors(m, srv.URL)

	time.Sleep(100 * time.Millisecond)
	if got := requests.Load(); got != 0 {
		t.Fatalf("manager auto-started downloads on load: %d requests", got)
	}

	if got := m.ResumePending(); got != 2 {
		t.Fatalf("expected 2 resumed items, got %d", got)
	}
	if got := m.ResumePending(); got != 0 {
		t.Fatalf("expected no duplicate starts, got %d", got)
	}

	for _, setID := range []int{1, 2} {
		id := setID
		waitForCondition(t, 5*time.Second, fmt.Sprintf("set %d completed", id), func() bool {
			item, ok := m.Get(id)
			return ok && item.Status == StatusCompleted
		})
	}
	if got := requests.Load(); got != 2 {
		t.Fatalf("expected two download requests, got %d", got)
	}

	waitForCondition(t, 2*time.Second, "completed state persisted", func() bool {
		state := readQueueState(t, statePath)
		completed := 0
		for _, item := range state.Items {
			if (item.SetID == 1 || item.SetID == 2) && item.Status == StatusCompleted {
				completed++
			}
		}
		return completed == 2
	})
}

func TestManagerPersistsQueueTransitions(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "queue.json")
	m := newTestManager(t, 1, statePath)

	osz := validOszBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(osz[:16])
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	setTestMirrors(m, srv.URL)

	if err := m.Enqueue(DownloadItem{SetID: 10, Title: "Persisted", Artist: "Artist"}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	waitForCondition(t, 2*time.Second, "enqueue persisted", func() bool {
		state := readQueueState(t, statePath)
		return len(state.Items) == 1 && state.Items[0].SetID == 10
	})

	waitForCondition(t, 2*time.Second, "download started", func() bool {
		item, ok := m.Get(10)
		return ok && item.Status == StatusDownloading
	})

	tmpPath, _ := downloadFilePaths(m.downloadDir, 10, "Artist", "Persisted")
	waitForCondition(t, 2*time.Second, "partial bytes written", func() bool {
		info, err := os.Stat(tmpPath)
		return err == nil && info.Size() > 0
	})

	waitForCondition(t, 2*time.Second, "downloading state persisted", func() bool {
		state := readQueueState(t, statePath)
		return len(state.Items) == 1 && state.Items[0].Status == StatusDownloading
	})

	if !m.Cancel(10) {
		t.Fatal("expected cancel to succeed")
	}
	if item := requireItem(t, m, 10); item.Status != StatusCancelled {
		t.Fatalf("expected cancelled item, got %+v", item)
	}
	waitForCondition(t, 2*time.Second, "cancelled state persisted", func() bool {
		state := readQueueState(t, statePath)
		return len(state.Items) == 1 && state.Items[0].Status == StatusCancelled
	})

	waitForCondition(t, 2*time.Second, "worker cleanup after cancel", func() bool {
		m.mu.RLock()
		defer m.mu.RUnlock()
		return len(m.workers) == 0 && m.activeWorkers == 0
	})

	if info, err := os.Stat(tmpPath); err != nil || info.Size() == 0 {
		t.Fatalf("expected partial .tmp to survive cancellation: info=%v err=%v", info, err)
	}

	m.ClearCompleted()
	state := readQueueState(t, statePath)
	if len(state.Items) != 0 {
		t.Fatalf("expected empty persisted queue after clear, got %+v", state.Items)
	}

	time.Sleep(50 * time.Millisecond)
	state = readQueueState(t, statePath)
	if len(state.Items) != 0 {
		t.Fatalf("cleared item was persisted again, got %+v", state.Items)
	}
}

func TestEnqueueRejectsActiveItemAndRestartsFinishedItem(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "queue.json")
	m := newTestManager(t, 1, statePath)

	release := make(chan struct{})
	var requests atomic.Int32
	osz := validOszBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		<-release
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer srv.Close()
	setTestMirrors(m, srv.URL)

	item := DownloadItem{SetID: 20, Title: "Retry", Artist: "Artist"}
	if err := m.Enqueue(item); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if err := m.Enqueue(item); err == nil {
		t.Fatal("expected enqueue to reject an active item")
	}

	waitForCondition(t, 2*time.Second, "download started", func() bool {
		current, ok := m.Get(20)
		return ok && current.Status == StatusDownloading
	})
	close(release)

	waitForCondition(t, 5*time.Second, "first completion", func() bool {
		current, ok := m.Get(20)
		return ok && current.Status == StatusCompleted
	})

	m.ClearCompleted()
	if _, ok := m.Get(20); ok {
		t.Fatal("expected clear completed to remove the finished item")
	}

	if err := m.Enqueue(item); err != nil {
		t.Fatalf("re-enqueue finished item: %v", err)
	}
	waitForCondition(t, 5*time.Second, "second completion", func() bool {
		current, ok := m.Get(20)
		return ok && current.Status == StatusCompleted && requests.Load() >= 2
	})

	current := requireItem(t, m, 20)
	if current.Progress != 100 || current.Error != "" || current.SavedPath == "" {
		t.Fatalf("unexpected completed item after retry: %+v", current)
	}
}

func TestManagerCleansUpWorkersAfterCompletionAndFailure(t *testing.T) {
	osz := validOszBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/fail") {
			http.Error(w, "missing", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer srv.Close()

	statePath := filepath.Join(t.TempDir(), "queue.json")
	m := newTestManager(t, 2, statePath)
	m.mirrors = []Mirror{{
		Name:            "test",
		SupportsNoVideo: true,
		URL: func(setID int, _ bool) string {
			if setID == 1 {
				return srv.URL + "/ok"
			}
			return srv.URL + "/fail"
		},
	}}

	if err := m.Enqueue(DownloadItem{SetID: 1, Title: "Good", Artist: "Artist"}); err != nil {
		t.Fatalf("enqueue good: %v", err)
	}
	if err := m.Enqueue(DownloadItem{SetID: 2, Title: "Bad", Artist: "Artist"}); err != nil {
		t.Fatalf("enqueue bad: %v", err)
	}

	waitForCondition(t, 5*time.Second, "good item completed", func() bool {
		item, ok := m.Get(1)
		return ok && item.Status == StatusCompleted
	})
	waitForCondition(t, 5*time.Second, "bad item failed", func() bool {
		item, ok := m.Get(2)
		return ok && item.Status == StatusFailed && item.Error != ""
	})
	waitForCondition(t, 2*time.Second, "worker handles removed", func() bool {
		m.mu.RLock()
		defer m.mu.RUnlock()
		return len(m.workers) == 0 && m.activeWorkers == 0
	})
	waitForCondition(t, 2*time.Second, "terminal states persisted", func() bool {
		state := readQueueState(t, statePath)
		statuses := make(map[int]DownloadStatus, len(state.Items))
		for _, item := range state.Items {
			statuses[item.SetID] = item.Status
		}
		return statuses[1] == StatusCompleted && statuses[2] == StatusFailed
	})
}

func TestDownloadResumesFromPartialFile(t *testing.T) {
	osz := validOszBytes(t)
	split := len(osz) / 2

	var mu sync.Mutex
	gotRange := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotRange = r.Header.Get("Range")
		mu.Unlock()

		if r.Header.Get("Range") == fmt.Sprintf("bytes=%d-", split) {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", split, len(osz)-1, len(osz)))
			w.Header().Set("Content-Length", strconv.Itoa(len(osz)-split))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(osz[split:])
			return
		}

		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer srv.Close()

	m := newTestManager(t, 1, "")
	setTestMirrors(m, srv.URL)

	item := DownloadItem{SetID: 42, Title: "Range", Artist: "Tester"}
	tmpPath, finalPath := downloadFilePaths(m.downloadDir, item.SetID, item.Artist, item.Title)
	if err := os.WriteFile(tmpPath, osz[:split], 0644); err != nil {
		t.Fatal(err)
	}

	if err := m.Enqueue(item); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitForCondition(t, 5*time.Second, "resumed download completed", func() bool {
		current, ok := m.Get(42)
		return ok && current.Status == StatusCompleted
	})

	mu.Lock()
	rangeHeader := gotRange
	mu.Unlock()
	if rangeHeader != fmt.Sprintf("bytes=%d-", split) {
		t.Fatalf("expected range request from offset %d, got %q", split, rangeHeader)
	}

	got, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatalf("read final archive: %v", err)
	}
	if !bytes.Equal(got, osz) {
		t.Fatal("resumed archive does not match source bytes")
	}
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Fatalf("expected .tmp to be renamed away, stat err=%v", err)
	}

	current := requireItem(t, m, 42)
	if current.BytesRead != int64(len(osz)) || current.TotalBytes != int64(len(osz)) {
		t.Fatalf("unexpected byte counters: %+v", current)
	}
	if current.Progress != 100 {
		t.Fatalf("expected 100%% progress, got %f", current.Progress)
	}
}

func TestDownloadRestartsWhenMirrorIgnoresRange(t *testing.T) {
	osz := validOszBytes(t)

	var mu sync.Mutex
	gotRange := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotRange = r.Header.Get("Range")
		mu.Unlock()
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer srv.Close()

	m := newTestManager(t, 1, "")
	setTestMirrors(m, srv.URL)

	item := DownloadItem{SetID: 43, Title: "Restart", Artist: "Tester"}
	tmpPath, finalPath := downloadFilePaths(m.downloadDir, item.SetID, item.Artist, item.Title)
	if err := os.WriteFile(tmpPath, bytes.Repeat([]byte("z"), 64), 0644); err != nil {
		t.Fatal(err)
	}

	if err := m.Enqueue(item); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitForCondition(t, 5*time.Second, "download completed despite ignored range", func() bool {
		current, ok := m.Get(43)
		return ok && current.Status == StatusCompleted
	})

	mu.Lock()
	rangeHeader := gotRange
	mu.Unlock()
	if rangeHeader == "" {
		t.Fatal("expected the manager to request a range from the existing .tmp")
	}

	got, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatalf("read final archive: %v", err)
	}
	if !bytes.Equal(got, osz) {
		t.Fatal("mirror that ignored range left stale bytes in the archive")
	}
}

func TestDownloadRetriesAfterRangeNotSatisfiable(t *testing.T) {
	osz := validOszBytes(t)
	var requests atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("Range") != "" {
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer srv.Close()

	m := newTestManager(t, 1, "")
	setTestMirrors(m, srv.URL)

	item := DownloadItem{SetID: 44, Title: "Satisfiable", Artist: "Tester"}
	tmpPath, finalPath := downloadFilePaths(m.downloadDir, item.SetID, item.Artist, item.Title)
	stale := append(append([]byte{}, osz...), bytes.Repeat([]byte("x"), 32)...)
	if err := os.WriteFile(tmpPath, stale, 0644); err != nil {
		t.Fatal(err)
	}

	if err := m.Enqueue(item); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitForCondition(t, 5*time.Second, "download completed after 416 retry", func() bool {
		current, ok := m.Get(44)
		return ok && current.Status == StatusCompleted
	})
	if got := requests.Load(); got != 2 {
		t.Fatalf("expected a 416 then a fresh request, got %d requests", got)
	}

	got, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatalf("read final archive: %v", err)
	}
	if !bytes.Equal(got, osz) {
		t.Fatal("fresh download after 416 does not match source bytes")
	}
}

func TestDownloadIdleTimeoutFallsBackToNextMirror(t *testing.T) {
	osz := validOszBytes(t)

	stalled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(osz[:10])
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		<-r.Context().Done()
	}))
	defer stalled.Close()

	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer healthy.Close()

	m := newTestManager(t, 1, "")
	m.idleTimeout = 100 * time.Millisecond
	m.mirrors = []Mirror{
		{Name: "stalled", SupportsNoVideo: true, URL: func(int, bool) string { return stalled.URL }},
		{Name: "healthy", SupportsNoVideo: true, URL: func(int, bool) string { return healthy.URL }},
	}

	if err := m.Enqueue(DownloadItem{SetID: 45, Title: "Stalled", Artist: "Tester"}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitForCondition(t, 5*time.Second, "fallback completed after idle timeout", func() bool {
		current, ok := m.Get(45)
		return ok && current.Status == StatusCompleted
	})

	_, finalPath := downloadFilePaths(m.downloadDir, 45, "Tester", "Stalled")
	got, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatalf("read final archive: %v", err)
	}
	if !bytes.Equal(got, osz) {
		t.Fatal("fallback archive does not match source bytes")
	}
}

func TestEnqueueFailedItemResumesPartialFile(t *testing.T) {
	osz := validOszBytes(t)
	split := len(osz) / 2
	var requests atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := requests.Add(1)
		if attempt == 1 {
			w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(osz[:split])
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			panic(http.ErrAbortHandler)
		}

		if r.Header.Get("Range") != fmt.Sprintf("bytes=%d-", split) {
			t.Errorf("expected resumed range request, got %q", r.Header.Get("Range"))
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", split, len(osz)-1, len(osz)))
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)-split))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(osz[split:])
	}))
	defer srv.Close()

	m := newTestManager(t, 1, "")
	setTestMirrors(m, srv.URL)

	item := DownloadItem{SetID: 48, Title: "Resume Retry", Artist: "Tester"}
	if err := m.Enqueue(item); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitForCondition(t, 5*time.Second, "first attempt failed", func() bool {
		current, ok := m.Get(48)
		return ok && current.Status == StatusFailed
	})

	tmpPath, _ := downloadFilePaths(m.downloadDir, item.SetID, item.Artist, item.Title)
	info, err := os.Stat(tmpPath)
	if err != nil {
		t.Fatalf("expected partial .tmp to survive failure: %v", err)
	}
	if info.Size() != int64(split) {
		t.Fatalf("expected %d partial bytes, got %d", split, info.Size())
	}

	if err := m.Enqueue(item); err != nil {
		t.Fatalf("re-enqueue failed item: %v", err)
	}
	waitForCondition(t, 5*time.Second, "resumed retry completed", func() bool {
		current, ok := m.Get(48)
		return ok && current.Status == StatusCompleted
	})
	if got := requests.Load(); got != 2 {
		t.Fatalf("expected two requests, got %d", got)
	}

	_, finalPath := downloadFilePaths(m.downloadDir, item.SetID, item.Artist, item.Title)
	got, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatalf("read final archive: %v", err)
	}
	if !bytes.Equal(got, osz) {
		t.Fatal("resumed retry archive does not match source bytes")
	}
}

func TestManagerSkipsMirrorsWithoutNoVideoSupport(t *testing.T) {
	osz := validOszBytes(t)
	var blockedRequests atomic.Int32
	var gotNoVideo atomic.Bool

	blocked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		blockedRequests.Add(1)
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer blocked.Close()

	capable := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer capable.Close()

	m := newTestManager(t, 1, "")
	m.mirrors = []Mirror{
		{Name: "full-only", SupportsNoVideo: false, URL: func(int, bool) string { return blocked.URL }},
		{Name: "no-video", SupportsNoVideo: true, URL: func(_ int, noVideo bool) string {
			gotNoVideo.Store(noVideo)
			return capable.URL
		}},
	}

	if err := m.Enqueue(DownloadItem{SetID: 46, Title: "No Video", Artist: "Tester", NoVideo: true}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitForCondition(t, 5*time.Second, "no-video download completed", func() bool {
		current, ok := m.Get(46)
		return ok && current.Status == StatusCompleted
	})

	if got := blockedRequests.Load(); got != 0 {
		t.Fatalf("mirror without no-video support was used %d times", got)
	}
	if !gotNoVideo.Load() {
		t.Fatal("capable mirror was not asked for the no-video variant")
	}

	failing := newTestManager(t, 1, "")
	failing.mirrors = []Mirror{
		{Name: "full-only", SupportsNoVideo: false, URL: func(int, bool) string { return blocked.URL }},
	}
	if err := failing.Enqueue(DownloadItem{SetID: 47, Title: "No Video", Artist: "Tester", NoVideo: true}); err != nil {
		t.Fatalf("enqueue failing case: %v", err)
	}
	waitForCondition(t, 5*time.Second, "no-video download failed without capable mirrors", func() bool {
		current, ok := failing.Get(47)
		return ok && current.Status == StatusFailed && strings.Contains(current.Error, "no mirror available")
	})
	if got := blockedRequests.Load(); got != 0 {
		t.Fatalf("full-only mirror was used for a no-video request: %d requests", got)
	}
}

func TestManagerPersistsMultipleCompletedAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "queue.json")
	m := newTestManager(t, 2, statePath)

	osz := validOszBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(osz)))
		_, _ = w.Write(osz)
	}))
	defer srv.Close()
	setTestMirrors(m, srv.URL)

	for _, id := range []int{101, 102, 103} {
		err := m.Enqueue(DownloadItem{
			SetID:    id,
			Title:    fmt.Sprintf("Map %d", id),
			Artist:   "Artist",
			Creator:  "Mapper",
			CoverURL: fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/list.jpg", id),
		})
		if err != nil {
			t.Fatalf("enqueue %d: %v", id, err)
		}
		time.Sleep(2 * time.Millisecond)
	}

	for _, id := range []int{101, 102, 103} {
		setID := id
		waitForCondition(t, 5*time.Second, fmt.Sprintf("set %d completed", setID), func() bool {
			item, ok := m.Get(setID)
			return ok && item.Status == StatusCompleted
		})
	}
	m.Flush()

	reloaded := NewManagerWithStatePath(2, statePath)
	items := reloaded.List()
	if len(items) != 3 {
		t.Fatalf("reloaded %d items, want 3: %+v", len(items), items)
	}
	wantIDs := []int{103, 102, 101}
	for i, wantID := range wantIDs {
		item := items[i]
		if item.SetID != wantID {
			t.Errorf("items[%d].SetID = %d, want %d", i, item.SetID, wantID)
		}
		if item.Status != StatusCompleted || item.SavedPath == "" {
			t.Errorf("items[%d] not completed with SavedPath: %+v", i, item)
		}
		wantCover := fmt.Sprintf("https://assets.ppy.sh/beatmaps/%d/covers/list.jpg", wantID)
		if item.CoverURL != wantCover {
			t.Errorf("items[%d].CoverURL = %q, want %q", i, item.CoverURL, wantCover)
		}
	}
}

func TestManagerLoadsFallbackFromTmpState(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "queue.json")
	if err := os.WriteFile(statePath, []byte("{corrupt"), 0644); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(queueState{
		Version: queueStateVersion,
		Items: []DownloadItem{{
			SetID:     77,
			Title:     "Recovered",
			Artist:    "Artist",
			Status:    StatusCompleted,
			Progress:  100,
			SavedPath: filepath.Join(dir, "77 Artist - Recovered.osz"),
			CreatedAt: 1000,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath+".tmp", data, 0644); err != nil {
		t.Fatal(err)
	}

	m := NewManagerWithStatePath(1, statePath)
	item := requireItem(t, m, 77)
	if item.Title != "Recovered" || item.Status != StatusCompleted {
		t.Fatalf("unexpected recovered item: %+v", item)
	}
}

func TestClearDownloadsFolder(t *testing.T) {
	dlDir := t.TempDir()
	statePath := filepath.Join(dlDir, "queue.json")
	completedPath := filepath.Join(dlDir, "10 Artist - Done.osz")
	orphanOsz := filepath.Join(dlDir, "999 Orphan - Map.osz")
	orphanTmp := filepath.Join(dlDir, "888 Stale - Map.tmp")
	activeTmp, _ := downloadFilePaths(dlDir, 20, "Active", "Song")

	for _, f := range []struct {
		path string
		size int
	}{
		{completedPath, 1024},
		{orphanOsz, 2048},
		{orphanTmp, 512},
		{activeTmp, 256},
	} {
		if err := os.WriteFile(f.path, bytes.Repeat([]byte("a"), f.size), 0644); err != nil {
			t.Fatal(err)
		}
	}

	initialState, err := json.Marshal(queueState{
		Version: queueStateVersion,
		Items: []DownloadItem{
			{
				SetID:     10,
				Title:     "Done",
				Artist:    "Artist",
				Status:    StatusCompleted,
				Progress:  100,
				SavedPath: completedPath,
				CreatedAt: 1,
			},
			{
				SetID:     20,
				Title:     "Song",
				Artist:    "Active",
				Status:    StatusPending,
				CreatedAt: 2,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, initialState, 0644); err != nil {
		t.Fatal(err)
	}

	m := NewManagerWithStatePath(1, statePath)
	m.downloadDir = dlDir

	res, err := m.ClearDownloadsFolder()
	if err != nil {
		t.Fatalf("ClearDownloadsFolder: %v", err)
	}
	if res.RemovedFiles != 3 || res.FreedBytes != 1024+2048+512 {
		t.Fatalf("unexpected result: %+v", res)
	}

	for _, gone := range []string{completedPath, orphanOsz, orphanTmp} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("expected %s to be deleted, err=%v", gone, err)
		}
	}
	for _, kept := range []string{statePath, activeTmp} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("expected %s to be kept, err=%v", kept, err)
		}
	}

	doneItem := requireItem(t, m, 10)
	if doneItem.SavedPath != "" {
		t.Errorf("expected SavedPath cleared on deleted completed item, got %q", doneItem.SavedPath)
	}
	persisted := readQueueState(t, statePath)
	for _, it := range persisted.Items {
		if it.SetID == 10 && it.SavedPath != "" {
			t.Errorf("expected persisted SavedPath cleared, got %q", it.SavedPath)
		}
	}
}

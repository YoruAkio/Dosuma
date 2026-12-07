package api

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"dosuma/internal/downloader"
	"dosuma/internal/fonts"
	"dosuma/internal/osu"
	"dosuma/internal/paths"
	"dosuma/internal/settings"
	"dosuma/internal/system"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

var (
	GlobalDownloadManager *downloader.Manager
	ActiveWindow          *mygo.Window
	pendingURIMu          sync.Mutex
	PendingURI            string
)

// SetPendingURI stores an initial deep link URI to be consumed once the frontend mounts.
func SetPendingURI(uri string) {
	pendingURIMu.Lock()
	PendingURI = strings.TrimSpace(uri)
	pendingURIMu.Unlock()
}

// InitServices initializes shared background managers and wires event listeners
func InitServices(win *mygo.Window) {
	ActiveWindow = win
	cfg := settings.Load()

	concurrency := int(cfg.MaxConcurrentDownloads)
	if concurrency < 1 {
		concurrency = 3
	}

	GlobalDownloadManager = downloader.NewManager(concurrency)
	GlobalDownloadManager.OnProgress = func(item downloader.DownloadItem) {
		if ActiveWindow != nil {
			_ = DownloadProgress.Emit(ActiveWindow, item)
		}
	}

	GlobalDownloadManager.OnCompleted = func(item downloader.DownloadItem) {
		if ActiveWindow != nil {
			_ = DownloadCompleted.Emit(ActiveWindow, item)
		}

		currentCfg := settings.Load()
		if currentCfg.AutoImport && item.SavedPath != "" {
			clients := osu.DetectClients()
			var targetClient osu.DetectedClient
			for _, c := range clients {
				if c.ID == currentCfg.ActiveClientId {
					targetClient = c
					break
				}
			}
			if targetClient.ID == "" && len(clients) > 0 {
				targetClient = clients[0]
			}
			_ = osu.ImportBeatmap(targetClient, item.SavedPath, currentCfg.CustomSongsPath)
		}
	}
}

// AppService provides starter template ipc methods callable from the frontend
type AppService struct{}

func (AppService) Greet(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		trimmed = "stranger"
	}
	return "Hello, " + trimmed + "! Dosuma is ready to download beatmaps."
}

func (AppService) GetDataDir() (string, error) {
	return paths.AppDataRoot()
}

// SettingsService handles persisted user preferences
type SettingsService struct{}

func (SettingsService) LoadSettings() settings.Settings {
	return settings.Load()
}

func (SettingsService) SaveSettings(cfg settings.Settings) error {
	return settings.Save(cfg)
}

// SystemService exposes host system capabilities
type SystemService struct{}

func (SystemService) GetInfo() system.Info {
	return system.GetInfo()
}

func (SystemService) ListFonts() []string {
	return fonts.Installed()
}

// OsuDetectorService discovers installed osu! game clients
type OsuDetectorService struct{}

func (OsuDetectorService) GetClients() []osu.DetectedClient {
	return osu.DetectClients()
}

func (OsuDetectorService) ScanClients() []osu.DetectedClient {
	return osu.DetectClients()
}

// BeatmapService handles search queries and official/mirror metadata
type BeatmapService struct{}

func (BeatmapService) Search(filter SearchFilter) (SearchResult, error) {
	return SearchBeatmaps(filter)
}

func (BeatmapService) GetBeatmapset(setID int) (Beatmapset, error) {
	return GetBeatmapsetByID(setID)
}

func (BeatmapService) ResolveBeatmap(beatmapID int) (int, error) {
	return ResolveBeatmapID(beatmapID)
}

func (BeatmapService) TestOsuOAuth(clientID, clientSecret string) (bool, error) {
	return VerifyOsuOAuth(clientID, clientSecret)
}

// DownloadService manages active and queued downloads
type DownloadService struct{}

func (DownloadService) StartDownload(setID int, title, artist, creator, coverURL string, noVideo bool) (downloader.DownloadItem, error) {
	if GlobalDownloadManager == nil {
		return downloader.DownloadItem{}, errors.New("download manager is not initialized")
	}

	item := downloader.DownloadItem{
		SetID:    setID,
		Title:    title,
		Artist:   artist,
		Creator:  creator,
		CoverURL: coverURL,
		NoVideo:  noVideo,
	}

	if err := GlobalDownloadManager.Enqueue(item); err != nil {
		return downloader.DownloadItem{}, err
	}

	res, _ := GlobalDownloadManager.Get(setID)
	return res, nil
}

func (DownloadService) CancelDownload(setID int) bool {
	if GlobalDownloadManager == nil {
		return false
	}
	return GlobalDownloadManager.Cancel(setID)
}

func (DownloadService) ListDownloads() []downloader.DownloadItem {
	if GlobalDownloadManager == nil {
		return nil
	}
	return GlobalDownloadManager.List()
}

func (DownloadService) ClearCompleted() bool {
	if GlobalDownloadManager == nil {
		return false
	}
	GlobalDownloadManager.ClearCompleted()
	return true
}

func (DownloadService) ImportDownloadedMap(setID int) (bool, error) {
	if GlobalDownloadManager == nil {
		return false, errors.New("download manager not initialized")
	}

	item, exists := GlobalDownloadManager.Get(setID)
	if !exists || item.SavedPath == "" {
		return false, fmt.Errorf("download for set %d not found or not completed", setID)
	}

	cfg := settings.Load()
	clients := osu.DetectClients()
	var target osu.DetectedClient
	for _, c := range clients {
		if c.ID == cfg.ActiveClientId {
			target = c
			break
		}
	}
	if target.ID == "" && len(clients) > 0 {
		target = clients[0]
	}

	if err := osu.ImportBeatmap(target, item.SavedPath, cfg.CustomSongsPath); err != nil {
		return false, err
	}
	return true, nil
}

type ParsedURI struct {
	Kind string `json:"kind"`
	ID   int    `json:"id"`
}

// ProtocolService handles osu:// URI scheme registration
type ProtocolService struct{}

func (ProtocolService) IsRegistered() bool {
	return osu.IsProtocolRegistered()
}

func (ProtocolService) IsDefaultHandler() bool {
	return osu.IsDefaultProtocolHandler()
}

func (ProtocolService) OpenDefaultApps() error {
	return osu.OpenDefaultAppsSettings()
}

func (ProtocolService) SetRegistered(register bool) error {
	if register {
		return osu.RegisterProtocol()
	}
	return osu.UnregisterProtocol()
}

func (ProtocolService) ParseURI(raw string) (ParsedURI, error) {
	kind, id, err := osu.ParseOsuURI(raw)
	if err != nil {
		return ParsedURI{}, err
	}
	return ParsedURI{Kind: kind, ID: id}, nil
}

func (ProtocolService) ConsumePendingURI() string {
	pendingURIMu.Lock()
	defer pendingURIMu.Unlock()
	uri := PendingURI
	PendingURI = ""
	return uri
}

// UpdateService exposes the MyGo updater subsystem to the frontend
type UpdateService struct{}

func (UpdateService) CheckForUpdates() {
	updater.CheckForUpdates()
}

func (UpdateService) AvailableVersion() string {
	return updater.AvailableVersion()
}

func (UpdateService) AutomaticChecks() bool {
	return updater.AutomaticChecks()
}

func (UpdateService) SetAutomaticChecks(enabled bool) {
	updater.SetAutomaticChecks(enabled)
}

package api

import (
	"dosuma/internal/downloader"
	"github.com/egoist/mygo"
)

// Tick emits an rfc3339 timestamp string from go to the frontend every second
var Tick = mygo.NewEvent[string]("tick")

// DownloadProgress emits live progress and speed metrics for an active download
var DownloadProgress = mygo.NewEvent[downloader.DownloadItem]("download_progress")

// DownloadCompleted emits when a beatmapset has finished downloading, verified, and optionally imported
var DownloadCompleted = mygo.NewEvent[downloader.DownloadItem]("download_completed")

// ProtocolTriggered emits when an osu:// deep link is intercepted by the desktop app
var ProtocolTriggered = mygo.NewEvent[string]("protocol_triggered")

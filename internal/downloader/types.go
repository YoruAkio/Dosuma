package downloader

type DownloadStatus string

const (
	StatusPending     DownloadStatus = "pending"
	StatusDownloading DownloadStatus = "downloading"
	StatusCompleted   DownloadStatus = "completed"
	StatusFailed      DownloadStatus = "failed"
	StatusCancelled   DownloadStatus = "cancelled"
)

// DownloadItem represents a queued, active, or finished beatmapset download
type DownloadItem struct {
	SetID      int            `json:"setId"`
	Title      string         `json:"title"`
	Artist     string         `json:"artist"`
	Creator    string         `json:"creator"`
	CoverURL   string         `json:"coverUrl"`
	NoVideo    bool           `json:"noVideo"`
	Status     DownloadStatus `json:"status"`
	Progress   float64        `json:"progress"` // 0.0 to 100.0
	BytesRead  int64          `json:"bytesRead"`
	TotalBytes int64          `json:"totalBytes"`
	SpeedBytes int64          `json:"speedBytes"` // Bytes per second
	SavedPath  string         `json:"savedPath,omitempty"`
	Error      string         `json:"error,omitempty"`
	CreatedAt  int64          `json:"createdAt"`
}

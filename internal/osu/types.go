package osu

type ClientType string

const (
	ClientTypeStable ClientType = "stable"
	ClientTypeLazer  ClientType = "lazer"
)

// DetectedClient represents an installed or configured osu! game client
type DetectedClient struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Type       ClientType `json:"type"`
	OS         string     `json:"os"`
	Executable string     `json:"executable"`
	SongsPath  string     `json:"songsPath"`
	DataPath   string     `json:"dataPath"`
	IsRunning  bool       `json:"isRunning"`
}

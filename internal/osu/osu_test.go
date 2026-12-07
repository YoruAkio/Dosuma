package osu

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsOsuURI(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"osu://b/1988753", true},
		{"OSU://b/1988753", true},
		{"  osu://s/12345  ", true},
		{"https://osu.ppy.sh/b/1988753", false},
		{"", false},
	}

	for _, tt := range tests {
		if got := IsOsuURI(tt.input); got != tt.want {
			t.Errorf("IsOsuURI(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseOsuURI(t *testing.T) {
	tests := []struct {
		input    string
		wantKind string
		wantID   int
		wantErr  bool
	}{
		{"osu://s/12345", "s", 12345, false},
		{"osu://dl/67890", "s", 67890, false},
		{"osu://b/112233", "b", 112233, false},
		{"osu://b/1988753", "b", 1988753, false},
		{"OSU://B/1988753/", "b", 1988753, false},
		{"https://osu.ppy.sh/beatmapsets/998877", "s", 998877, false},
		{"https://osu.ppy.sh/b/445566", "b", 445566, false},
		{"9999", "s", 9999, false},
		{"invalid", "", 0, true},
		{"", "", 0, true},
	}

	for _, tt := range tests {
		kind, id, err := ParseOsuURI(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseOsuURI(%q) expected error, got nil", tt.input)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseOsuURI(%q) unexpected error: %v", tt.input, err)
		}
		if kind != tt.wantKind || id != tt.wantID {
			t.Errorf("ParseOsuURI(%q) = (%q, %d), want (%q, %d)", tt.input, kind, id, tt.wantKind, tt.wantID)
		}
	}
}

func TestParseBeatmapDirFromConfig(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "dosuma-osu-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	cfgPath := filepath.Join(tmpDir, "osu!.testuser.cfg")
	content := `
Skin = Default
BeatmapDirectory = D:\MyCustomSongs
VolumeUniversal = 100
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	dir := ParseBeatmapDirFromConfig(cfgPath)
	if dir != `D:\MyCustomSongs` {
		t.Errorf("expected D:\\MyCustomSongs, got %s", dir)
	}
}

func TestCopyFile(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "dosuma-copy-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	src := filepath.Join(tmpDir, "src.txt")
	dst := filepath.Join(tmpDir, "sub", "dst.txt")

	if err := os.WriteFile(src, []byte("hello osu!"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := CopyFile(src, dst); err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}

	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("ReadFile dst failed: %v", err)
	}
	if string(data) != "hello osu!" {
		t.Errorf("unexpected content: %s", string(data))
	}
}

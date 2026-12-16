package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/egoist/mygo/audio"
)

func TestPreviewFileOpensOggVorbis(t *testing.T) {
	data, err := os.ReadFile("testdata/preview.ogg")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/ogg")
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)

	path, err := downloadPreviewFile(srv.URL + "/preview/1.mp3")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(path) })

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	player, err := audio.OpenStream(file)
	if err != nil {
		_ = file.Close()
		t.Fatalf("OpenStream: %v", err)
	}
	player.Close()
}

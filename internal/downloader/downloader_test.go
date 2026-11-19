package downloader

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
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

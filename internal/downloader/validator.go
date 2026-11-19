package downloader

import (
	"archive/zip"
	"errors"
	"fmt"
	"os"
	"strings"
)

// ValidateOszArchive verifies that a downloaded .osz is a valid zip archive containing .osu beatmap files
func ValidateOszArchive(filePath string) error {
	fi, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("file not found: %w", err)
	}

	if fi.Size() < 100 {
		return errors.New("file is too small to be a valid beatmap package")
	}

	reader, err := zip.OpenReader(filePath)
	if err != nil {
		return fmt.Errorf("archive is corrupted or invalid zip: %w", err)
	}
	defer reader.Close()

	hasOsuFile := false
	for _, file := range reader.File {
		if strings.HasSuffix(strings.ToLower(file.Name), ".osu") {
			hasOsuFile = true
			break
		}
	}

	if !hasOsuFile {
		return errors.New("archive contains no valid .osu difficulty files")
	}

	return nil
}

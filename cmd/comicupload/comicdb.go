package main

import (
	"path/filepath"
	"strings"
	"time"
)

func assetFile(root, image string) string {
	image, _, _ = strings.Cut(image, "?")
	return filepath.Join(root, filepath.FromSlash(image))
}

func uploadedLabel(date time.Time) string {
	if date.Year() == 2022 {
		return "<2023"
	}
	return date.Format("2006-01-02")
}

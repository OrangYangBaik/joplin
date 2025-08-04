package utils

import (
	"fmt"
	"joplin-backend/models"
	"path/filepath"
	"regexp"
	"strings"
)

var resourcePatterns = []*regexp.Regexp{
	regexp.MustCompile(`!\[.*?\]\(:\/([a-f0-9]{32})\)`),
	regexp.MustCompile(`:\/([a-f0-9]{32})`),
	regexp.MustCompile(`\[.*?\]\(:\/([a-f0-9]{32})\)`),
}

func BuildURL(path, baseUrl, token string) string {
	return fmt.Sprintf("%s%s?token=%s", baseUrl, path, token)
}

func JoinLines(lines []string) string {
	result := ""
	for _, l := range lines {
		result += l + "\n"
	}
	return result
}

func IsImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	imageExtensions := []string{".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp", ".svg", ".tiff", ".tif"}

	for _, imgExt := range imageExtensions {
		if ext == imgExt {
			return true
		}
	}
	return false
}

func ExtractResourceIDsFromNotes(notes []models.Note) map[string]struct{} {
	ids := make(map[string]struct{})
	for _, note := range notes {
		for _, pattern := range resourcePatterns {
			matches := pattern.FindAllStringSubmatch(note.Body, -1)
			for _, match := range matches {
				if len(match) > 1 {
					ids[match[1]] = struct{}{}
				}
			}
		}
	}
	return ids
}

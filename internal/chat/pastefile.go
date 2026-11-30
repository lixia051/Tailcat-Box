package chat

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// WritePasteFile stores a clipboard file under a scratch directory.
// The base name keeps a useful extension so the chat message is not "clipboard.bin".
func WritePasteFile(name, mime string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("empty file")
	}
	dir, err := os.MkdirTemp("", "tailcat-paste-")
	if err != nil {
		return "", err
	}
	dest := filepath.Join(dir, pasteName(name, mime))
	if err := os.WriteFile(dest, data, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return dest, nil
}

// RemovePasteFile deletes a scratch directory created by WritePasteFile.
// Paths outside that scratch are left alone.
func RemovePasteFile(filePath string) {
	if filePath == "" {
		return
	}
	dir := filepath.Dir(filePath)
	if !strings.HasPrefix(filepath.Base(dir), "tailcat-paste-") {
		return
	}
	_ = os.RemoveAll(dir)
}

func pasteName(name, mime string) string {
	name = strings.TrimSpace(strings.ReplaceAll(name, "\\", "/"))
	name = path.Base(name)
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	if name == "" || name == "." || name == ".." {
		name = "clipboard"
	}
	if filepath.Ext(name) == "" {
		name += extForMIME(mime)
	}
	ext := filepath.Ext(name)
	if len(name) > 80 {
		keep := 80 - len(ext)
		if keep < 1 {
			keep = 1
		}
		name = name[:keep] + ext
	}
	return name
}

func extForMIME(mime string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mime, ";")[0])) {
	case "image/png":
		return ".png"
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/bmp":
		return ".bmp"
	case "text/plain":
		return ".txt"
	default:
		return ".bin"
	}
}

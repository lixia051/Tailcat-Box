package chat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWritePasteFileUsesImageName(t *testing.T) {
	path, err := WritePasteFile("shot.png", "image/png", []byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer RemovePasteFile(path)
	if filepath.Base(path) != "shot.png" {
		t.Fatalf("name = %s", filepath.Base(path))
	}
	if !strings.HasPrefix(filepath.Base(filepath.Dir(path)), "tailcat-paste-") {
		t.Fatalf("dir = %s", filepath.Dir(path))
	}
	body, err := os.ReadFile(path)
	if err != nil || string(body) != "\x01\x02\x03" {
		t.Fatalf("body err=%v %q", err, body)
	}
	RemovePasteFile(path)
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatalf("scratch dir still there: %v", err)
	}
}

func TestWritePasteFileAddsExtension(t *testing.T) {
	path, err := WritePasteFile("clipboard", "image/jpeg", []byte{9})
	if err != nil {
		t.Fatal(err)
	}
	defer RemovePasteFile(path)
	if filepath.Ext(path) != ".jpg" {
		t.Fatalf("ext = %s", filepath.Ext(path))
	}
}

func TestRemovePasteFileLeavesOtherPaths(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	RemovePasteFile(path)
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

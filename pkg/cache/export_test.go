package cache

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// The session cache holds the session info the client uses to authenticate commands to the
// vehicle, so it belongs to the user who created it and nobody else on the machine.
func TestExportToFileIsNotReadableByOtherUsers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	if err := New(0).ExportToFile(path); err != nil {
		t.Fatalf("ExportToFile: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		t.Fatalf("cache file mode is %v; other users on the machine can read the session keys", perm)
	}
}

// Exporting a smaller cache over a larger file must not leave the old bytes behind.
func TestExportToFileReplacesTheWholeFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")

	large := New(0)
	for i := 0; i < 50; i++ {
		if err := large.Update(fmt.Sprintf("VIN%04d", i), nil); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	if err := large.ExportToFile(path); err != nil {
		t.Fatalf("ExportToFile: %v", err)
	}
	if err := New(0).ExportToFile(path); err != nil {
		t.Fatalf("ExportToFile: %v", err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	var value interface{}
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if err := decoder.Decode(&value); err != io.EOF {
		t.Fatalf("file still holds data after the exported cache: %v", err)
	}
}

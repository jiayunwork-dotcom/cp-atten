package runbook

import (
	"os"
	"path/filepath"
	"testing"

	"cp-atten/internal/io"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "book.json")
	b := NewBook(12)
	if err := b.Add(Entry{
		ID: "a",
		Doc: io.Document{
			Resistance: 5e-4, Conductance: 2e-3, Current: 1, Length: 5000,
			Boundary: "insulated",
		},
		Alpha: 0.001, ProtectLength: 1200,
	}); err != nil {
		t.Fatal(err)
	}
	if err := b.SaveFile(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Len() != 1 || loaded.NextSeq() != 1 {
		t.Fatalf("loaded len=%d seq=%d", loaded.Len(), loaded.NextSeq())
	}
	got, ok := loaded.Get("a")
	if !ok || got.ProtectLength != 1200 {
		t.Fatalf("loaded mismatch: %+v", got)
	}
}

func TestLoadRejectsCorruptSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte(`{"version":8,"max":4,"seq":1,"entries":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err == nil {
		t.Fatal("bad version should fail")
	}
}

func TestImportRebuildsBook(t *testing.T) {
	b := NewBook(10)
	if err := b.Add(Entry{
		ID: "x",
		Doc: io.Document{
			Resistance: 1e-3, Conductance: 1e-3, Current: 1, Length: 2000,
			Boundary: "infinite",
		},
		Alpha: 0.001, ProtectLength: 800,
	}); err != nil {
		t.Fatal(err)
	}
	other := NewBook(3)
	if err := other.Import(b.Export()); err != nil {
		t.Fatal(err)
	}
	if other.Len() != 1 {
		t.Fatalf("import len=%d", other.Len())
	}
}

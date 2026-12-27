package state

import (
	"path/filepath"
	"testing"
	"time"
)

func TestOpenMissingFileIsEmpty(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := store.Get("2026-12-31"); got != (Entry{}) {
		t.Errorf("Get on empty store = %+v", got)
	}
}

func TestPutAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "state.json")
	store, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	when := time.Date(2026, 12, 26, 18, 4, 5, 0, time.UTC)
	entry := Entry{OnSale: true, Count: 7, NotifiedAt: when}
	if err := store.Put("2026-12-31", entry); err != nil {
		t.Fatalf("Put: %v", err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	got := reopened.Get("2026-12-31")
	if !got.OnSale || got.Count != 7 || !got.NotifiedAt.Equal(when) {
		t.Errorf("Get = %+v", got)
	}
}

func TestOpenRejectsCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := writeFile(path, "{not json"); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("expected an error")
	}
}

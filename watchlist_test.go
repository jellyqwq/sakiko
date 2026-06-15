package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestWatchlistSaveLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "watchlist.json")
	now := time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC)

	var list Watchlist
	added := list.Upsert(WatchItemChange{
		Symbol:   "sh600519",
		Name:     "Moutai",
		NameSet:  true,
		Below:    1300,
		BelowSet: true,
	}, now)
	if !added {
		t.Fatal("expected add")
	}

	if err := SaveWatchlist(path, &list); err != nil {
		t.Fatalf("SaveWatchlist: %v", err)
	}

	loaded, err := LoadWatchlist(path)
	if err != nil {
		t.Fatalf("LoadWatchlist: %v", err)
	}
	if len(loaded.Items) != 1 {
		t.Fatalf("loaded %d items, want 1", len(loaded.Items))
	}
	if loaded.Items[0].Symbol != "sh600519" {
		t.Fatalf("symbol = %q", loaded.Items[0].Symbol)
	}
	if loaded.Items[0].Below == nil || *loaded.Items[0].Below != 1300 {
		t.Fatalf("below = %#v", loaded.Items[0].Below)
	}
}

func TestWatchlistUpsertUpdates(t *testing.T) {
	now := time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC)
	var list Watchlist
	list.Upsert(WatchItemChange{Symbol: "usAAPL", Above: 300, AboveSet: true}, now)

	added := list.Upsert(WatchItemChange{
		Symbol:      "usAAPL",
		Below:       250,
		BelowSet:    true,
		ClearAlerts: true,
	}, now.Add(time.Minute))
	if added {
		t.Fatal("expected update")
	}
	if len(list.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(list.Items))
	}
	if list.Items[0].Above != nil {
		t.Fatal("above should be cleared")
	}
	if list.Items[0].Below == nil || *list.Items[0].Below != 250 {
		t.Fatalf("below = %#v", list.Items[0].Below)
	}
}

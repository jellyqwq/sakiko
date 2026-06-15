package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const configEnv = "SAKIKO_CONFIG"

type Watchlist struct {
	Items []WatchItem `json:"items"`
}

type WatchItem struct {
	Symbol  string     `json:"symbol"`
	Name    string     `json:"name,omitempty"`
	Above   *float64   `json:"above,omitempty"`
	Below   *float64   `json:"below,omitempty"`
	Note    string     `json:"note,omitempty"`
	AddedAt time.Time  `json:"added_at"`
	Updated *time.Time `json:"updated_at,omitempty"`
}

type WatchItemChange struct {
	Symbol      string
	Name        string
	NameSet     bool
	Above       float64
	AboveSet    bool
	Below       float64
	BelowSet    bool
	Note        string
	NoteSet     bool
	ClearAlerts bool
}

func resolveConfigPath(flagValue string) (string, error) {
	if flagValue != "" {
		return expandHome(flagValue)
	}
	if env := os.Getenv(configEnv); env != "" {
		return expandHome(env)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".sakiko", "watchlist.json"), nil
}

func expandHome(path string) (string, error) {
	if path == "~" {
		return os.UserHomeDir()
	}
	if len(path) > 2 && path[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

func LoadWatchlist(path string) (*Watchlist, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Watchlist{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return &Watchlist{}, nil
	}

	var list Watchlist
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}

	for i := range list.Items {
		normalized, err := NormalizeSymbol(list.Items[i].Symbol)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
		list.Items[i].Symbol = normalized
	}

	return &list, nil
}

func SaveWatchlist(path string, list *Watchlist) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (w *Watchlist) Symbols() []string {
	symbols := make([]string, 0, len(w.Items))
	for _, item := range w.Items {
		symbols = append(symbols, item.Symbol)
	}
	return symbols
}

func (w *Watchlist) Upsert(change WatchItemChange, now time.Time) bool {
	for i := range w.Items {
		if w.Items[i].Symbol == change.Symbol {
			applyChange(&w.Items[i], change, now)
			return false
		}
	}

	item := WatchItem{
		Symbol:  change.Symbol,
		AddedAt: now,
	}
	applyChange(&item, change, now)
	item.Updated = nil
	w.Items = append(w.Items, item)
	return true
}

func applyChange(item *WatchItem, change WatchItemChange, now time.Time) {
	if change.NameSet {
		item.Name = change.Name
	}
	if change.ClearAlerts {
		item.Above = nil
		item.Below = nil
	}
	if change.AboveSet {
		value := change.Above
		item.Above = &value
	}
	if change.BelowSet {
		value := change.Below
		item.Below = &value
	}
	if change.NoteSet {
		item.Note = change.Note
	}
	updated := now
	item.Updated = &updated
}

func (w *Watchlist) Remove(symbol string) bool {
	for i := range w.Items {
		if w.Items[i].Symbol == symbol {
			w.Items = append(w.Items[:i], w.Items[i+1:]...)
			return true
		}
	}
	return false
}

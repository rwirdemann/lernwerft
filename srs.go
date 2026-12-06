package main

// Spaced repetition: every topic directory keeps the learning state of its
// cards in <dir>/<dirname>.json, keyed by card file name.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"
)

// intervals are the repetition intervals selectable with keys 1–4.
var intervals = []struct {
	label string
	d     time.Duration
}{
	{"10m", 10 * time.Minute},
	{"1d", 24 * time.Hour},
	{"4d", 4 * 24 * time.Hour},
	{"8d", 8 * 24 * time.Hour},
}

func intervalDuration(label string) (time.Duration, bool) {
	for _, iv := range intervals {
		if iv.label == label {
			return iv.d, true
		}
	}
	return 0, false
}

type cardState struct {
	Interval string    `json:"interval"` // one of intervals' labels; "" = new
	Last     time.Time `json:"last"`     // time of the last review
}

// dueAt returns when the card is due again. New cards are due immediately.
func (s cardState) dueAt() time.Time {
	d, ok := intervalDuration(s.Interval)
	if !ok {
		return time.Time{}
	}
	return s.Last.Add(d)
}

type deck struct {
	path   string
	States map[string]cardState
}

// deckPath returns the JSON file for a directory: <dir>/<basename of dir>.json.
func deckPath(dir string) string {
	name := filepath.Base(dir)
	if abs, err := filepath.Abs(dir); err == nil {
		name = filepath.Base(abs)
	}
	return filepath.Join(dir, name+".json")
}

func loadDeck(dir string) (*deck, error) {
	d := &deck{path: deckPath(dir), States: map[string]cardState{}}
	data, err := os.ReadFile(d.path)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &d.States); err != nil {
		return nil, err
	}
	if d.States == nil {
		d.States = map[string]cardState{}
	}
	return d, nil
}

// save writes the deck, dropping entries for cards that no longer exist.
func (d *deck) save(existing []string) error {
	keep := map[string]bool{}
	for _, n := range existing {
		keep[n] = true
	}
	for n := range d.States {
		if !keep[n] {
			delete(d.States, n)
		}
	}
	data, err := json.MarshalIndent(d.States, "", "  ")
	if err != nil {
		return err
	}
	tmp := d.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, d.path)
}

// dueCards returns the names that are due at now.
func (d *deck) dueCards(names []string, now time.Time) []string {
	var due []string
	for _, n := range names {
		if !d.States[n].dueAt().After(now) {
			due = append(due, n)
		}
	}
	return due
}

// pickDue returns a random due card, or "" if none is due.
func (d *deck) pickDue(names []string, now time.Time) string {
	due := d.dueCards(names, now)
	if len(due) == 0 {
		return ""
	}
	return due[rand.IntN(len(due))]
}

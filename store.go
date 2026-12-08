package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/sreenivas-sadhu-prabhakara/notarial-register-ph-2004-rules/internal/register"
)

// Store keeps the notarial register in memory and on disk in one plain JSON
// file.
//
// There is no database and no server beyond this one. The file sits wherever
// the notary points -data at, so it can live in a folder that is already being
// backed up, or on an encrypted volume, or on a drive that goes into the safe
// at night. Rule VI, Section 1(a) of the 2004 Rules on Notarial Practice makes
// the notary responsible for keeping, maintaining and PROTECTING the register,
// and Section 5(a) treats its loss or destruction as a reportable event — so
// where that file lives, and how it is backed up, is a decision the notary has
// to make deliberately. The tool prints the path every time it starts.
//
// Writes go to a temporary file in the same directory and are then renamed
// over the old one, so a crash, a full disk or a closed laptop leaves the
// previous good file intact rather than half of a new one.
type Store struct {
	mu       sync.RWMutex
	path     string
	register *register.Register
	// backups is how many numbered copies of the previous file are kept
	// beside it. A register is a statutory record; a tool that silently
	// overwrote the only copy of one would be the wrong tool.
	backups int
}

// OpenStore loads the data file, or starts an empty register if there is not
// one yet. It does not create the file until something is saved, so running
// the tool to look at it leaves nothing behind.
func OpenStore(path string, backups int) (*Store, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("data file %s: %w", path, err)
	}
	if backups < 0 {
		backups = 0
	}
	s := &Store{path: absolute, register: register.New(), backups: backups}

	raw, err := os.ReadFile(absolute)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("could not read the data file %s: %w", absolute, err)
	}
	if len(raw) == 0 {
		return s, nil
	}
	loaded := register.New()
	if err := json.Unmarshal(raw, loaded); err != nil {
		return nil, fmt.Errorf("the data file %s is not valid JSON, and the tool will not start on a register it cannot read: %w", absolute, err)
	}
	loaded.Normalise()
	s.register = loaded
	return s, nil
}

// Path is where the data file lives, printed at startup and shown in the
// interface so the notary always knows which file they are writing into.
func (s *Store) Path() string { return s.path }

// Read runs fn against the register under a read lock. fn must not keep the
// pointer or change anything behind it.
func (s *Store) Read(fn func(r *register.Register)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(s.register)
}

// Write runs fn against the register under a write lock and saves the file if
// fn succeeds. Nothing is saved if fn fails, and the domain validates every
// entry before it is appended, so a rejected entry leaves memory untouched
// too.
func (s *Store) Write(fn func(r *register.Register) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(s.register); err != nil {
		return err
	}
	return s.save()
}

// save writes the data file atomically: a temporary file in the same
// directory, flushed to disk, then renamed over the target. The file it
// replaces is kept as a numbered backup beside it first.
func (s *Store) save() error {
	raw, err := json.MarshalIndent(s.register, "", "  ")
	if err != nil {
		return fmt.Errorf("could not encode the register: %w", err)
	}
	raw = append(raw, '\n')

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("could not create %s: %w", dir, err)
	}
	if err := s.rotate(); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, filepath.Base(s.path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("could not write beside %s: %w", s.path, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // harmless once the rename has happened

	// The register holds the names, addresses and identity documents of
	// people who appeared before a notary. It is readable by its owner and
	// nobody else.
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("could not set permissions on %s: %w", tmpName, err)
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return fmt.Errorf("could not write %s: %w", tmpName, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("could not flush %s: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("could not close %s: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("could not replace %s: %w", s.path, err)
	}
	return nil
}

// rotate shifts the numbered backups along and copies the current file into
// slot 1, so the last few states of the register survive a mistake made
// inside the tool as well as one made outside it.
func (s *Store) rotate() error {
	if s.backups == 0 {
		return nil
	}
	current, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // nothing written yet
	}
	if err != nil {
		return fmt.Errorf("could not read %s before replacing it: %w", s.path, err)
	}

	name := func(n int) string { return fmt.Sprintf("%s.%d.bak", s.path, n) }
	_ = os.Remove(name(s.backups))
	for n := s.backups - 1; n >= 1; n-- {
		if err := os.Rename(name(n), name(n+1)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("could not rotate %s: %w", name(n), err)
		}
	}
	if err := os.WriteFile(name(1), current, 0o600); err != nil {
		return fmt.Errorf("could not keep a backup at %s: %w", name(1), err)
	}
	return nil
}

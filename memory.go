package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type MemoryStore struct {
	root string
	file string
}

type MemoryEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Kind      string    `json:"kind"`
	Text      string    `json:"text"`
	Tags      []string  `json:"tags,omitempty"`
}

func NewMemoryStore(root string) (*MemoryStore, error) {
	if strings.TrimSpace(root) == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		root = filepath.Join(home, ".ironclaw")
	}

	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}

	return &MemoryStore{
		root: root,
		file: filepath.Join(root, "memory.jsonl"),
	}, nil
}

func (m *MemoryStore) Root() string {
	return m.root
}

func (m *MemoryStore) Append(entry MemoryEntry) error {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}

	f, err := os.OpenFile(m.file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	encoded, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	_, err = f.Write(append(encoded, '\n'))
	return err
}

func (m *MemoryStore) Context(limit int) string {
	f, err := os.Open(m.file)
	if err != nil {
		return ""
	}
	defer f.Close()

	var entries []MemoryEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var entry MemoryEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err == nil && strings.TrimSpace(entry.Text) != "" {
			entries = append(entries, entry)
		}
	}

	if limit <= 0 || limit > len(entries) {
		limit = len(entries)
	}

	start := len(entries) - limit
	if start < 0 {
		start = 0
	}

	var b strings.Builder
	for _, entry := range entries[start:] {
		b.WriteString("- ")
		b.WriteString(entry.Text)
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String())
}

package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Serializer handles session serialization to JSON.
type Serializer struct {
	sessionDir string
}

// NewSerializer creates a new session serializer.
func NewSerializer(sessionDir string) *Serializer {
	if sessionDir == "" {
		sessionDir = defaultSessionDir()
	}
	return &Serializer{sessionDir: sessionDir}
}

// Save serializes a session to a JSON file.
func (s *Serializer) Save(session *Session) error {
	if err := os.MkdirAll(s.sessionDir, 0755); err != nil {
		return fmt.Errorf("failed to create session directory: %w", err)
	}

	path := s.sessionPath(session.Name)
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	return nil
}

// Load deserializes a session from a JSON file.
func (s *Serializer) Load(name string) (*Session, error) {
	path := s.sessionPath(name)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("session not found: %s", name)
		}
		return nil, fmt.Errorf("failed to read session file: %w", err)
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return &session, nil
}

// Delete removes a session file.
func (s *Serializer) Delete(name string) error {
	path := s.sessionPath(name)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

// Exists checks if a session file exists.
func (s *Serializer) Exists(name string) bool {
	path := s.sessionPath(name)
	_, err := os.Stat(path)
	return err == nil
}

// List returns all saved session names.
func (s *Serializer) List() ([]string, error) {
	entries, err := os.ReadDir(s.sessionDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			name := entry.Name()
			name = name[:len(name)-5] // Remove .json extension
			names = append(names, name)
		}
	}

	return names, nil
}

// sessionPath returns the file path for a session.
func (s *Serializer) sessionPath(name string) string {
	return filepath.Join(s.sessionDir, name+".json")
}

// defaultSessionDir returns the default session directory.
func defaultSessionDir() string {
	if xdgData := os.Getenv("XDG_DATA_HOME"); xdgData != "" {
		return filepath.Join(xdgData, "glide", "sessions")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".glide", "sessions")
	}

	return filepath.Join(home, ".local", "share", "glide", "sessions")
}

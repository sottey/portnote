package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type noteEntry struct {
	Port int    `json:"port"`
	Note string `json:"note"`
}

func parsePort(value string) (int, error) {
	port, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q", value)
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port must be between 1 and 65535")
	}
	return port, nil
}

func defaultDataFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to resolve home directory: %w", err)
	}
	return filepath.Join(home, ".portnotes.json"), nil
}

func dataFilePath() string {
	return dataFile
}

func loadEntries() ([]noteEntry, error) {
	path := dataFilePath()

	bytes, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []noteEntry{}, nil
		}
		return nil, fmt.Errorf("failed to read data file: %w", err)
	}

	if len(bytes) == 0 {
		return []noteEntry{}, nil
	}

	var entries []noteEntry
	if err := json.Unmarshal(bytes, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse data file: %w", err)
	}

	return entries, nil
}

func saveEntries(entries []noteEntry) error {
	path := dataFilePath()

	bytes, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode data: %w", err)
	}

	if err := os.WriteFile(path, bytes, 0o600); err != nil {
		return fmt.Errorf("failed to write data file: %w", err)
	}

	return nil
}

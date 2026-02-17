package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newAddCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "add <port> <note>",
		Short: "Add a note for a port",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			port, err := parsePort(args[0])
			if err != nil {
				return err
			}

			note := strings.TrimSpace(strings.Join(args[1:], " "))
			if note == "" {
				return errors.New("note cannot be empty")
			}

			entries, err := loadEntries()
			if err != nil {
				return err
			}

			for _, entry := range entries {
				if entry.Port == port {
					return fmt.Errorf("port %d already exists", port)
				}
			}

			entries = append(entries, noteEntry{Port: port, Note: note})
			if err := saveEntries(entries); err != nil {
				return err
			}

			fmt.Printf("added %d %s\n", port, note)
			return nil
		},
	}
}

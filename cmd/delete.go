package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <port>",
		Short: "Delete an entry by port",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			port, err := parsePort(args[0])
			if err != nil {
				return err
			}

			entries, err := loadEntries()
			if err != nil {
				return err
			}

			result := make([]noteEntry, 0, len(entries))
			deleted := false
			for _, entry := range entries {
				if entry.Port == port {
					deleted = true
					continue
				}
				result = append(result, entry)
			}

			if !deleted {
				return fmt.Errorf("port %d not found", port)
			}

			if err := saveEntries(result); err != nil {
				return err
			}

			fmt.Printf("deleted %d\n", port)
			return nil
		},
	}
}

package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

func newListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all saved ports and notes",
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := loadEntries()
			if err != nil {
				return err
			}

			if len(entries) == 0 {
				fmt.Println("no entries")
				return nil
			}

			sort.Slice(entries, func(i, j int) bool {
				return entries[i].Port < entries[j].Port
			})

			for _, entry := range entries {
				fmt.Printf("%d %s\n", entry.Port, entry.Note)
			}

			return nil
		},
	}
}

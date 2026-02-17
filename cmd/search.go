package cmd

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func newSearchCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search by port or note text",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.TrimSpace(args[0])
			if query == "" {
				return errors.New("query cannot be empty")
			}

			entries, err := loadEntries()
			if err != nil {
				return err
			}

			queryLower := strings.ToLower(query)
			matches := make([]noteEntry, 0)
			for _, entry := range entries {
				portText := strconv.Itoa(entry.Port)
				noteLower := strings.ToLower(entry.Note)
				if strings.Contains(portText, query) || strings.Contains(noteLower, queryLower) {
					matches = append(matches, entry)
				}
			}

			if len(matches) == 0 {
				fmt.Println("no matches")
				return nil
			}

			sort.Slice(matches, func(i, j int) bool {
				return matches[i].Port < matches[j].Port
			})

			for _, entry := range matches {
				fmt.Printf("%d %s\n", entry.Port, entry.Note)
			}

			return nil
		},
	}
}

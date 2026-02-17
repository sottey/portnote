package cmd

import (
	"github.com/spf13/cobra"
)

var dataFile string

func NewRootCmd() (*cobra.Command, error) {
	rootCmd := &cobra.Command{
		Use:   "portnote",
		Short: "Store notes by port",
	}

	defaultPath, err := defaultDataFilePath()
	if err != nil {
		return nil, err
	}

	rootCmd.PersistentFlags().StringVarP(&dataFile, "file", "f", defaultPath, "path to data file")
	rootCmd.AddCommand(newAddCommand())
	rootCmd.AddCommand(newListCommand())
	rootCmd.AddCommand(newSearchCommand())
	rootCmd.AddCommand(newDeleteCommand())

	return rootCmd, nil
}

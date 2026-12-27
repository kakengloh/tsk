package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/driver"
)

func NewCleanCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "clean",
		Short: "Clear all data",
		RunE: func(cmd *cobra.Command, args []string) error {
			var input string

			cmd.Println("Are you sure you want to clear all data? This action cannot be undone (y/n)")
			cmd.Print(">> ")
			if _, err := fmt.Fscan(cmd.InOrStdin(), &input); err != nil {
				return fmt.Errorf("read confirmation: %w", err)
			}

			if strings.ToLower(input) != "y" {
				return nil
			}

			err := driver.RemoveBolt()
			if err == nil {
				fmt.Println("Data cleared successfully ✅")
			}
			return err
		},
	}
}

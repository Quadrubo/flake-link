package main

import (
	"fmt"
	"log"
	"os"

	"flake-link/internal/config"
	"flake-link/internal/linker"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "flake-link",
		Short: "Manage project flake symlinks",
		Long:  "flake-link links, unlinks, and checks the status of flake files for multiple projects using a configuration file.",
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("main: failed to load config: %v", err)
	}

	linkCmd := &cobra.Command{
		Use:   "link",
		Short: "Link projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Linking projects...")
			for _, project := range cfg.Projects {
				if err := linker.Link(cfg, project.Name); err != nil {
					return fmt.Errorf("failed to link project %s: %w", project.Name, err)
				}
			}
			return nil
		},
	}

	// Unlink command
	unlinkCmd := &cobra.Command{
		Use:   "unlink",
		Short: "Unlink projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Unlinking projects...")
			for _, project := range cfg.Projects {
				if err := linker.Unlink(cfg, project.Name); err != nil {
					return fmt.Errorf("failed to unlink project %s: %w", project.Name, err)
				}
			}
			return nil
		},
	}

	// Status command
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Check status of projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Checking status of projects...")
			if err := linker.Status(cfg); err != nil {
				return fmt.Errorf("failed to check status: %w", err)
			}
			return nil
		},
	}

	// Add subcommands to root
	rootCmd.AddCommand(linkCmd, unlinkCmd, statusCmd)

	// Enable shell completion if requested
	rootCmd.CompletionOptions.DisableDefaultCmd = false

	// Execute the CLI
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

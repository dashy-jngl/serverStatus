package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "serverstatus",
	Short: "A CLI tool to check server status",
	Long:  `ServerStatus is a command-line application that allows you to check the status of your servers.`,
}

var statusCmd = &cobra.Command{
	Use:  "status",
	Short: "Check the status of a server",
	Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Checking server status...")
			cfg, err := LoadConfig()
			if err != nil {
				fmt.Printf("Error loading config: %v\n", err)
				return
			}
			fmt.Printf("Loaded config: %+v\n", cfg)
			for _, s := range cfg.Servers {
				fmt.Printf("Server: %s (%s) - %d checks\n", s.Name, s.Host, len(s.Checks))
			}
	},
}

func main() {
	rootCmd.AddCommand(statusCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

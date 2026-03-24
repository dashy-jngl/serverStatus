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
			// TODO load server configuration and check status
	},
}

func main() {
	rootCmd.AddCommand(statusCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

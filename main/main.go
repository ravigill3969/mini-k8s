package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{Use: "mini-k8s"}
	var runCmd = &cobra.Command{
		Use:   "run [image]",
		Short: "Start a new containerized service",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("used run")
		},
	}
	runCmd.Flags().IntP("port", "p", 3000, "Host port to map")

	var scaleCmd = &cobra.Command{
		Use:   "scale [count]",
		Short: "Scale the number of instances",
		Run: func(cmd *cobra.Command, args []string) {
			// Update your Manager's DesiredState here
			fmt.Println("used scale")

		},
	}

	rootCmd.AddCommand(runCmd, scaleCmd)
	rootCmd.Execute()
}

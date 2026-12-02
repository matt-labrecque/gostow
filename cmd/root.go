/*
Copyright © 2026 Matt Labrecque <ml@mlabrecque.dev>

*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)



// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gostow",
	Short: "Advanced dotfile management utility",
	Long: `Write longer name implementation`,
	//Run: func(cmd *cobra.Command, args []string) { 
	
	//},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().String("config", "", "Config file (default $XDG_CONFIG_HOME/gostow/config.yaml)")
	rootCmd.PersistentFlags().String("location", "", "Override the dotfile repository location")
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}



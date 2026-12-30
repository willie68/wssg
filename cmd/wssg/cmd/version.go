/*
Copyright © 2023 Wilfried Klaas <w.klaas@gmx.de>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/willie68/wssg/internal/config"
)

var (
	// CmdVersion holding all version information
	CmdVersion config.Version

	// versionCmd represents the version command
	versionCmd = &cobra.Command{
		Use:   "version",
		Short: "the wssg version",
		Long:  `the wssg version`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("wssg: %s \r\n", os.Args[0])
			fmt.Printf("Version: %s, %s, builded %s \r\n", CmdVersion.Version(), CmdVersion.Commit(), CmdVersion.Date())
			fmt.Println("Willie's Static Site Generator")
			fmt.Println("https://github.com/willie68/wssg")
			fmt.Println("License: MIT (see LICENSE)")
		},
	}
)

func init() {
	rootCmd.AddCommand(versionCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// serveCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// serveCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

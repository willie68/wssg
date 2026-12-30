/*
Copyright © 2023 Wilfried Klaas <w.klaas@gmx.de>
*/
package cmd

import (
	"github.com/spf13/cobra"
	"github.com/willie68/wssg/internal/generator"
)

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "generate the web site",
	Long:  `generate the web site`,
	RunE: func(cmd *cobra.Command, args []string) error {
		force, _ := cmd.Flags().GetBool("force")
		clear, _ := cmd.Flags().GetBool("clear")
		return Generate(rootFolder, force, clear)
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)

	generateCmd.Flags().BoolP("force", "f", false, "force build. Unchanged page content will be overwritten.")
	generateCmd.Flags().BoolP("clear", "c", false, "clear output folder. Tha output folder will be delete before.")
}

// Generate creates a new generator and generate the whole site
func Generate(rootFolder string, force, clear bool) error {
	gen := generator.New(rootFolder, force)
	if clear {
		gen.ClearOutput()
	}
	return gen.Execute()
}

/*
Copyright © 2023 Wilfried Klaas <w.klaas@gmx.de>
*/
package cmd

import (
	"github.com/spf13/cobra"
	"github.com/willie68/wssg/internal/generator"
	"github.com/willie68/wssg/internal/logging"
	"github.com/willie68/wssg/internal/server"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "auto generate, watch and start a http server on port 8080",
	Long:  `auto generate, watch and start a http server on port 8080`,
	RunE: func(cmd *cobra.Command, args []string) error {
		force, _ := cmd.Flags().GetBool("force")
		clear, _ := cmd.Flags().GetBool("clear")
		return Serve(rootFolder, force, clear)
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	serveCmd.Flags().BoolP("force", "f", false, "force build. Unchanged page content will be overwritten.")
	serveCmd.Flags().BoolP("clear", "c", false, "clear output folder. Tha output folder will be delete before.")
}

// Serve starting a local http server serving the generated files
func Serve(rootFolder string, force, clear bool) error {
	log := logging.New().WithName("serve")
	log.Info("generate web site")
	gen := generator.New(rootFolder, force, generator.WithAutoreload(true))
	if clear {
		gen.ClearOutput()
	}
	err := gen.Execute()
	if err != nil {
		return err
	}
	s := server.New(rootFolder, gen)
	return s.Serve()
}

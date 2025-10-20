package main

import (
	"encoding/json"
	"fmt"
	"github.com/VieiraGabrielAlexandre/testcoach/internal/config"
	"github.com/VieiraGabrielAlexandre/testcoach/internal/core"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"os"
)

func runCmd() *cobra.Command {
	var ci bool
	cmd := &cobra.Command{
		Use: "run [target]",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(viper.GetString("config"))
			if err != nil {
				return err
			}

			targets := cfg.Targets
			if len(args) == 1 {
				targets = cfg.Only(args[0])
			}

			result, err := core.ExecuteAll(cmd.Context(), targets, core.Options{CI: ci})
			if err != nil {
				return err
			}

			// imprime JSON e define exit code baseado nos gates
			b, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(b))
			if !result.Passed {
				os.Exit(2)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&ci, "ci", false, "modo CI")
	return cmd
}

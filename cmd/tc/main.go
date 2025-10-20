// cmd/tc/main.go
package main

import (
	_ "github.com/VieiraGabrielAlexandre/testcoach/internal/runners/go" // register go runner(s)
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"os"
)

func main() {
	root := &cobra.Command{Use: "tc"}
	root.PersistentFlags().String("config", "testcoach.yaml", "config file")
	_ = viper.BindPFlag("config", root.PersistentFlags().Lookup("config"))

	root.AddCommand(runCmd())
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

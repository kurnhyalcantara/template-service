package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/koer/koer-module/pkg/config"
	svcconfig "github.com/koer/template-service/config"

	"github.com/koer/template-service/bootstrap"
)

// Injected at build time via -ldflags.
var (
	appConfig svcconfig.Config
)

func init() {
	// ── Load environment variables ───────────────
	err := config.Load(".env", &appConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "service",
		Short: "Template service",
		RunE: func(cmd *cobra.Command, args []string) error {
			app := bootstrap.NewApp(appConfig)
			return app.Run()
		},
	}

	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Generate a .env configuration template",
		RunE: func(cmd *cobra.Command, args []string) error {
			filename, _ := cmd.Flags().GetString("output")
			if err := config.GenerateConfig(filename, svcconfig.Config{}); err != nil {
				return fmt.Errorf("generate config: %w", err)
			}
			if filename == "" {
				filename = ".env"
			}
			fmt.Printf("config template written to %s\n", filename)
			return nil
		},
	}
	configCmd.Flags().StringP("output", "o", ".env", "output filename for the generated config")

	rootCmd.AddCommand(configCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

package cmd

import (
	"github.com/Alonza0314/quant-tranc/web/backend/config"
	"github.com/Alonza0314/quant-tranc/web/backend/internal"
	"github.com/Alonza0314/quant-tranc/web/backend/logger"
	"os"
	"os/signal"
	"syscall"

	loggergoUtil "github.com/Alonza0314/logger-go/v2/util"
	"github.com/free-ran-ue/util"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "quant-tranc",
	Short: "Taiwan stock quant trading backend: market data, backtests and daily signals",
	Run:   runServer,
}

func init() {
	rootCmd.Flags().StringP("config", "c", "config.yaml", "Path to the configuration file")
	if err := rootCmd.MarkFlagRequired("config"); err != nil {
		panic(err)
	}
}

func runServer(cmd *cobra.Command, args []string) {
	configFilePath, err := cmd.Flags().GetString("config")
	if err != nil {
		panic(err)
	}

	appConfig := config.Config{}
	if err := util.LoadFromYaml(configFilePath, &appConfig); err != nil {
		panic(err)
	}

	logger := logger.NewBackendLogger(loggergoUtil.LogLevelString(appConfig.Logger.Level), "", true)

	server := internal.NewBackend(&appConfig, logger)
	if server == nil {
		panic("failed to initialize the backend")
	}

	server.Start()
	defer server.Stop()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/thebigmatchplayer/etherfi-bid-watcher/config"
	"github.com/thebigmatchplayer/etherfi-bid-watcher/exporter"
	"github.com/thebigmatchplayer/etherfi-bid-watcher/utils"
	"go.uber.org/zap"
)

func main() {
	configPath := flag.String("config", "./config.toml", "Path to configuration file")
	flag.Parse()

	if _, err := os.Stat(*configPath); os.IsNotExist(err) {
		fmt.Printf("Config file not found: %s \n", *configPath)
	}

	utils.InitLogger()
	utils.Log.Info("STARTED EXPORTER")

	cfg := config.LoadConfig(*configPath)

	utils.Log.Info("CONFIG:", zap.Any("value", cfg))

	metrics := exporter.InitMetric()
	go exporter.StartScraper(metrics, cfg.GraphqlStruct.GraphEndpoint, cfg.GraphqlStruct.BidderAddress, cfg.ExporterStruct.ScrapeInterval)
	exporter.StartHTTPServer(cfg)
}

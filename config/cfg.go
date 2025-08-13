package config

import (
	"os"

	"github.com/BurntSushi/toml"
	"github.com/thebigmatchplayer/etherfi-bid-watcher/utils"
	"go.uber.org/zap"
)

type Config struct {
	ExporterStruct struct {
		ScrapeInterval int `toml:"scrape_interval"`
		Port           int `toml:"port"`
	} `toml:"exporter"`
	GraphqlStruct struct {
		GraphEndpoint string `toml:"graph_endpoint"`
		BidderAddress string `toml:"bidder_address"`
	} `toml:"graphql"`
}

func LoadConfig(path string) *Config {
	file, err := os.OpenFile(path, os.O_RDONLY, 0440)
	if err != nil {
		utils.Log.Fatal("Unable to Load Config", zap.String("path", path), zap.Error(err))
	}
	defer file.Close()

	var cfg Config
	decoder := toml.NewDecoder(file)
	if _, err := decoder.Decode(&cfg); err != nil {
		utils.Log.Fatal("Unable to parse config", zap.Error(err))
	}

	//setting default exporter config
	setDefaultConfig(&cfg.ExporterStruct.ScrapeInterval, 15, "scrape_interval")
	setDefaultConfig(&cfg.ExporterStruct.Port, 6969, "port")
	//setting default graphql config
	setDefaultConfig(&cfg.GraphqlStruct.GraphEndpoint,
		"https://gateway-arbitrum.network.thegraph.com/api/73b09012e7e6301b5e0e20b45fd66b48/deployments/id/QmYXL6XeXyGC2DCnoQ45ApG68pi8irCZdRdtFx69FetRDd",
		"graph_endpoint",
	)
	setDefaultConfig(&cfg.GraphqlStruct.BidderAddress,
		"0xF905168FB8Df460F2eBcD2eb35773BA8cdFD9087",
		"bidder_address",
	)

	return &cfg
}

func setDefaultConfig[T comparable](field *T, defaultValue T, fieldName string) {
	var zeroValue T
	if *field == zeroValue {
		*field = defaultValue
		utils.Log.Warn("Config value missing, using default",
			zap.String("field", fieldName),
			zap.Any("default", defaultValue),
		)
	}
}

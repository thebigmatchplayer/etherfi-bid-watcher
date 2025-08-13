package exporter

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	BidWinCount prometheus.Gauge
}

func InitMetric() *Metrics {
	m := &Metrics{
		BidWinCount: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "bid_win_count",
			Help: "total number of bids with status=WON",
		}),
	}

	prometheus.MustRegister(m.BidWinCount)
	return m
}

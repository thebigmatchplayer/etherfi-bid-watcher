package exporter

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/thebigmatchplayer/etherfi-bid-watcher/utils"
	"go.uber.org/zap"
)

var gqlQuery = `
query bids($page: Int = 0, $bidderAddress: String!) {
  bids(
    where: {bidderAddress: $bidderAddress}
    skip: $page
    first: 1000
  ) {
    status
  }
}
`

type gqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type gqlResponse struct {
	Data struct {
		Bids []struct {
			Status string `json:"status"`
		} `json:"bids"`
	} `json:"data"`
}

func StartScraper(metrics *Metrics, gqlEndpoint string, bidderAddress string, interval int) {
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		totalWon := 0
		utils.Log.Info("Starting scrape interval", zap.String("bidder", bidderAddress))

		for page := 0; page < 5; page++ {
			variables := map[string]interface{}{
				"bidderAddress": bidderAddress,
				"page":          page * 1000,
			}

			reqBody, _ := json.Marshal(gqlRequest{
				Query:     gqlQuery,
				Variables: variables,
			})

			resp, err := http.Post(gqlEndpoint, "application/json", bytes.NewBuffer(reqBody))
			if err != nil {
				utils.Log.Error("failed to send GraphQL request", zap.Error(err))
				continue
			}

			bodyBytes, err := io.ReadAll(resp.Body)
			resp.Body.Close() // close immediately
			if err != nil {
				utils.Log.Error("failed to read response body", zap.Error(err))
				continue
			}

			// Unmarshal the GraphQL response
			var gqlResp gqlResponse
			if err := json.Unmarshal(bodyBytes, &gqlResp); err != nil {
				utils.Log.Error("failed to decode GraphQL response", zap.Error(err))
				continue
			}

			if len(gqlResp.Data.Bids) == 0 {
				utils.Log.Info("No more bids on this page, stopping pagination", zap.Int("page", page))
				break
			}

			// Count WON bids for this page
			pageWon := 0
			for _, bid := range gqlResp.Data.Bids {
				if bid.Status == "WON" {
					pageWon++
				}
			}

			utils.Log.Info("Page WON count", zap.Int("page", page+1), zap.Int("won", pageWon))
			totalWon += pageWon
		}

		metrics.BidWinCount.Set(float64(totalWon))
		utils.Log.Info("Total WON bids in this interval", zap.Int("totalWon", totalWon))
	}
}

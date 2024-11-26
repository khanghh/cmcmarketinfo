package main

import (
	"marketcap/model"
	"time"
)

type MarketState struct {
	CmcID             uint     `json:"id"`
	Name              string   `json:"name"`
	Symbol            string   `json:"symbol"`
	MaxSupply         *float64 `json:"max_supply"`
	CirculatingSupply float64  `json:"circulating_supply"`
	TotalSupply       float64  `json:"total_supply"`
	TvlRatio          float64  `json:"tvl_ratio"`
	Quote             struct {
		USDValues MarketQuote `json:"usd"`
	} `json:"quote"`
}

func (s *MarketState) ToModel() *model.MarketState {
	quote := s.Quote.USDValues
	return &model.MarketState{
		CMCID:                 s.CmcID,
		Name:                  s.Name,
		Symbol:                s.Symbol,
		MaxSupply:             s.MaxSupply,
		CirculatingSupply:     s.CirculatingSupply,
		TotalSupply:           s.TotalSupply,
		MarketCap:             quote.MarketCap,
		FullyDilutedMarketCap: quote.FullyDilutedMarketCap,
		TotalValueLocked:      quote.TotalValueLocked,
		PriceUSD:              quote.Price,
		Volume24h:             quote.Volume24h,
		VolumeChange24h:       quote.VolumeChange24h,
		PercentChange24h:      quote.PercentChange24h,
	}
}

type MarketQuote struct {
	Price                 float64   `json:"price"`
	Volume24h             float64   `json:"volume_24h"`
	VolumeChange24h       float64   `json:"volume_change_24h"`
	PercentChange24h      float64   `json:"percent_change_24h"`
	MarketCap             float64   `json:"market_cap"`
	MarketCapDominance    float64   `json:"market_cap_dominance"`
	FullyDilutedMarketCap float64   `json:"fully_diluted_market_cap"`
	TotalValueLocked      float64   `json:"tvl"`
	LastUpdated           time.Time `json:"last_updated"`
}

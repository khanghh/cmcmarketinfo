package model

import "time"

type MarketState struct {
	ID                    uint      `gorm:"column:id;primarykey"`
	CMCID                 uint      `gorm:"column:cmc_id;uniqueIndex"`
	Name                  string    `gorm:"column:name"`
	Symbol                string    `gorm:"column:symbol"`
	MaxSupply             *float64  `gorm:"column:max_supply"`
	CirculatingSupply     float64   `gorm:"column:circulating_supply"`
	TotalSupply           float64   `gorm:"column:total_supply"`
	MarketCap             float64   `gorm:"column:market_cap"`
	FullyDilutedMarketCap float64   `gorm:"column:fully_diluted_market_cap"`
	TotalValueLocked      float64   `gorm:"column:total_value_locked"`
	PriceUSD              float64   `gorm:"column:price_usd"`
	Volume24h             float64   `gorm:"column:volume24h"`
	VolumeChange24h       float64   `gorm:"column:volume_change24h"`
	PercentChange24h      float64   `gorm:"column:percent_change24h"`
	CreatedAt             time.Time `gorm:"column:created_at"`
	UpdatedAt             time.Time `gorm:"column:updated_at"`
}

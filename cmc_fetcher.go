package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"marketcap/model"
	"net/http"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/log"
	"gorm.io/gorm"
)

const (
	cmcAPIUrl      = "https://pro-api.coinmarketcap.com"
	cmcAPIQuotesV2 = "/v2/cryptocurrency/quotes/latest"
)

type CoinMarketCapFetcher struct {
	db        *gorm.DB
	interval  time.Duration
	cmcApiKey string
	wg        sync.WaitGroup

	baseCtx  context.Context
	cancelFn context.CancelFunc
}

func (f *CoinMarketCapFetcher) FetchQuoteLatest(id uint) (*MarketState, error) {
	url := fmt.Sprintf("%s?id=%d", cmcAPIUrl+cmcAPIQuotesV2, id)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("X-CMC_PRO_API_KEY", f.cmcApiKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	var result struct {
		Data map[string]*MarketState `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if result.Data == nil {
		return nil, errors.New("no data")
	}
	if state, ok := result.Data[fmt.Sprint(id)]; ok {
		return state, nil
	}
	return nil, errors.New("unexpected response")
}

func (f *CoinMarketCapFetcher) UpdateOrCreate(val *model.MarketState) error {
	ret := f.db.Model(&model.MarketState{}).Where("cmc_id = ?", val.CMCID).Select("id").Scan(&val.ID)
	if ret.Error != nil && errors.Is(ret.Error, gorm.ErrRecordNotFound) {
		f.db.Create(&val)
	}
	return f.db.Save(&val).Error
}

func (f *CoinMarketCapFetcher) fetchMarketData() {
	cmcIDs, err := f.loadCMCIDs()
	if err != nil {
		log.Error("Could not load cryptocurrentcies ID from database", "error", err)
		return
	}
	log.Info("Fetching market data from CoinMarketCap", "count", len(cmcIDs))
	for _, id := range cmcIDs {
		val, err := f.FetchQuoteLatest(id)
		if err != nil {
			log.Error("Could not fetch market data from CoinMarketCap", "error", err)
			return
		}
		if err := f.UpdateOrCreate(val.ToModel()); err != nil {
			log.Error("Could not save market data to database", "error", err)
			return
		}
	}
}

// loadCMCIDs load all CoinMarketCap cryptocurrencies ID from database
func (f *CoinMarketCapFetcher) loadCMCIDs() ([]uint, error) {
	var ids []uint
	result := f.db.Model(&model.MarketState{}).Select("cmc_id").Scan(&ids)
	if result.Error != nil {
		return nil, result.Error
	}
	return ids, nil
}

func (f *CoinMarketCapFetcher) Run() error {
	f.baseCtx, f.cancelFn = context.WithCancel(context.Background())
	go f.syncLoop(f.baseCtx)
	return nil
}

func (f *CoinMarketCapFetcher) syncLoop(ctx context.Context) {
	for {
		startTime := time.Now()
		f.fetchMarketData()
		elapsed := time.Since(startTime)
		select {
		case <-ctx.Done():
			return
		case <-time.After(f.interval - elapsed):
		}
	}
}

func (f *CoinMarketCapFetcher) Stop() error {
	if f.cancelFn != nil {
		f.cancelFn()
		f.wg.Wait()
	}
	return nil
}

func NewCoinMarketCapFetcher(db *gorm.DB, cmcApiKey string, interval time.Duration) *CoinMarketCapFetcher {
	return &CoinMarketCapFetcher{
		db:        db,
		interval:  interval,
		cmcApiKey: cmcApiKey,
	}
}

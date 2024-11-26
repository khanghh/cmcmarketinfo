package main

import (
	"fmt"
	"strconv"

	"github.com/urfave/cli/v2"
)

var addCmd = &cli.Command{
	Name:   "add",
	Usage:  "Add a cryptocurrentcy ID to fetching for market data from CoinMarketCap",
	Action: add,
}

func getIdList(cli *cli.Context) []uint {
	ret := make([]uint, 0)
	for _, val := range cli.Args().Slice() {
		intVal, err := strconv.Atoi(val)
		if err != nil {
			panic("invalid id provided")
		}
		ret = append(ret, uint(intVal))
	}
	return ret
}

func add(cli *cli.Context) error {
	initLogger(cli)
	db := mustInitPostgresDatabase(cli)
	cmcApiKey := cli.String(cmcApiKeyFlag.Name)
	cmcIds := getIdList(cli)

	fetcher := NewCoinMarketCapFetcher(db, cmcApiKey, 0)
	for _, cmcId := range cmcIds {
		fmt.Printf("Fetching market quote from CoinMarketCap id: %d\n", cmcId)
		val, err := fetcher.FetchQuoteLatest(cmcId)
		if err != nil {
			return err
		}
		if err := fetcher.UpdateOrCreate(val.ToModel()); err != nil {
			return err
		}
	}
	return nil
}

package main

import (
	"fmt"
	"log"
	"marketcap/model"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	glog "github.com/ethereum/go-ethereum/log"
	"github.com/urfave/cli/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	// Git SHA1 commit hash of the release (set via linker flags)
	gitCommit = ""
	// The date of the release (set via linker flags)
	gitDate = ""
	// The version of the release (set via linker flags)
	gitTag = ""
	// The app that holds all commands and flags.
	app *cli.App
)

var (
	pgDSNFlag = &cli.StringFlag{
		Name:     "pgdsn",
		Aliases:  []string{"pgurl"},
		Required: true,
		EnvVars:  []string{"POSTGRES_URL"},
		Usage:    "Postgres data source name or connection string",
	}
	cmcApiKeyFlag = &cli.StringFlag{
		Name:     "apikey",
		Required: true,
		EnvVars:  []string{"CMC_API_KEY"},
		Usage:    "Coinmarketcap API key",
	}
	pollIntervalFlag = &cli.DurationFlag{
		Name:  "interval",
		Value: 1 * time.Hour,
		Usage: "Polling interval to fetch data from Coinmarketcap",
	}
	verbosityFlag = &cli.IntFlag{
		Name:    "verbosity",
		Usage:   "Log verbosity level (0-5)",
		Value:   3,
		EnvVars: []string{"VERBOSITY"},
	}
)

func initLogger(cli *cli.Context) {
	verbosity := cli.Int(verbosityFlag.Name)
	glogger := glog.NewGlogHandler(glog.StreamHandler(os.Stderr, glog.TerminalFormat(true)))
	glogger.Verbosity(glog.Lvl(verbosity))
	glog.Root().SetHandler(glogger)
}

func init() {
	app = cli.NewApp()
	app.Action = run
	app.Name = filepath.Base(os.Args[0])
	app.Usage = fmt.Sprintf("CoinMarketCap data fetcher %s", gitTag)
	app.Version = fmt.Sprintf("%s - %s ", gitCommit, gitDate)
	app.Commands = []*cli.Command{addCmd}
	app.Flags = []cli.Flag{
		pgDSNFlag,
		cmcApiKeyFlag,
		pollIntervalFlag,
		verbosityFlag,
	}
}

func mustInitPostgresDatabase(cli *cli.Context) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cli.String(pgDSNFlag.Name)), &gorm.Config{
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		log.Fatalf("Could not open postgres database: %v", err)
	}

	err = db.AutoMigrate(&model.MarketState{})
	if err != nil {
		log.Fatalf("Failed to initialize postgres database: %v", err)
	}
	return db
}

func run(cli *cli.Context) error {
	initLogger(cli)
	db := mustInitPostgresDatabase(cli)
	interval := cli.Duration(pollIntervalFlag.Name)
	cmcApiKey := cli.String(cmcApiKeyFlag.Name)
	fetcher := NewCoinMarketCapFetcher(db, cmcApiKey, interval)

	if err := fetcher.Run(); err != nil {
		return err
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	return fetcher.Stop()
}

func main() {
	if err := app.Run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

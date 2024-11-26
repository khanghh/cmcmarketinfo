# ethevent
Fetch market state from CoinMarketCap and store to postgres database

## Usage
```bash
NAME:
   fetcher - CoinMarketCap data fetcher v0.0.1

USAGE:
   fetcher [global options] command [command options]

VERSION:
   9ba3911a5e6b73bd21981f2e55844caf5d0508ac - 2024-11-26T13:10:06 

COMMANDS:
   add      Add a cryptocurrentcy ID to fetching for market data from CoinMarketCap
   help, h  Shows a list of commands or help for one command

GLOBAL OPTIONS:
   --pgdsn value, --pgurl value  Postgres data source name or connection string [$POSTGRES_URL]
   --apikey value                Coinmarketcap API key [$CMC_API_KEY]
   --interval value              Polling interval to fetch data from Coinmarketcap (default: 1h0m0s)
   --verbosity value             Log verbosity level (0-5) (default: 3) [$VERBOSITY]
   --help, -h                    show help
   --version, -v                 print the version
```

* Add token to fetch market data
```bash
POSTGRES_URL=<postgres_connstr> CMC_API_KEY=<cmc_api_key> ./build/bin/fetcher add <cmc_currentcy_id>
```

* Run fetcher deamon: 
```bash
./build/bin/fetcher --pgdsn=<postgres_connstr> \
  --apikey=<cmc_api_key> \
  --interval=1h
```

## Contributing

Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

Please make sure to update tests as appropriate.
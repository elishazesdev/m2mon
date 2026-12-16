package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/elishazesdev/mv2mon/internal/database"
	indexer "github.com/elishazesdev/mv2mon/internal/indexer/morphoblue"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dialCtx, cancelDial := context.WithCancel(ctx)
	defer cancelDial()
	backend, err := ethclient.DialContext(dialCtx, os.Getenv("RPC_URL"))
	if err != nil {
		panic(err)
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	markets, err := indexer.Run(runCtx, 1, backend, database.NewInMem(), backend, backend, backend)
	if err != nil {
		panic(err)
	}

	for i, market := range markets {
		fmt.Printf("[%d]\n\nmarket params\n loan token: %s \n collateral token: %s\n orcale: %s\n Irm: %s\n Lltv: %s\n", i,
			market.MarketParams.LoanToken.String(),
			market.MarketParams.CollateralToken.String(),
			market.MarketParams.Oracle.String(),
			market.MarketParams.Irm.String(),
			market.MarketParams.Lltv.String(),
		)
	}
}

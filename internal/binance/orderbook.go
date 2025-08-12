package binance

import (
	"strconv"
)

type OrderBook struct {
	BestBid float64
	BestAsk float64
}

func (ob *OrderBook) Update(bids, asks [][]string) {
	if len(bids) > 0 {
		if bid, err := strconv.ParseFloat(bids[0][0], 64); err == nil {
			ob.BestBid = bid
		}
	}
	if len(asks) > 0 {
		if ask, err := strconv.ParseFloat(asks[0][0], 64); err == nil {
			ob.BestAsk = ask
		}
	}
}

func (ob *OrderBook) Spread() float64 {
	return (ob.BestAsk - ob.BestBid) / ob.BestAsk * 100
}

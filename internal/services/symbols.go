package services

import (
	"encoding/json"
	"net/http"
	"sort"
)

type Info struct {
	Symbols []struct {
		Symbol       string `json:"symbol"`
		ContractType string `json:"contractType"`
		QuoteAsset   string `json:"quoteAsset"`
	} `json:"symbols"`
}

type Ticker struct {
	Symbol string  `json:"symbol"`
	Volume float64 `json:"quoteVolume,string"`
}

var excludedSymbols = map[string]bool{
	"BTCUSDT": true,
	"ETHUSDT": true,
	"SOLUSDT": true,
	"XRPUSDT": true,
	"ADAUSDT": true,
	"BNBUSDT": true,
	"LTCUSDT": true,
	"BCHUSDT": true,
	"BULLAUSDT": true,
}

// Получить топ N символов PERPETUAL с USDT по объёму
func GetTopLiquidFuturesSymbols(limit int) ([]string, error) {
	// Получаем все PERPETUAL USDT фьючерсы
	resp, err := http.Get("https://fapi.binance.com/fapi/v1/exchangeInfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var exchangeInfo Info
	if err := json.NewDecoder(resp.Body).Decode(&exchangeInfo); err != nil {
		return nil, err
	}

	validSymbols := map[string]bool{}
	for _, s := range exchangeInfo.Symbols {
		if s.ContractType == "PERPETUAL" && s.QuoteAsset == "USDT" {
			validSymbols[s.Symbol] = true
		}
	}

	// Получаем объёмы торговли
	tickerResp, err := http.Get("https://fapi.binance.com/fapi/v1/ticker/24hr")
	if err != nil {
		return nil, err
	}
	defer tickerResp.Body.Close()

	var tickers []Ticker
	if err := json.NewDecoder(tickerResp.Body).Decode(&tickers); err != nil {
		return nil, err
	}

	filtered := []Ticker{}
	for _, t := range tickers {
		if validSymbols[t.Symbol] && !excludedSymbols[t.Symbol] {
			filtered = append(filtered, t)
		}
	}

	// Сортируем по убыванию объема
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Volume > filtered[j].Volume
	})

	// Берём top N
	top := []string{}
	for i := 0; i < limit && i < len(filtered); i++ {
		top = append(top, filtered[i].Symbol)
	}
	return top, nil
}

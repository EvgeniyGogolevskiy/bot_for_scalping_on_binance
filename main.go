package main

import (
	"bot/internal/binance"
	"bot/internal/services"
	"log"
	"strings"
)

func main() {
	// Получаем 100 самых ликвидных PERPETUAL USDT фьючерсов
	symbols, err := services.GetTopLiquidFuturesSymbols(100)
	if err != nil {
		log.Fatalf("Ошибка при получении символов: %v", err)
	}

	log.Printf("Запускаем %d клиентов Binance...\n", len(symbols))

	for _, symbol := range symbols {
		client := binance.NewClient(strings.ToLower(symbol))
		go client.Listen()
	}

	select {} // держим main
}

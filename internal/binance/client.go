package binance

import (
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"

	"bot/internal/createOrder"
	"bot/internal/models"
	"bot/telegram"

	"github.com/gorilla/websocket"
)

var isTradeActive atomic.Bool

type BinanceClient struct {
	Symbol      string
	Kline       *Kline
	OrderBook   *OrderBook
	streamURL   string
	conn        *websocket.Conn
	messageChan chan map[string]interface{}
}

func NewClient(symbol string) *BinanceClient {
	symbol = strings.ToLower(symbol)
	streamURL := fmt.Sprintf(
		"wss://fstream.binance.com/stream?streams=%s@bookTicker/%s@kline_15m",
		symbol, symbol,
	)

	conn, _, err := websocket.DefaultDialer.Dial(streamURL, nil)
	if err != nil {
		log.Fatal("WebSocket connection failed:", err)
	}

	return &BinanceClient{
		Symbol:      symbol,
		Kline:       &Kline{},
		OrderBook:   &OrderBook{},
		streamURL:   streamURL,
		conn:        conn,
		messageChan: make(chan map[string]interface{}, 100),
	}
}

func (bc *BinanceClient) Listen() {
	for {
		_, msg, err := bc.conn.ReadMessage()
		flagConn := true
		if err != nil {
			log.Printf("Read error for symbol %s: %v", bc.Symbol, err)
			// Закрываем текущее соединение
			_ = bc.conn.Close()
			flagConn = false

			// Пытаемся переподключиться
			for !flagConn {
				time.Sleep(5 * time.Minute)
				newConn, err := dialWebSocket(bc.Symbol)
				if err != nil {
					log.Printf("Reconnection failed for symbol %s: %v", bc.Symbol, err)
					continue
				}
				bc.conn = newConn
				log.Printf("Reconnected WebSocket for symbol %s", bc.Symbol)
				flagConn = true
			}
			continue
		}

		// Обработка сообщения
		bc.processMessage(msg)
	}
}

func dialWebSocket(symbol string) (*websocket.Conn, error) {
	url := fmt.Sprintf("wss://fstream.binance.com/ws/%s@depth@100ms/%s@kline_15m", strings.ToLower(symbol), strings.ToLower(symbol))
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func (bc *BinanceClient) processMessage(msg []byte) {
	event := models.ParseWSMessage(msg)

	switch event.Type {
	case "bookTicker":
		bc.OrderBook.Update(event.Bids, event.Asks)
	case "kline":
		if event.Kline != nil {
			bc.Kline.Update(event.Kline)
		}
	}

	bc.checkSignal()
}

func (bc *BinanceClient) checkSignal() {
	
	bid := bc.OrderBook.BestBid
	ask := bc.OrderBook.BestAsk
	spread := (ask - bid) / ask * 100
	amplitude := bc.Kline.Amplitude()
	volume := bc.Kline.Volume

	if spread >= 0.8 && spread <= 2.5 && volume > 90000 && amplitude < 5.0 && !isTradeActive.Load() {
		if isTradeActive.CompareAndSwap(false, true) {
			// Уведомляем о входе
			msg := fmt.Sprintf("Сигнал по %s! Спред: %.4f%% | Bid: %.6f | Ask: %.6f | vol: %.2f | ampl: %.2f", bc.Symbol, spread, bid, ask, bc.Kline.Volume, amplitude)
			log.Println(msg)
			go telegram.SendMessage(msg)
			go bc.handleSignal(ask, bid, spread)
		}
	}
}

func (bc *BinanceClient) handleSignal(ask, bid, spread float64) {

	spreadAbs := ask - bid
	if spreadAbs <= 0 {
		return
	}

	// Вычисляем лимитные уровни (на 40% от спреда)
	limitBuy := bid + spreadAbs/2.8
	limitSell := ask - spreadAbs/2.8

	// открываем две лимитки на покупку
	sides := "BUY"
	amount := createOrder.SizeLot(130, limitBuy, 1)
	buyOrderID, err := createOrder.CreateLimitOrder(strings.ToUpper(bc.Symbol), sides, amount, limitBuy)
	if err != nil {
		go telegram.SendMessage("сломався")
		log.Fatalf("Не удалось создать лимитный ордер: %s", err)
	}
	avgOrderBuyID, err := createOrder.CreateLimitOrder(strings.ToUpper(bc.Symbol), sides, amount*2, limitBuy*(1 - spread * 5 / 100))
	if err != nil {
		go telegram.SendMessage("сломався")
		log.Fatalf("Не удалось создать лимитный ордер: %s", err)
	}

	// открываем две лимитки на продажу
	sides = "SELL"
	sellOrderID, err := createOrder.CreateLimitOrder(strings.ToUpper(bc.Symbol), sides, amount, limitSell)
	if err != nil {
		go telegram.SendMessage("сломався")
		log.Fatalf("Не удалось создать лимитный ордер: %s", err)
	}
	avgOrderSellID, err := createOrder.CreateLimitOrder(strings.ToUpper(bc.Symbol), sides, amount*2, limitSell*(1 + spread * 5 / 100))
	if err != nil {
		go telegram.SendMessage("сломався")
		log.Fatalf("Не удалось создать лимитный ордер: %s", err)
	}

	log.Printf("Лимитные ордера выставлены для %s: Buy %.6f | Sell %.6f", bc.Symbol, limitBuy, limitSell)

	// Запускаем мониторинг исполнения лимиток
	go bc.monitorLimitOrderExecution(buyOrderID, sellOrderID, avgOrderBuyID, avgOrderSellID, amount, limitBuy, limitSell, spread)
}

func (bc *BinanceClient) monitorLimitOrderExecution(buyOrderID, sellOrderID, avgOrderBuyID, avgOrderSellID int64, amount, limitBuy, limitSell, spread float64) {
	var err error
	defer isTradeActive.Store(false)
	buyExecuted := false
	sellExecuted := false

	for {
		time.Sleep(150 * time.Millisecond)

		// проверяем сработала ли лимитка на покупку
		if buyOrderID != 0 {
			buyOrderID = createOrder.CheckOrderStatus(buyOrderID, strings.ToUpper(bc.Symbol))
			if buyOrderID == 0 {
				buyExecuted = true
				createOrder.CancelOrder(avgOrderSellID, strings.ToUpper(bc.Symbol))
			}
		} else {
			buyExecuted = true
		}

		// проверяем сработала ли лимитка на продажу
		if sellOrderID != 0 {
			sellOrderID = createOrder.CheckOrderStatus(sellOrderID, strings.ToUpper(bc.Symbol))
			if sellOrderID == 0 {
				sellExecuted = true
				createOrder.CancelOrder(avgOrderBuyID, strings.ToUpper(bc.Symbol))
			}
		} else {
			sellExecuted = true
		}

		// проверяем сработала ли лимитка для усреднения на покупку
		if avgOrderBuyID != 0 {
			avgOrderBuyID = createOrder.CheckOrderStatus(avgOrderBuyID, strings.ToUpper(bc.Symbol))
			if avgOrderBuyID == 0 && !sellExecuted {
				createOrder.CancelOrder(sellOrderID, strings.ToUpper(bc.Symbol))
				sides := "SELL"
				sellOrderID, err = createOrder.CreateLimitOrder(strings.ToUpper(bc.Symbol), sides, amount*3, limitSell*(1 - spread * 2.7 / 100))
				if err != nil {
					go telegram.SendMessage("сломався")
					log.Fatalf("Не удалось создать лимитный ордер: %s", err)
				}
			}
		}

		// проверяем сработала ли лимитка для усреднения на продажу
		if avgOrderSellID != 0 {
			avgOrderSellID = createOrder.CheckOrderStatus(avgOrderSellID, strings.ToUpper(bc.Symbol))
			if avgOrderSellID == 0 && !buyExecuted {
				createOrder.CancelOrder(buyOrderID, strings.ToUpper(bc.Symbol))
				sides := "BUY"
				buyOrderID, err = createOrder.CreateLimitOrder(strings.ToUpper(bc.Symbol), sides, amount*3, limitBuy*(1 + spread * 2.7 / 100))
				if err != nil {
					go telegram.SendMessage("сломався")
					log.Fatalf("Не удалось создать лимитный ордер: %s", err)
				}
			}
		}

		if buyExecuted && sellExecuted {
			if avgOrderBuyID != 0 {
				createOrder.CancelOrder(avgOrderBuyID, strings.ToUpper(bc.Symbol))
			}
			if avgOrderSellID != 0 {
				createOrder.CancelOrder(avgOrderSellID, strings.ToUpper(bc.Symbol))
			}
			msg := fmt.Sprintf("Сделка завершена по %s!", bc.Symbol)
			log.Println(msg)
			go telegram.SendMessage(msg)
			return
		}
	}
}

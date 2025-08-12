package createOrder

import (
	"bot/config"
	"context"
	"fmt"
	"log"
	"math"
	"strconv"

	"github.com/adshao/go-binance/v2/futures"
)

func SizeLot(quantity, price, koef float64) float64 {
	var lot float64

	lot = quantity / price * koef

	if price <= quantity {
		lot = math.Round(lot)
	} else if quantity < price && price <= quantity*10 {
		lot = math.Round(lot*10) / 10
	} else if quantity*10 < price && price <= quantity*100 {
		lot = math.Round(lot*100) / 100
	} else if quantity*100 < price && price <= quantity*1000 {
		lot = math.Round(lot*1000) / 1000
	} else {
		lot = math.Round(lot*10000) / 10000
	}

	return lot
}

func CreateOrder(symbol, sides string, quantity float64) bool {

	strQuantity := fmt.Sprintf("%f", quantity)

	// Создание клиента Binance Futures
	client := futures.NewClient(config.ApiKey, config.SecretKey)

	// Создание сервиса создания ордера
	createOrderService := client.NewCreateOrderService()

	// Установка параметров для маркет-ордера
	side := futures.SideTypeBuy

	if sides == "SELL" {
		side = futures.SideTypeSell
	}

	// Установка параметров ордера в сервисе создания ордера
	createOrderService.Symbol(symbol).Side(side).Quantity(strQuantity).Type(futures.OrderTypeMarket)

	ctx := context.Background()

	// Открытие маркет-ордера
	_, err := createOrderService.Do(ctx)
	if err != nil {
		log.Println("Ошибка при создании маркет-ордера:", err, symbol, strQuantity)
		return false
	}
	return true
}

func CreateOrderForClose(symbol, sides, quantity string) bool {

	// Создание клиента Binance Futures
	client := futures.NewClient(config.ApiKey, config.SecretKey)

	// Создание сервиса создания ордера
	createOrderService := client.NewCreateOrderService()

	// Установка параметров для маркет-ордера
	side := futures.SideTypeSell
	positionSide := futures.PositionSideTypeLong

	if sides == "SELL" {
		side = futures.SideTypeBuy
		positionSide = futures.PositionSideTypeShort
	}

	// Установка параметров ордера в сервисе создания ордера
	createOrderService.Symbol(symbol).Side(side).Quantity(quantity).Type(futures.OrderTypeMarket).PositionSide(positionSide)

	ctx := context.Background()

	// Открытие маркет-ордера
	_, err := createOrderService.Do(ctx)
	if err != nil {
		log.Println("Ошибка при создании маркет-ордера:", err, symbol, quantity)
		return false
	}
	return true
}

func ClosePosition(symbol, direction string) {
	ctx := context.Background()
	client := futures.NewClient(config.ApiKey, config.SecretKey)

	// Получение всех позиций по символу
	positions, err := client.NewGetPositionRiskService().Symbol(symbol).Do(ctx)
	if err != nil {
		log.Fatalf("Ошибка при получении позиций: %v", err)
	}

	// Фильтрация позиций по направлению (BUY или SELL)
	var qty float64
	var side futures.SideType
	var positionSide futures.PositionSideType
	for _, pos := range positions {
		if direction == "BUY" && pos.PositionAmt > "0" {
			qty = parseQuantity(pos.PositionAmt)
			side = futures.SideTypeSell
			positionSide = futures.PositionSideTypeLong
			break
		} else if direction == "SELL" && pos.PositionAmt < "0" {
			qty = -parseQuantity(pos.PositionAmt) // отрицательное количество для шорта
			side = futures.SideTypeBuy
			positionSide = futures.PositionSideTypeShort
			break
		}
	}

	if qty == 0 {
		log.Printf("Нет открытой позиции в направлении: %s для символа: %s\n", direction, symbol)
		return
	}

	// Создание и выполнение ордера на закрытие позиции
	_, err = client.NewCreateOrderService().
		Symbol(symbol).
		Side(side).
		Type(futures.OrderTypeMarket).
		Quantity(fmt.Sprintf("%f", qty)).
		PositionSide(positionSide).
		Do(ctx)
	if err != nil {
		log.Fatalf("Ошибка при закрытии позиции: %v, для символа %s", err, symbol)
	}
}

func parseQuantity(quantity string) float64 {
	qty, err := strconv.ParseFloat(quantity, 64)
	if err != nil {
		log.Fatalf("Ошибка при парсинге количества: %v", err)
	}
	return qty
}

// CheckOrderStatus проверяет, исполнен ли ордер
func CheckOrderStatus(orderID int64, symbol string) int64 {
	client := futures.NewClient(config.ApiKey, config.SecretKey)

	// Создание сервиса для получения информации об ордере
	getOrderService := client.NewGetOrderService().Symbol(symbol).OrderID(orderID)

	ctx := context.Background()

	// Получение информации об ордере
	order, err := getOrderService.Do(ctx)
	if err != nil {
		log.Println(symbol, "Ошибка при получении информации об ордере:", err)
		return 0
	}

	// Проверка статуса ордера
	if order.Status == "FILLED" || order.Status == "CANCELED" {
		return 0
	}

	return order.OrderID
}
// CancelOrder отменяет лимитный ордер по ID и символу
func CancelOrder(orderID int64, symbol string) error {
	client := futures.NewClient(config.ApiKey, config.SecretKey)

	// Создание сервиса отмены ордера
	cancelOrderService := client.NewCancelOrderService().Symbol(symbol).OrderID(orderID)

	ctx := context.Background()

	// Отмена ордера
	_, err := cancelOrderService.Do(ctx)
	if err != nil {
		log.Println(symbol, "Ошибка при отмене ордера:", err, orderID)
		return err
	}
	return nil
}

// Функция для открытия лимитного ордера
func PlaceLimitOrder(client *futures.Client, symbol, side string, price, quantity float64) error {
	order, err := client.NewCreateOrderService().
		Symbol(symbol).
		Side(futures.SideType(side)).
		Type(futures.OrderTypeLimit).
		TimeInForce(futures.TimeInForceTypeGTC).
		Price(fmt.Sprintf("%.2f", price)).
		Quantity(fmt.Sprintf("%.3f", quantity)).
		Do(context.Background())

	if err != nil {
		return err
	}

	fmt.Printf("Открыт лимитный ордер: %+v\n", order)
	return nil
}

// CreateLimitOrder создает лимитный ордер на заданную цену
func CreateLimitOrder(symbol, sides string, quantity, price float64) (int64, error) {
	tickSize, err := GetTickSize(symbol)
	if err != nil {
		return 0, fmt.Errorf("не удалось получить шаг цены: %s", err)
	}

	adjustedPrice := AdjustPrice(price, tickSize)
	strQuantity := fmt.Sprintf("%f", quantity)
	strPrice := fmt.Sprintf("%f", adjustedPrice)

	// Создание клиента Binance Futures
	client := futures.NewClient(config.ApiKey, config.SecretKey)

	// Создание сервиса создания ордера
	createOrderService := client.NewCreateOrderService()

	// Установка параметров для лимитного ордера
	side := futures.SideTypeBuy
	if sides == "SELL" {
		side = futures.SideTypeSell
	}

	// Установка параметров ордера в сервисе создания ордера
	createOrderService.Symbol(symbol).
		Side(side).
		Quantity(strQuantity).
		Price(strPrice).
		Type(futures.OrderTypeLimit).
		TimeInForce(futures.TimeInForceTypeGTC)

	ctx := context.Background()

	// Открытие лимитного ордера
	order, err := createOrderService.Do(ctx)
	if err != nil {
		log.Println("Ошибка при создании лимитного ордера:", err, symbol, strQuantity, strPrice)
		return 0, err
	}
	return order.OrderID, nil
}

// GetTickSize возвращает шаг цены для символа
func GetTickSize(symbol string) (float64, error) {
	client := futures.NewClient(config.ApiKey, config.SecretKey)

	// Получение информации о бирже
	exchangeInfo, err := client.NewExchangeInfoService().Do(context.Background())
	if err != nil {
		return 0, err
	}

	// Поиск символа и возврат шага цены
	for _, s := range exchangeInfo.Symbols {
		if s.Symbol == symbol {
			for _, filter := range s.Filters {
				if filter["filterType"].(string) == "PRICE_FILTER" {
					tickSize, _ := strconv.ParseFloat(filter["tickSize"].(string), 64)
					return tickSize, nil
				}
			}
		}
	}
	return 0, fmt.Errorf("символ не найден")
}

// AdjustPrice корректирует цену по шагу цены
func AdjustPrice(price, tickSize float64) float64 {
	return float64(int(price/tickSize)) * tickSize
}

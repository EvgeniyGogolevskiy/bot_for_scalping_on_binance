package binance

import (
	"strconv"
)

type Kline struct {
	Open  float64
	Close float64
	Volume float64
	High float64
	Low float64
}

func (k *Kline) Update(data map[string]string) {
	open, _ := strconv.ParseFloat(data["o"], 64)
	close, _ := strconv.ParseFloat(data["c"], 64)
	volume, _ := strconv.ParseFloat(data["q"], 64)
	high, _ := strconv.ParseFloat(data["h"], 64)
	low, _ := strconv.ParseFloat(data["l"], 64)

	k.Open = open
	k.Close = close
	k.Volume = volume
	k.High = high
	k.Low = low
}

func (k *Kline) IsRed() bool {
	return k.Close < k.Open
}

func (k *Kline) IsGreen() bool {
	return k.Close > k.Open
}

func (k *Kline) Amplitude() float64 {
	return (k.High - k.Low) / k.Low * 100.0
}

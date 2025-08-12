package models

import (
	"encoding/json"
	"fmt"
)

type WSMessage struct {
	Type  string                 `json:"e"`
	Bids  [][]string             `json:"b"`
	Asks  [][]string             `json:"a"`
	Kline map[string]string      `json:"k"`
}

func ParseWSMessage(raw []byte) WSMessage {
	var wrapper struct {
		Stream string                 `json:"stream"`
		Data   map[string]interface{} `json:"data"`
	}

	var msg WSMessage

	err := json.Unmarshal(raw, &wrapper)
	if err != nil {
		return msg
	}

	eventType, ok := wrapper.Data["e"].(string)
	if !ok {
		return msg
	}
	msg.Type = eventType

	switch msg.Type {
	case "bookTicker":
		msg.Bids = [][]string{
			{fmt.Sprintf("%v", wrapper.Data["b"]), fmt.Sprintf("%v", wrapper.Data["B"])},
		}
		msg.Asks = [][]string{
			{fmt.Sprintf("%v", wrapper.Data["a"]), fmt.Sprintf("%v", wrapper.Data["A"])},
		}
	case "depthUpdate":
		if b, ok := wrapper.Data["b"].([]interface{}); ok {
			for _, bid := range b {
				msg.Bids = append(msg.Bids, toStringSlice(bid.([]interface{})))
			}
		}
		if a, ok := wrapper.Data["a"].([]interface{}); ok {
			for _, ask := range a {
				msg.Asks = append(msg.Asks, toStringSlice(ask.([]interface{})))
			}
		}
	case "kline":
		k, ok := wrapper.Data["k"].(map[string]interface{})
		if ok {
			msg.Kline = make(map[string]string)
			for key, value := range k {
				msg.Kline[key] = fmt.Sprintf("%v", value)
			}
		}
	}

	return msg
}

func toStringSlice(data []interface{}) []string {
	result := []string{}
	for _, v := range data {
		result = append(result, fmt.Sprintf("%v", v))
	}
	return result
}

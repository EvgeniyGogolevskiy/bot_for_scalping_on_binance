package telegram

import (
	"bot/config"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

func SendMessage(msg string) {
	bot, err := tgbotapi.NewBotAPI(config.TokenBot)
	if err != nil {
		log.Fatal(err)
	}

	message := tgbotapi.NewMessage(config.TgId, msg)
	_, err = bot.Send(message)
	if err != nil {
		log.Fatal(err)
	}
}

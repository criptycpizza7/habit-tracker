package main

import (
	"context"
	"log"

	"github.com/criptycpizza7/habit-tracker/tg/internal/tg"
)

func main() {
	tg_bot := tg.TGBot{}
	tg_bot.BuildBot(context.Background())
	log.Println("Starting Telegram bot...")
	tg_bot.Start()
}

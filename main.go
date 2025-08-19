package main

import (
	"context"
	"log"

	"github.com/ronaudinho/hns/hns"
)

func main() {
	ctx := context.Background()

	app := hns.NewApp()
	if err := app.MainPage(ctx); err != nil {
		log.Fatal(err)
	}
}

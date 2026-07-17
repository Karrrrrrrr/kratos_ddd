package main

import (
	"context"
	"kratos_ddd/service"
)

type App struct {
	cardService *service.CardService
}

func NewApp(cardService *service.CardService) *App {
	return &App{
		cardService: cardService,
	}
}

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	app, cleanup := initApp()
	defer cleanup()
	err := app.cardService.OpenCard(context.Background(), &service.OpenCardRequest{
		Amount: 1,
	})
	if err != nil {
		panic(err)
	}

}

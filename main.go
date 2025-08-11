package main

import (
	"skak-backend/config"
	"skak-backend/modules/players"

	"github.com/labstack/echo/v4"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	config.InitDB()
	e := echo.New()
	playersController := players.NewPlayersController()
	playersController.Routes(e)
	e.Logger.Fatal(e.Start(":3000"))
}

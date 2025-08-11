package players

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type IPlayersController interface {
	Routes(e *echo.Echo)
	GetAllPlayers(c echo.Context) error
	InsertPlayer(c echo.Context) error
	// UpdatePlayPlayer(c echo.Context) error
	// UpdateWinPlayer(c echo.Context) error
	// UpdateDrawPlayer(c echo.Context) error
	// UpdateLosePlayer(c echo.Context) error
	// DeletePlayer(c echo.Context) error
}

type playersController struct {
	service IPlayersService
}

func NewPlayersController() IPlayersController {
	return &playersController{
		service: NewPlayersService(),
	}
}

func (p *playersController) Routes(e *echo.Echo) {
	e.GET("/players", p.GetAllPlayers)
	e.POST("/players", p.InsertPlayer)
	// e.PUT("/players/play", p.UpdatePlayPlayer)
	// e.PUT("/players/win", p.UpdateWinPlayer)
	// e.PUT("/players/draw", p.UpdateDrawPlayer)
	// e.PUT("/players/lose", p.UpdateLosePlayer)
	// e.DELETE("/players", p.DeletePlayer)
}

func (p *playersController) GetAllPlayers(c echo.Context) error {
	players, err := p.service.GetAllPlayers()
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"data": players})
}

func (p *playersController) InsertPlayer(c echo.Context) error {
	type CreatePlayer struct {
		Name string `json:"name"`
	}
	player := CreatePlayer{}

	if err := c.Bind(&player); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	err := p.service.InsertPlayer(player.Name)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"data": "success"})
}

// func (p *playersController) UpdatePlayPlayer(c echo.Context) error {}
// func (p *playersController) UpdateWinPlayer(c echo.Context) error  {}
// func (p *playersController) UpdateDrawPlayer(c echo.Context) error {}
// func (p *playersController) UpdateLosePlayer(c echo.Context) error {}
// func (p *playersController) DeletePlayer(c echo.Context) error     {}

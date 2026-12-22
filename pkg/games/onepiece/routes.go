package onepiece

import (
	"github.com/JILI-GAMES/b_backend_games/pkg/common/rng"
	"github.com/JILI-GAMES/b_backend_games/pkg/common/settings"
	"github.com/JILI-GAMES/b_backend_games/pkg/common/telegram"
	"github.com/gofiber/fiber/v2"
)


type RouteGroup struct{}


func NewRouteGroup(rngProd *rng.Client, settingsProd *settings.Client, rngTest *rng.Client, settingsTest *settings.Client, telegram *telegram.Client) *RouteGroup {
	return &RouteGroup{}
}


func (rg *RouteGroup) Register(app *fiber.App) {
	app.Post("/spin/onepiece", rg.SpinHandler)
}

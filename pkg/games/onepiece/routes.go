package onepiece

import (
	"github.com/JILI-GAMES/b_backend_games/pkg/common/rng"
	"github.com/JILI-GAMES/b_backend_games/pkg/common/settings"
	"github.com/JILI-GAMES/b_backend_games/pkg/common/telegram"
	"github.com/gofiber/fiber/v2"
)

// RouteGroup keeps the existing constructor shape used by main.
type RouteGroup struct{}

// NewRouteGroup creates a route group. Reel generation does not use these clients.
func NewRouteGroup(rngProd *rng.Client, settingsProd *settings.Client, rngTest *rng.Client, settingsTest *settings.Client, telegram *telegram.Client) *RouteGroup {
	return &RouteGroup{}
}

// Register exposes the reel spin endpoint.
func (rg *RouteGroup) Register(app *fiber.App) {
	app.Post("/spin/onepiece", rg.SpinHandler)
}

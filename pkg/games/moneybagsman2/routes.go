package moneybagsman2

import (
	"log"
	"strings"

	"github.com/JILI-GAMES/b_backend_games/pkg/common/rng"
	"github.com/JILI-GAMES/b_backend_games/pkg/common/settings"
	"github.com/JILI-GAMES/b_backend_games/pkg/common/telegram"
	"github.com/gofiber/fiber/v2"
)


type RouteGroup struct {
	RNGProd      *rng.Client
	SettingsProd *settings.Client
	RNGTest      *rng.Client
	SettingsTest *settings.Client
	Telegram     *telegram.Client
}


func NewRouteGroup(rngProd *rng.Client, settingsProd *settings.Client, rngTest *rng.Client, settingsTest *settings.Client, telegram *telegram.Client) *RouteGroup {
	return &RouteGroup{
		RNGProd:      rngProd,
		SettingsProd: settingsProd,
		RNGTest:      rngTest,
		SettingsTest: settingsTest,
		Telegram:     telegram,
	}
}


func (rg *RouteGroup) getClientsForRequest(c *fiber.Ctx) (*rng.Client, *settings.Client) {
	origin := c.Get("Origin")
	log.Printf("Origin: %s\n", origin)
	if len(origin) > 0 && (strings.Contains(strings.ToLower(origin), "test")) || origin == "" {
		return rg.RNGTest, rg.SettingsTest
	}
	return rg.RNGProd, rg.SettingsProd
}


func (rg *RouteGroup) Register(app *fiber.App) {
	app.Post("/spin/moneybagsman2", rg.SpinHandler)
	app.Post("/select-free-spin-option/moneybagsman2", rg.SelectFreeSpinOptionHandler)
}

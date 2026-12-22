package onepiece

import "github.com/gofiber/fiber/v2"

// SpinHandler returns a freshly generated reel grid.
func (rg *RouteGroup) SpinHandler(c *fiber.Ctx) error {
	return c.JSON(SpinResponse{Reels: GenerateReels()})
}

package onepiece

import "github.com/gofiber/fiber/v2"


func (rg *RouteGroup) SpinHandler(c *fiber.Ctx) error {
	return c.JSON(SpinResponse{Reels: GenerateReels()})
}

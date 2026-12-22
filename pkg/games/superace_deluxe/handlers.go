package superace_deluxe

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)

func (rg *RouteGroup) SpinHandler(c *fiber.Ctx) error {
	var rowReq RowBasedSpinRequest
	if err := c.BodyParser(&rowReq); err != nil {
		log.Printf("Error parsing row-based request: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  400,
			"message": "Invalid request format",
		})
	}


	if rowReq.BetAmount < 0.5 || (rowReq.Action != "SPIN" && rowReq.Action != "TRANSFORM") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  400,
			"message": "Invalid bet amount or action",
		})
	}

	if rowReq.Game.ID == "" || rowReq.ClientID == "" || rowReq.PlayerID == "" || rowReq.BetID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  400,
			"message": "Invalid game ID, client ID, player ID or bet ID",
		})
	}


	gs := NewGameState(rowReq.BetAmount, rowReq.Game.Mode)
	gs.FreeSpins = rowReq.FreeSpins


	if rowReq.Action == "TRANSFORM" {
		gs.ComboMultiplier = rowReq.ComboMultiplier

		gs.Cards = ConvertToReelBased(rowReq.Cards)
	}


	rngClient, settingsClient := rg.getClientsForRequest(c)


	rtp, err := settingsClient.GetRTP(rowReq.ClientID, rowReq.Game.ID, rowReq.PlayerID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  500,
			"message": "Failed to fetch RTP",
		})
	}

	fmt.Printf("RTP: %v\n", rtp)


	var potentialWins float64
	if rowReq.Action == "SPIN" {
		potentialWins = gs.Spin()
	} else if rowReq.Action == "TRANSFORM" {
		potentialWins = gs.Transform()
	}

	payoutMultiplier := potentialWins / rowReq.BetAmount
	fmt.Printf("Potential wins: %v, Payout multiplier: %v\n", potentialWins, payoutMultiplier)


	ip := c.IP()
	userAgent := c.Get("User-Agent")

	log.Printf("✅IP: %v", ip)
	log.Printf("✅User-Agent: %v", userAgent)


	rngResp, err := rngClient.GetOutcome(rowReq.ClientID, rowReq.Game.ID, rowReq.PlayerID, rowReq.BetID, rtp, payoutMultiplier, rowReq.BetAmount, ip, userAgent, false)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  500,
			"message": "Failed to fetch RNG outcome",
		})
	}

	fmt.Printf("RNG response: {pref_outcome: %s, win_amount: %v, win_prob: %v}\n", rngResp.PrefOutcome, rngResp.WinAmount, rngResp.WinProb)


	gameRNGResp := RNGResponse{
		PrefOutcome: rngResp.PrefOutcome,
		WinAmount:   rngResp.WinAmount,
		WinProb:     rngResp.WinProb,
	}


	gs.ApplyRNGOutcome(gameRNGResp, rowReq.Action)

	maxPayout := rowReq.BetAmount * 10000
	if gs.AmountWon > maxPayout {
		gs.AmountWon = maxPayout
		log.Printf("Max payout reached: %v", maxPayout)
	}


	rowBasedResponse := RowBasedSpinResponse{
		Status:  200,
		Message: "Success",
		Data:    gs.ConvertToRowBased(),
	}


	return c.JSON(rowBasedResponse)
}

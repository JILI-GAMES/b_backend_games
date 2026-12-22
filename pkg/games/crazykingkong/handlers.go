package crazykingkong

import (
	"log"

	"github.com/gofiber/fiber/v2"
)


func (rg *RouteGroup) CrushHandler(c *fiber.Ctx) error {

	var req CrushRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Error parsing request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(CrushResponse{
			Status:  "error",
			Message: "Invalid request body",
		})
	}


	if req.ClientID == "" || req.PlayerID == "" || req.BetID == "" || req.GameID == "" {
		log.Printf("Validation error: ClientID, PlayerID, BetID, GameID must not be empty")
		return c.Status(fiber.StatusBadRequest).JSON(CrushResponse{
			Status:  "error",
			Message: "ClientID, PlayerID, BetID, GameID must not be empty",
		})
	}

	if !ValidateBetAmount(req.BetAmount) {
		log.Printf("Validation error: Invalid bet amount %f", req.BetAmount)
		return c.Status(fiber.StatusBadRequest).JSON(CrushResponse{
			Status:  "error",
			Message: "Invalid bet amount, allowed values are 5,10,50,100",
		})
	}

	if !ValidateBoulderType(req.BoulderType) {
		log.Printf("Validation error: Invalid boulder type %s", req.BoulderType)
		return c.Status(fiber.StatusBadRequest).JSON(CrushResponse{
			Status:  "error",
			Message: "Invalid boulder type, allowed values are gold, blue, red, white",
		})
	}


	rngClient, settingsClient := rg.getClientsForRequest(c)


	rtp, err := settingsClient.GetRTP(req.ClientID, req.GameID, req.PlayerID)
	if err != nil {
		log.Printf("Error retrieving game settings: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(CrushResponse{
			Status:  "error",
			Message: "Failed to retrieve game settings: " + err.Error(),
		})
	}
	log.Printf("Retrieved RTP: %f", rtp)


	multiplier := GenerateBoulderMultiplier(req.BoulderType)
	potentialWin := req.BetAmount * multiplier
	payoutMultiplier := multiplier

	log.Printf("Generated multiplier: %f for boulder type: %s", multiplier, req.BoulderType)
	log.Printf("Potential win: %f", potentialWin)


	ip := c.IP()
	userAgent := c.Get("User-Agent")

	log.Printf("IP: %v", ip)
	log.Printf("User-Agent: %v", userAgent)

	rngResp, err := rngClient.GetOutcome(req.ClientID, req.GameID, req.PlayerID, req.BetID, rtp, payoutMultiplier, req.BetAmount, ip, userAgent, false)
	if err != nil {
		log.Printf("Error retrieving RNG outcome: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(CrushResponse{
			Status:  "error",
			Message: "Failed to retrieve RNG outcome: " + err.Error(),
		})
	}
	log.Printf("RNG outcome: %s", rngResp.PrefOutcome)


	var boulderBroken bool
	var winAmount float64
	var responseMessage string
	var bonusTriggered bool
	var availableStones []Stone

	if rngResp.PrefOutcome == "win" {

		boulderBroken = true
		winAmount = potentialWin
		responseMessage = "Boulder crushed! Choose next boulder."


		bonusTriggered = ShouldTriggerBonus()
		if bonusTriggered {
			availableStones = GenerateAvailableStones()
			responseMessage = "Boulder crushed! Bonus game triggered - choose a stone!"
			log.Printf("Bonus game triggered! Available stones: %v", availableStones)
		}

		log.Printf("Boulder broken! Multiplier: %f, Win amount: %f", multiplier, winAmount)
	} else {

		boulderBroken = false
		multiplier = 0
		winAmount = 0
		responseMessage = "Boulder didn't break, try again!"
		bonusTriggered = false
		availableStones = nil

		log.Printf("Boulder didn't break - no win")
	}


	response := CrushResponse{
		Status:          "success",
		Message:         responseMessage,
		BoulderType:     string(req.BoulderType),
		BoulderBroken:   boulderBroken,
		Multiplier:      multiplier,
		WinAmount:       winAmount,
		BonusTriggered:  bonusTriggered,
		AvailableStones: availableStones,
	}

	return c.JSON(response)
}


func (rg *RouteGroup) BonusGameHandler(c *fiber.Ctx) error {

	var req BonusGameRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Error parsing request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(BonusGameResponse{
			Status:  "error",
			Message: "Invalid request body",
		})
	}


	if req.ClientID == "" || req.PlayerID == "" || req.BetID == "" || req.GameID == "" {
		log.Printf("Validation error: ClientID, PlayerID, BetID, GameID must not be empty")
		return c.Status(fiber.StatusBadRequest).JSON(BonusGameResponse{
			Status:  "error",
			Message: "ClientID, PlayerID, BetID, GameID must not be empty",
		})
	}

	if !ValidateBetAmount(req.BetAmount) {
		log.Printf("Validation error: Invalid bet amount %f", req.BetAmount)
		return c.Status(fiber.StatusBadRequest).JSON(BonusGameResponse{
			Status:  "error",
			Message: "Invalid bet amount, allowed values are 5,10,50,100",
		})
	}

	if !ValidateStoneType(req.StoneType) {
		log.Printf("Validation error: Invalid stone type %s", req.StoneType)
		return c.Status(fiber.StatusBadRequest).JSON(BonusGameResponse{
			Status:  "error",
			Message: "Invalid stone type, allowed values are gold, silver, bronze",
		})
	}


	rngClient, settingsClient := rg.getClientsForRequest(c)


	rtp, err := settingsClient.GetRTP(req.ClientID, req.GameID, req.PlayerID)
	if err != nil {
		log.Printf("Error retrieving game settings: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(BonusGameResponse{
			Status:  "error",
			Message: "Failed to retrieve game settings: " + err.Error(),
		})
	}


	multiplier := GenerateStoneMultiplier(req.StoneType)
	potentialWin := req.BetAmount * multiplier
	payoutMultiplier := multiplier

	log.Printf("Generated stone multiplier: %f for stone type: %s", multiplier, req.StoneType)
	log.Printf("Potential bonus win: %f", potentialWin)


	ip := c.IP()
	userAgent := c.Get("User-Agent")

	rngResp, err := rngClient.GetOutcome(req.ClientID, req.GameID, req.PlayerID, req.BetID, rtp, payoutMultiplier, req.BetAmount, ip, userAgent, false)
	if err != nil {
		log.Printf("Error retrieving RNG outcome: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(BonusGameResponse{
			Status:  "error",
			Message: "Failed to retrieve RNG outcome: " + err.Error(),
		})
	}

	log.Printf("RNG outcome: %+v", rngResp)


	winAmount := potentialWin
	if rngResp.PrefOutcome == "loss" {

		multiplierRange := StoneMultipliers[req.StoneType]
		multiplier = multiplierRange.Min
		winAmount = req.BetAmount * multiplier
		log.Printf("Bonus game loss - reduced to minimum multiplier: %f", multiplier)
	} else {
		log.Printf("Bonus game win - full multiplier: %f", multiplier)

	}


	response := BonusGameResponse{
		Status:     "success",
		Message:    "Bonus stone revealed!",
		StoneType:  string(req.StoneType),
		Multiplier: multiplier,
		WinAmount:  winAmount,
	}

	return c.JSON(response)
}

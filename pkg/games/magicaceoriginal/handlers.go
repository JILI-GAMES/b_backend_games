package magicaceoriginal

import (
	"fmt"
	"log"
	"math/rand"


	"time"

	"github.com/gofiber/fiber/v2"
)


func (rg *RouteGroup) SpinHandler(c *fiber.Ctx) error {
	rngClient, settingsClient := rg.getClientsForRequest(c)

	var req SpinRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID, req.GameState.Bet.Amount); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	if req.GameState.GameMode == "" {
		req.GameState.GameMode = "base"
	}


	req.GameState.JokerCards = []JokerCard{}


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	req.GameState.Bet.Multiplier = BetAmountToMultiplier[req.GameState.Bet.Amount]
	reels, specialSymbols := GenerateReelsWithWin(req.GameState.JokerCards, r)


	req.GameState.CascadeCount = 0


	req.GameState.BoomingMultiplier = GetBoomingMultiplier(
		1,
		req.GameState.GameMode,
		req.GameState.BaseGameCollector,
		req.GameState.FreeSpinsCollector,
	)


	totalWinnings, winDetails := CalculateWins(reels, req.GameState.Bet.Multiplier, req.GameState.BoomingMultiplier, req.GameState.JokerCards)

	if len(winDetails) > 0 {
		req.GameState.CascadeCount = 1
	}


	rtp, err := settingsClient.GetRTP(req.ClientID, req.GameID, req.PlayerID)
	if err != nil {
		log.Printf("Failed to get RTP: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve game settings",
		})
	}


	payoutMultiplier := totalWinnings / req.GameState.Bet.Amount


	ip := c.IP()
	userAgent := c.Get("User-Agent")

	log.Printf("✅IP: %v", ip)
	log.Printf("✅User-Agent: %v", userAgent)

	rngResp, err := rngClient.GetOutcome(req.ClientID, req.GameID, req.PlayerID, req.BetID, rtp, payoutMultiplier, req.GameState.Bet.Amount, ip, userAgent, false)
	if err != nil {
		log.Printf("Failed to call RNG API: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to determine outcome",
		})
	}


	if rngResp.PrefOutcome == "loss" {
		log.Printf("RNG determined a loss outcome")
		reels, specialSymbols = GenerateLossReels(req.GameState.JokerCards, r)
		totalWinnings = 0
		winDetails = nil
		req.GameState.CascadeCount = 0

	}

	req.GameState.Reels = reels
	req.GameState.SpecialSymbols = specialSymbols
	req.GameState.TotalWin = totalWinnings
	req.GameState.LastWinDetails = winDetails
	req.GameState.Cascading = len(winDetails) > 0


	hasWins := len(winDetails) > 0
	log.Printf("✅Has wins: %v", hasWins)
	log.Printf("✅Game mode: %v", req.GameState.GameMode)
	if hasWins && req.GameState.GameMode == "base" {
		UpdateBaseGameCollectorRounds(&req.GameState.BaseGameCollector, true)
	}


	req.GameState.TargetCount, req.GameState.SpecialSymbols.TargetSymbols = CountTargets(reels)


	if req.GameState.GameMode == "base" && req.GameState.TargetCount >= 3 {
		log.Printf("Free Spins triggered: %d target(s)", req.GameState.TargetCount)
		req.GameState.GameMode = "freeSpins"
		req.GameState.FreeSpins.Remaining = 10
		req.GameState.FreeSpins.TotalAwarded = 10
		req.GameState.FreeSpins.Retriggers = 0

	}


	if req.GameState.GameMode == "freeSpins" {
		req.GameState.FreeSpins.Remaining--
		if req.GameState.FreeSpins.Remaining <= 0 {
			log.Printf("Free Spins ended")
			req.GameState.GameMode = "base"
			req.GameState.FreeSpins = struct {
				Remaining    int `json:"remaining"`
				TotalAwarded int `json:"totalAwarded"`
				Retriggers   int `json:"retriggers"`
			}{0, 0, 0}

			ResetFreeSpinsCollector(&req.GameState.FreeSpinsCollector)
		}
	}


	var totalCost float64
	if req.GameState.GameMode == "freeSpins" {
		totalCost = 0
	} else {
		totalCost = req.GameState.Bet.Amount
		if req.GameState.Bet.ExtraBetEnabled {
			totalCost *= 1.5
		}
	}

	log.Printf("Spin completed: totalWin=%v, cascading=%v, gameMode=%s, totalCost=%v", totalWinnings, req.GameState.Cascading, req.GameState.GameMode, totalCost)

	return c.JSON(SpinResponse{
		Status:     "success",
		Message:    "",
		GameState:  req.GameState,
		WinDetails: winDetails,
		TotalCost:  totalCost,
	})
}


func (rg *RouteGroup) CascadeHandler(c *fiber.Ctx) error {
	rngClient, settingsClient := rg.getClientsForRequest(c)

	var req CascadeRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID, req.GameState.Bet.Amount); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	if len(req.GameState.Reels) != Reels || len(req.GameState.Reels[0]) != Rows {
		log.Printf("Invalid reels dimensions")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid reels",
		})
	}


	req.GameState.CascadeCount++


	req.GameState.BoomingMultiplier = GetBoomingMultiplier(
		req.GameState.CascadeCount,
		req.GameState.GameMode,
		req.GameState.BaseGameCollector,
		req.GameState.FreeSpinsCollector,
	)

	log.Printf("Updated Booming Multiplier: %d (Cascade %d)", req.GameState.BoomingMultiplier, req.GameState.CascadeCount)


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	hasGoldenCards := false
	for _, win := range req.GameState.LastWinDetails {
		if len(win.GoldenCards) > 0 {
			hasGoldenCards = true
			break
		}
	}


	newlyCreatedJokerPositions := make(map[Position]bool)
	if hasGoldenCards {

		for _, win := range req.GameState.LastWinDetails {
			for _, goldenPos := range win.GoldenCards {
				newlyCreatedJokerPositions[goldenPos] = true
			}
		}
	}


	if hasGoldenCards {
		log.Printf("Processing golden cards: Transforming golden cards to jokers")
		newJokerCards := TransformGoldenCards(req.GameState.Reels, req.GameState.LastWinDetails, r)


		req.GameState.JokerCards = append(req.GameState.JokerCards, newJokerCards...)
		req.GameState.SpecialSymbols.JokerCards = req.GameState.JokerCards

		log.Printf("Transformed %d Golden Cards into Joker Cards", len(newJokerCards))


		for _, joker := range newJokerCards {
			req.GameState.Reels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)
			log.Printf("Set position %d,%d to 'wild' for new joker", joker.Position.Reel, joker.Position.Row)
		}

		log.Printf("✅New joker cards: %v", newJokerCards)


		superJokerCount := CountSuperJokers(newJokerCards)
		log.Printf("✅Super Jokers count: %d", superJokerCount)
		if superJokerCount > 0 {
			if req.GameState.GameMode == "base" {
				UpdateBaseGameCollector(&req.GameState.BaseGameCollector, superJokerCount)
			} else if req.GameState.GameMode == "freeSpins" {
				UpdateFreeSpinsCollector(&req.GameState.FreeSpinsCollector, superJokerCount, req.GameState.Bet.ExtraBetEnabled)
			}
		}
	}


	winningPositions := make(map[Position]bool)
	seenPositions := make(map[Position]bool)
	for _, win := range req.GameState.LastWinDetails {
		for i, pos := range win.Payline {
			if !seenPositions[pos] {
				log.Printf("Symbol to replace: %s at position %d,%d", win.Symbols[i], pos.Reel, pos.Row)
				winningPositions[pos] = true
				seenPositions[pos] = true
			}
		}
	}

	log.Printf("Winning positions before generation: %v", winningPositions)


	newReels, specialSymbols, remainingJokers := GenerateReelsForCascade(
		req.GameState.Reels,
		winningPositions,
		req.GameState.JokerCards,
		req.GameState.LastWinDetails,
		newlyCreatedJokerPositions,
		r,
	)

	log.Printf("New reels after generation: %v", newReels)
	log.Printf("Remaining jokers after generation: %v", remainingJokers)


	payout, winDetails := CalculateWins(newReels, req.GameState.Bet.Multiplier, req.GameState.BoomingMultiplier, remainingJokers)

	log.Printf("Calculated payout: %v, winDetails: %v", payout, winDetails)


	rtp, err := settingsClient.GetRTP(req.ClientID, req.GameID, req.PlayerID)
	if err != nil {
		log.Printf("Failed to get RTP: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve game settings",
		})
	}


	payoutMultiplier := payout / req.GameState.Bet.Amount

	ip := c.IP()
	userAgent := c.Get("User-Agent")

	log.Printf("✅IP: %v", ip)
	log.Printf("✅User-Agent: %v", userAgent)
	rngResp, err := rngClient.GetOutcome(req.ClientID, req.GameID, req.PlayerID, req.BetID, rtp, payoutMultiplier, req.GameState.Bet.Amount, ip, userAgent, false)
	if err != nil {
		log.Printf("Failed to call RNG API: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to determine outcome",
		})
	}


	if rngResp.PrefOutcome == "loss" {
		log.Printf("RNG determined a loss outcome")
		newReels, specialSymbols, remainingJokers = GenerateLossForCascade(
			req.GameState.Reels,
			winningPositions,
			req.GameState.JokerCards,
			req.GameState.LastWinDetails,
			newlyCreatedJokerPositions,
			r,
		)
		payout = 0
		winDetails = nil
		log.Printf("Loss reels: %v", newReels)
		log.Printf("Loss remaining jokers: %v", remainingJokers)
	}


	req.GameState.Reels = newReels
	req.GameState.JokerCards = remainingJokers
	specialSymbols.JokerCards = remainingJokers
	req.GameState.SpecialSymbols = specialSymbols
	req.GameState.TotalWin = payout
	req.GameState.LastWinDetails = winDetails
	req.GameState.Cascading = len(winDetails) > 0


	req.GameState.TargetCount, req.GameState.SpecialSymbols.TargetSymbols = CountTargets(newReels)


	if req.GameState.GameMode == "base" && req.GameState.TargetCount >= 3 {
		log.Printf("Free Spins triggered during cascade: %d target(s)", req.GameState.TargetCount)
		req.GameState.GameMode = "freeSpins"
		req.GameState.FreeSpins.Remaining = 10
		req.GameState.FreeSpins.TotalAwarded = 10
		req.GameState.FreeSpins.Retriggers = 0
	}


	if req.GameState.GameMode == "freeSpins" && req.GameState.TargetCount >= 3 {
		additionalSpins := 5
		req.GameState.FreeSpins.Remaining += additionalSpins
		req.GameState.FreeSpins.TotalAwarded += additionalSpins
		req.GameState.FreeSpins.Retriggers++
		log.Printf("Free Spins retriggered in cascade: %d target(s), %d additional spins", req.GameState.TargetCount, additionalSpins)
	}

	log.Printf("Cascade completed: totalWin=%v, cascading=%v, gameMode=%s",
		req.GameState.TotalWin, req.GameState.Cascading, req.GameState.GameMode)

	return c.JSON(CascadeResponse{
		Status:     "success",
		Message:    "",
		GameState:  req.GameState,
		WinDetails: winDetails,
		TotalCost:  0,
	})
}


func (rg *RouteGroup) FeatureBuyHandler(c *fiber.Ctx) error {
	var req FeatureBuyRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID, req.GameState.Bet.Amount); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	if req.GameState.JokerCards == nil {
		req.GameState.JokerCards = []JokerCard{}
	}
	if req.GameState.SpecialSymbols.GoldenCards == nil {
		req.GameState.SpecialSymbols.GoldenCards = []Position{}
	}
	if req.GameState.SpecialSymbols.JokerCards == nil {
		req.GameState.SpecialSymbols.JokerCards = []JokerCard{}
	}
	if req.GameState.SpecialSymbols.TargetSymbols == nil {
		req.GameState.SpecialSymbols.TargetSymbols = []Position{}
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID, req.GameState.Bet.Amount); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	totalBet := float64(MinBet) * float64(req.GameState.Bet.Multiplier) * Denomination
	cost := 50.0 * totalBet


	targetCount := 0
	var specialSymbols SpecialSymbols
	for {
		req.GameState.Reels, specialSymbols = GenerateReelsWithWin(req.GameState.JokerCards, r)
		targetCount, specialSymbols.TargetSymbols = CountTargets(req.GameState.Reels)
		if targetCount >= 3 {
			break
		}
	}


	req.GameState.GameMode = "freeSpins"
	req.GameState.FreeSpins.Remaining = 10
	req.GameState.FreeSpins.TotalAwarded = 10
	req.GameState.FreeSpins.Retriggers = 0


	req.GameState.TargetCount = targetCount

	req.GameState.SpecialSymbols = specialSymbols
	req.GameState.TotalWin = 0
	req.GameState.Cascading = false
	req.GameState.LastWinDetails = []WinDetail{}

	log.Printf("Feature Buy completed: cost=%.2f", cost)

	return c.JSON(FeatureBuyResponse{
		Status:     "success",
		Message:    fmt.Sprintf("Feature Buy successful, cost: %.2f", cost),
		GameState:  req.GameState,
		WinDetails: req.GameState.LastWinDetails,
		TotalCost:  cost,
	})
}


func validateRequest(clientID, gameID, playerID, betID string, betAmount float64) error {
	if clientID == "" {
		return fmt.Errorf("client_id is required")
	}
	if gameID == "" {
		return fmt.Errorf("game_id is required")
	}
	if playerID == "" {
		return fmt.Errorf("player_id is required")
	}
	if betID == "" {
		return fmt.Errorf("bet_id is required")
	}
	if !isValidBetAmount(betAmount) {
		return fmt.Errorf("invalid bet amount, allowed values are 10,15,20,250")
	}
	return nil
}


func isValidBetAmount(amount float64) bool {
	validAmounts := []float64{10,15,20,250}
	for _, valid := range validAmounts {
		if amount == valid {
			return true
		}
	}
	return false
}

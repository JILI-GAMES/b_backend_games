package magicace

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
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


	if req.GameState.JokerCards != nil && len(req.GameState.JokerCards) > 0 {
		var retainedJokers []JokerCard

		for _, joker := range req.GameState.JokerCards {
			log.Printf("Start of spin - processing existing joker: %s at %d,%d with %d remaining rounds",
				joker.Mode, joker.Position.Reel, joker.Position.Row, joker.RemainingRounds)


			if joker.Mode == ModeSuperJoker && joker.RemainingRounds == 1 {
				log.Printf("Removing Super Joker at %d,%d with counter 1 at start of new spin",
					joker.Position.Reel, joker.Position.Row)
				continue
			}


			if joker.Mode == ModeSuperJoker {
				retainedJokers = append(retainedJokers, joker)
			} else {
				log.Printf("Unexpected %s Joker at start of spin - should have been removed earlier",
					joker.Mode)

			}
		}


		req.GameState.JokerCards = retainedJokers
		if req.GameState.SpecialSymbols.JokerCards == nil {
			req.GameState.SpecialSymbols.JokerCards = []JokerCard{}
		}
		req.GameState.SpecialSymbols.JokerCards = retainedJokers

		log.Printf("Start of spin - retained %d jokers from previous spin", len(retainedJokers))
	}


	if req.GameState.GameMode == "" {
		req.GameState.GameMode = "base"
	}
	if req.GameState.BoomingMultiplier == 0 {
		req.GameState.BoomingMultiplier = 1
		if req.GameState.GameMode == "freeSpins" {
			if req.GameState.Bet.ExtraBetEnabled {
				req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpinsExtraBet[0]
			} else {
				req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpins[0]
			}
		}
	}


	if !req.GameState.Bet.ExtraBetEnabled && req.GameState.GameMode == "base" {
		req.GameState.BoomingMultiplier = BoomingMultipliers[0]
	}


	if !req.GameState.Bet.ExtraBetEnabled && req.GameState.GameMode == "freeSpins" {
		req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpins[0]
	}

	log.Printf("##_____________##Game Mode: %s, Booming Multiplier: %d", req.GameState.GameMode, req.GameState.BoomingMultiplier)


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	req.GameState.Bet.Multiplier = BetAmountToMultiplier[req.GameState.Bet.Amount]
	reels, specialSymbols := GenerateReelsWithWin(req.GameState.JokerCards, r)


	totalWinnings, winDetails := CalculateWins(reels, req.GameState.Bet.Multiplier, req.GameState.BoomingMultiplier, req.GameState.JokerCards)


	req.GameState.CascadeCount = 0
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
	log.Printf("RTP retrieved: %v", rtp)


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
	log.Printf("RNG response: %v", rngResp)


	if rngResp.PrefOutcome == "loss" {
		log.Printf("RNG determined a loss outcome")


		if req.GameState.JokerCards == nil {
			req.GameState.JokerCards = []JokerCard{}
		}

		reels, specialSymbols = GenerateLossReels(req.GameState.JokerCards, r)


		specialSymbols.JokerCards = req.GameState.JokerCards

		totalWinnings = 0
		winDetails = nil
	}

	req.GameState.Reels = reels
	req.GameState.SpecialSymbols = specialSymbols
	req.GameState.TotalWin = totalWinnings
	req.GameState.LastWinDetails = winDetails
	req.GameState.Cascading = len(winDetails) > 0


	req.GameState.ScatterCount, req.GameState.SpecialSymbols.TargetSymbols = CountScatters(reels)
	if req.GameState.GameMode == "base" && req.GameState.ScatterCount >= 3 {
		log.Printf("Free Spins triggered: %d scatter(s)", req.GameState.ScatterCount)
		req.GameState.GameMode = "freeSpins"
		req.GameState.FreeSpins.ScattersTriggered = req.GameState.ScatterCount
		if req.GameState.ScatterCount == 3 {
			req.GameState.FreeSpins.Remaining = 10
			req.GameState.FreeSpins.TotalAwarded = 10
		} else if req.GameState.ScatterCount == 4 {
			req.GameState.FreeSpins.Remaining = 12
			req.GameState.FreeSpins.TotalAwarded = 12
		} else {
			req.GameState.FreeSpins.Remaining = 15
			req.GameState.FreeSpins.TotalAwarded = 15
		}
		if req.GameState.Bet.ExtraBetEnabled {
			req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpinsExtraBet[0]
		} else {
			req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpins[0]
		}
	} else if req.GameState.GameMode == "freeSpins" && req.GameState.ScatterCount >= 3 {
		additionalSpins := 0
		if req.GameState.ScatterCount == 3 {
			additionalSpins = 5
		} else if req.GameState.ScatterCount == 4 {
			additionalSpins = 8
		} else {
			additionalSpins = 10
		}
		req.GameState.FreeSpins.Remaining += additionalSpins
		req.GameState.FreeSpins.TotalAwarded += additionalSpins
		req.GameState.FreeSpins.ScattersTriggered = req.GameState.ScatterCount
		log.Printf("Free Spins retriggered: %d scatter(s), %d additional spins, total %d spins", req.GameState.ScatterCount, additionalSpins, req.GameState.FreeSpins.TotalAwarded)
	}


	if req.GameState.GameMode == "freeSpins" {
		req.GameState.FreeSpins.Remaining--
		if req.GameState.FreeSpins.Remaining <= 0 {
			log.Printf("Free Spins ended")
			req.GameState.GameMode = "base"
			req.GameState.FreeSpins = struct {
				Remaining         int `json:"remaining"`
				TotalAwarded      int `json:"totalAwarded"`
				ScattersTriggered int `json:"scattersTriggered"`
			}{0, 0, 0}
			req.GameState.BoomingMultiplier = 1
		}
	}


	var updatedJokerCards []JokerCard
	for _, joker := range req.GameState.JokerCards {
		wasInWin := false
		for _, win := range winDetails {
			for _, pos := range win.Payline {
				if pos.Reel == joker.Position.Reel && pos.Row == joker.Position.Row {
					wasInWin = true
					break
				}
			}
			if wasInWin {
				break
			}
		}

		log.Printf("Processing joker %s at %d,%d with %d remaining rounds - was in win: %v",
			joker.Mode, joker.Position.Reel, joker.Position.Row, joker.RemainingRounds, wasInWin)


		if wasInWin {
			log.Printf("Joker was in win - removing")


			if joker.Mode == ModeSuperJoker {
				log.Printf("Super Joker was in win - counter decreased before removal")
			}
			continue
		} else {

			if joker.Mode == ModeSuperJoker {

				joker.RemainingRounds--
				log.Printf("Super Joker was not in win - counter decreased to %d", joker.RemainingRounds)


				if joker.RemainingRounds > 0 {
					updatedJokerCards = append(updatedJokerCards, joker)
					log.Printf("Super Joker retained with counter %d", joker.RemainingRounds)
				} else {
					log.Printf("Super Joker counter reached 0 - removing")
				}
			} else {

				log.Printf("%s Joker was not in win but doesn't persist - removing", joker.Mode)


				randomSymbol := WeightedRandomSymbol(r)
				for randomSymbol == SymbolWild || randomSymbol == SymbolScatter ||
					strings.HasPrefix(string(randomSymbol), "golden_") {
					randomSymbol = WeightedRandomSymbol(r)
				}
				req.GameState.Reels[joker.Position.Reel][joker.Position.Row] = string(randomSymbol)
				log.Printf("Replaced %s Joker at %d,%d with random symbol %s",
					joker.Mode, joker.Position.Reel, joker.Position.Row, randomSymbol)
			}
		}
	}

	req.GameState.JokerCards = updatedJokerCards
	req.GameState.SpecialSymbols.JokerCards = updatedJokerCards
	log.Printf("Updated Joker Cards: %d", len(req.GameState.JokerCards))


	for _, win := range winDetails {
		for _, pos := range win.Payline {

			found := false
			for _, joker := range updatedJokerCards {
				if joker.Position.Reel == pos.Reel && joker.Position.Row == pos.Row {
					found = true
					break
				}
			}
			if !found && req.GameState.Reels[pos.Reel][pos.Row] == string(SymbolWild) {

				randomSymbol := WeightedRandomSymbol(rand.New(rand.NewSource(time.Now().UnixNano())))

				for randomSymbol == SymbolWild || randomSymbol == SymbolScatter || strings.HasPrefix(string(randomSymbol), "golden_") {
					randomSymbol = WeightedRandomSymbol(rand.New(rand.NewSource(time.Now().UnixNano())))
				}
				req.GameState.Reels[pos.Reel][pos.Row] = string(randomSymbol)
				log.Printf("PATCH: Replaced wild at %d,%d after joker removal with random symbol %s", pos.Reel, pos.Row, randomSymbol)
			}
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


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			if req.GameState.Reels[reel][row] == string(SymbolWild) {

				found := false
				if req.GameState.JokerCards != nil {
					for _, joker := range req.GameState.JokerCards {
						if joker.Position.Reel == reel && joker.Position.Row == row {
							found = true
							break
						}
					}
				}


				if !found {
					log.Printf("WARNING: Found wild symbol at %d,%d without a corresponding joker card - adding one", reel, row)


					newJoker := JokerCard{
						Position: Position{
							Reel: reel,
							Row:  row,
						},
						Mode:            ModeSmallJoker,
						RemainingRounds: 1,
					}


					if req.GameState.JokerCards == nil {
						req.GameState.JokerCards = []JokerCard{}
					}
					if req.GameState.SpecialSymbols.JokerCards == nil {
						req.GameState.SpecialSymbols.JokerCards = []JokerCard{}
					}


					req.GameState.JokerCards = append(req.GameState.JokerCards, newJoker)
					req.GameState.SpecialSymbols.JokerCards = req.GameState.JokerCards
				}
			}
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


	var boomingMultipliers []int
	var step int
	if req.GameState.GameMode == "freeSpins" {
		if req.GameState.Bet.ExtraBetEnabled {
			boomingMultipliers = BoomingMultipliersFreeSpinsExtraBet
			step = 2
		} else {
			boomingMultipliers = BoomingMultipliersFreeSpins
			step = 2
		}
	} else {
		if req.GameState.Bet.ExtraBetEnabled {
			boomingMultipliers = BoomingMultipliersExtraBet
			step = 1
		} else {
			boomingMultipliers = BoomingMultipliers
			step = 1
		}
	}

	index := req.GameState.CascadeCount - 1
	if index < len(boomingMultipliers) {
		req.GameState.BoomingMultiplier = boomingMultipliers[index]
	} else {
		lastMultiplier := boomingMultipliers[len(boomingMultipliers)-1]
		req.GameState.BoomingMultiplier = lastMultiplier + (index-len(boomingMultipliers)+1)*step
	}
	log.Printf("Updated Booming Multiplier: %d (Cascade %d)", req.GameState.BoomingMultiplier, req.GameState.CascadeCount)


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	hasExistingJokers := req.GameState.JokerCards != nil && len(req.GameState.JokerCards) > 0
	log.Printf("Request contains %d existing jokers", len(req.GameState.JokerCards))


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


	hasGoldenCards := false
	for _, win := range req.GameState.LastWinDetails {
		if len(win.GoldenCards) > 0 {
			hasGoldenCards = true
			break
		}
	}

	log.Printf("$$$$$$$$$$$ hasGoldenCards: %v", hasGoldenCards)


	if hasGoldenCards {
		log.Printf("Processing golden cards: Transforming golden cards to jokers")

		log.Printf("Transforming Golden Cards from last win details")
		newJokerCards := TransformGoldenCards(req.GameState.Reels, req.GameState.LastWinDetails, req.GameState.JokerCards, r)

		log.Printf("<--------> newJokerCards: %v", newJokerCards)

		for _, joker := range newJokerCards {
			log.Printf("New joker created: mode=%s, position=%d,%d, rounds=%d",
				joker.Mode, joker.Position.Reel, joker.Position.Row, joker.RemainingRounds)

			delete(winningPositions, joker.Position)
			log.Printf("Removed position %d,%d from winningPositions to preserve new joker",
				joker.Position.Reel, joker.Position.Row)
		}


		if req.GameState.JokerCards == nil {
			req.GameState.JokerCards = []JokerCard{}
		}


		req.GameState.JokerCards = append(req.GameState.JokerCards, newJokerCards...)


		if req.GameState.SpecialSymbols.JokerCards == nil {
			req.GameState.SpecialSymbols.JokerCards = []JokerCard{}
		}
		req.GameState.SpecialSymbols.JokerCards = req.GameState.JokerCards

		log.Printf("Transformed %d Golden Cards into Joker Cards. Total jokers now: %d",
			len(newJokerCards), len(req.GameState.JokerCards))
	}


	if hasExistingJokers {
		log.Printf("Processing existing jokers")


		jokersInWins := make(map[Position]bool)
		for pos := range winningPositions {
			for _, joker := range req.GameState.JokerCards {
				if joker.Position.Reel == pos.Reel && joker.Position.Row == pos.Row {
					jokersInWins[joker.Position] = true
					log.Printf("Joker at position %d,%d is in a win", pos.Reel, pos.Row)
				}
			}
		}


		var updatedJokerCards []JokerCard
		for _, joker := range req.GameState.JokerCards {
			wasInWin := jokersInWins[joker.Position]
			log.Printf("Processing existing joker %s at %d,%d with %d remaining rounds - was in win: %v",
				joker.Mode, joker.Position.Reel, joker.Position.Row, joker.RemainingRounds, wasInWin)

			if wasInWin {

				if joker.Mode == ModeSuperJoker {

					joker.RemainingRounds--
					log.Printf("Super Joker in win - counter decreased to %d", joker.RemainingRounds)

					if joker.RemainingRounds > 0 {

						updatedJokerCards = append(updatedJokerCards, joker)
						log.Printf("Super Joker retained with counter %d", joker.RemainingRounds)
					} else {

						log.Printf("Super Joker counter reached 0 - removing")

					}
				} else {

					log.Printf("%s Joker in win - will be removed", joker.Mode)

				}
			} else {

				if joker.Mode == ModeSuperJoker {

					updatedJokerCards = append(updatedJokerCards, joker)
					log.Printf("Super Joker not in win - retained with counter %d", joker.RemainingRounds)


					delete(winningPositions, joker.Position)
				} else {

					log.Printf("%s Joker not in win but doesn't persist - removing", joker.Mode)


					req.GameState.Reels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)

					updatedJokerCards = append(updatedJokerCards, joker)

					log.Printf("'''''''''''''''''''''''''''updatedJokerCards: %v", updatedJokerCards)


				}
			}
		}


		req.GameState.JokerCards = updatedJokerCards
		if req.GameState.SpecialSymbols.JokerCards == nil {
			req.GameState.SpecialSymbols.JokerCards = []JokerCard{}
		}
		req.GameState.SpecialSymbols.JokerCards = updatedJokerCards
	}

	log.Printf("winningPositions: %v", winningPositions)

	newReels, specialSymbols := GenerateReelsForCascade(req.GameState.Reels, winningPositions, req.GameState.JokerCards, r)

	log.Printf("@@@@@@@@@@@@@@@@@@@@@@@@@newReels: %v", newReels)


	payout, winDetails := CalculateWins(newReels, req.GameState.Bet.Multiplier, req.GameState.BoomingMultiplier, req.GameState.JokerCards)

	log.Printf("TOTAL PAYOUT: %v", payout)
	log.Printf("WIN DETAILS: %v", winDetails)


	rtp, err := settingsClient.GetRTP(req.ClientID, req.GameID, req.PlayerID)
	if err != nil {
		log.Printf("Failed to get RTP: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve game settings",
		})
	}
	log.Printf("RTP retrieved: %v", rtp)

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
	log.Printf("RNG response: %v", rngResp)


	if rngResp.PrefOutcome == "loss" {
		log.Printf("RNG determined a loss outcome")


		hasSuperJokers := false
		for _, joker := range req.GameState.JokerCards {
			if joker.Mode == ModeSuperJoker {
				hasSuperJokers = true
				break
			}
		}


		lossMakingPositions := make(map[Position]bool)


		for pos := range winningPositions {

			isJoker := false
			for _, joker := range req.GameState.JokerCards {
				if joker.Position.Reel == pos.Reel && joker.Position.Row == pos.Row {
					isJoker = true
					break
				}
			}

			if !isJoker && newReels[pos.Reel][pos.Row] != string(SymbolScatter) &&
				!strings.HasPrefix(newReels[pos.Reel][pos.Row], "golden_") {
				lossMakingPositions[pos] = true
			}
		}


		log.Printf("############Loss making positions: %v", lossMakingPositions)

		log.Printf("*************NEW REELS BEFORE FORCING LOSS: %v", newReels)

		lossReels, lossSpecialSymbols, winOverride := GenerateLossForCascadePreservingJokers(
			newReels, lossMakingPositions, req.GameState.JokerCards, r)

		if winOverride {

			log.Printf("RNG OVERRIDE: RNG requested loss but jokers make it impossible, accepting win")


			actualPayout, actualWinDetails := CalculateWins(
				newReels,
				req.GameState.Bet.Multiplier,
				req.GameState.BoomingMultiplier,
				req.GameState.JokerCards,
			)


			req.GameState.Reels = newReels
			specialSymbols.JokerCards = req.GameState.JokerCards
			req.GameState.SpecialSymbols = specialSymbols
			req.GameState.TotalWin = actualPayout
			req.GameState.LastWinDetails = actualWinDetails
			req.GameState.Cascading = actualPayout > 0

			log.Printf("WIN OVERRIDE RESULT: Payout=%.2f, Cascading=%t", actualPayout, req.GameState.Cascading)


			scatterPositions := make([]Position, 0)
			for reel := 0; reel < Reels; reel++ {
				for row := 0; row < Rows; row++ {
					if req.GameState.Reels[reel][row] == string(SymbolScatter) {
						scatterPositions = append(scatterPositions, Position{Reel: reel, Row: row})
					}
				}
			}
			req.GameState.SpecialSymbols.TargetSymbols = scatterPositions
			req.GameState.ScatterCount = len(scatterPositions)


			if req.GameState.GameMode == "base" && req.GameState.ScatterCount >= 3 {
				log.Printf("Free Spins triggered during win override: %d scatter(s)", req.GameState.ScatterCount)
				req.GameState.GameMode = "freeSpins"
				req.GameState.FreeSpins.ScattersTriggered = req.GameState.ScatterCount
				if req.GameState.ScatterCount == 3 {
					req.GameState.FreeSpins.Remaining = 10
					req.GameState.FreeSpins.TotalAwarded = 10
				} else if req.GameState.ScatterCount == 4 {
					req.GameState.FreeSpins.Remaining = 12
					req.GameState.FreeSpins.TotalAwarded = 12
				} else {
					req.GameState.FreeSpins.Remaining = 15
					req.GameState.FreeSpins.TotalAwarded = 15
				}
				if req.GameState.Bet.ExtraBetEnabled {
					req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpinsExtraBet[0]
				} else {
					req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpins[0]
				}
			}


			for reel := 0; reel < Reels; reel++ {
				for row := 0; row < Rows; row++ {
					if req.GameState.Reels[reel][row] == string(SymbolWild) {
						found := false
						for _, joker := range req.GameState.JokerCards {
							if joker.Position.Reel == reel && joker.Position.Row == row {
								found = true
								break
							}
						}
						if !found {
							log.Printf("WARNING: Found wild symbol at %d,%d without joker card in win override - adding one", reel, row)
							newJoker := JokerCard{
								Position:        Position{Reel: reel, Row: row},
								Mode:            ModeSmallJoker,
								RemainingRounds: 1,
							}
							req.GameState.JokerCards = append(req.GameState.JokerCards, newJoker)
							req.GameState.SpecialSymbols.JokerCards = req.GameState.JokerCards
						}
					}
				}
			}

			return c.JSON(CascadeResponse{
				Status:                    "success",
				Message:                   "",
				GameState:                 req.GameState,
				WinDetails:                actualWinDetails,
				TotalCost:                 0,
				NeedsSuperJokerProcessing: false,
			})
		} else {

			log.Printf("**************NEW REELS AFTER FORCING LOSS: %v", lossReels)


			lossSpecialSymbols.JokerCards = req.GameState.JokerCards
			req.GameState.Reels = lossReels
			req.GameState.SpecialSymbols = lossSpecialSymbols
			req.GameState.TotalWin = 0
			req.GameState.Cascading = false
			req.GameState.LastWinDetails = nil


			scatterPositions := make([]Position, 0)
			for reel := 0; reel < Reels; reel++ {
				for row := 0; row < Rows; row++ {
					if req.GameState.Reels[reel][row] == string(SymbolScatter) {
						scatterPositions = append(scatterPositions, Position{Reel: reel, Row: row})
					}
				}
			}
			req.GameState.SpecialSymbols.TargetSymbols = scatterPositions
			req.GameState.ScatterCount = len(scatterPositions)

			return c.JSON(CascadeResponse{
				Status:                    "success",
				Message:                   "",
				GameState:                 req.GameState,
				WinDetails:                nil,
				TotalCost:                 0,
				NeedsSuperJokerProcessing: hasSuperJokers,
			})
		}
	}


	log.Printf("*************New reels in win: %v", newReels)


	req.GameState.Reels = newReels
	specialSymbols.JokerCards = req.GameState.JokerCards
	req.GameState.SpecialSymbols = specialSymbols
	req.GameState.TotalWin = payout
	req.GameState.LastWinDetails = winDetails
	req.GameState.Cascading = len(winDetails) > 0


	scatterPositions := make([]Position, 0)
	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			if req.GameState.Reels[reel][row] == string(SymbolScatter) {
				scatterPositions = append(scatterPositions, Position{Reel: reel, Row: row})
			}
		}
	}


	req.GameState.SpecialSymbols.TargetSymbols = scatterPositions
	req.GameState.ScatterCount = len(scatterPositions)

	log.Printf("Final scatter count: %d", req.GameState.ScatterCount)


	if req.GameState.GameMode == "base" && req.GameState.ScatterCount >= 3 {
		log.Printf("Free Spins triggered during cascade: %d scatter(s)", req.GameState.ScatterCount)
		req.GameState.GameMode = "freeSpins"
		req.GameState.FreeSpins.ScattersTriggered = req.GameState.ScatterCount
		if req.GameState.ScatterCount == 3 {
			req.GameState.FreeSpins.Remaining = 10
			req.GameState.FreeSpins.TotalAwarded = 10
		} else if req.GameState.ScatterCount == 4 {
			req.GameState.FreeSpins.Remaining = 12
			req.GameState.FreeSpins.TotalAwarded = 12
		} else {
			req.GameState.FreeSpins.Remaining = 15
			req.GameState.FreeSpins.TotalAwarded = 15
		}
		if req.GameState.Bet.ExtraBetEnabled {
			req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpinsExtraBet[0]
		} else {
			req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpins[0]
		}
	}


	newScatterCount := len(specialSymbols.NewTargetSymbols)
	if req.GameState.GameMode == "freeSpins" && newScatterCount >= 3 {
		additionalSpins := 0
		if newScatterCount == 3 {
			additionalSpins = 5
		} else if newScatterCount == 4 {
			additionalSpins = 8
		} else {
			additionalSpins = 10
		}
		req.GameState.FreeSpins.Remaining += additionalSpins
		req.GameState.FreeSpins.TotalAwarded += additionalSpins
		req.GameState.FreeSpins.ScattersTriggered = newScatterCount
		log.Printf("Free Spins retriggered in cascade: %d new scatter(s), %d additional spins, total %d spins", newScatterCount, additionalSpins, req.GameState.FreeSpins.TotalAwarded)
	}


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			if req.GameState.Reels[reel][row] == string(SymbolWild) {

				found := false
				for _, joker := range req.GameState.JokerCards {
					if joker.Position.Reel == reel && joker.Position.Row == row {
						found = true
						break
					}
				}


				if !found {
					log.Printf("WARNING: Found wild symbol at %d,%d without a corresponding joker card - adding one", reel, row)


					newJoker := JokerCard{
						Position: Position{
							Reel: reel,
							Row:  row,
						},
						Mode:            ModeSmallJoker,
						RemainingRounds: 1,
					}


					req.GameState.JokerCards = append(req.GameState.JokerCards, newJoker)
					req.GameState.SpecialSymbols.JokerCards = req.GameState.JokerCards
				}
			}
		}
	}

	log.Printf("Cascade completed: totalWin=%v, cascading=%v, gameMode=%s",
		req.GameState.TotalWin, req.GameState.Cascading, req.GameState.GameMode)

	return c.JSON(CascadeResponse{
		Status:                    "success",
		Message:                   "",
		GameState:                 req.GameState,
		WinDetails:                winDetails,
		TotalCost:                 0,
		NeedsSuperJokerProcessing: false,
	})
}


func (rg *RouteGroup) ProcessSuperJokersHandler(c *fiber.Ctx) error {

	var req SpinRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	shouldReturnToSpin := false


	var updatedJokerCards []JokerCard
	for _, joker := range req.GameState.JokerCards {
		if joker.Mode == ModeSuperJoker {

			joker.RemainingRounds--
			log.Printf("Super Joker counter decreased to %d", joker.RemainingRounds)

			if joker.RemainingRounds == 0 {

				randomSymbol := WeightedRandomSymbol(r)
				for randomSymbol == SymbolWild || randomSymbol == SymbolScatter ||
					strings.HasPrefix(string(randomSymbol), "golden_") {
					randomSymbol = WeightedRandomSymbol(r)
				}
				req.GameState.Reels[joker.Position.Reel][joker.Position.Row] = string(randomSymbol)
				log.Printf("Super Joker removed (counter=0) - replaced with %s", randomSymbol)
			} else {

				updatedJokerCards = append(updatedJokerCards, joker)
				log.Printf("Super Joker retained with counter %d", joker.RemainingRounds)


				if joker.RemainingRounds == 1 {
					shouldReturnToSpin = true
					log.Printf("Super Joker has counter=1 - should return to spin")
				}
			}
		} else {

			log.Printf("WARNING: Unexpected %s Joker in ProcessSuperJokersHandler", joker.Mode)


			randomSymbol := WeightedRandomSymbol(r)
			for randomSymbol == SymbolWild || randomSymbol == SymbolScatter ||
				strings.HasPrefix(string(randomSymbol), "golden_") {
				randomSymbol = WeightedRandomSymbol(r)
			}
			req.GameState.Reels[joker.Position.Reel][joker.Position.Row] = string(randomSymbol)
			log.Printf("Replaced unexpected %s Joker with %s", joker.Mode, randomSymbol)
		}
	}


	req.GameState.JokerCards = updatedJokerCards
	if req.GameState.JokerCards == nil {
		req.GameState.JokerCards = []JokerCard{}
	}
	req.GameState.SpecialSymbols.JokerCards = req.GameState.JokerCards


	jokerPositions := make(map[Position]bool)
	for _, joker := range req.GameState.JokerCards {
		jokerPositions[joker.Position] = true
	}


	positionsToRandomize := make(map[Position]bool)
	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			pos := Position{Reel: reel, Row: row}
			if !jokerPositions[pos] {
				positionsToRandomize[pos] = true
			}
		}
	}


	override := false
	req.GameState.Reels, req.GameState.SpecialSymbols, override = GenerateLossForCascadePreservingJokers(
		req.GameState.Reels, positionsToRandomize, req.GameState.JokerCards, rand.New(rand.NewSource(time.Now().UnixNano())),
	)
	if override {
		log.Printf("RNG OVERRIDE: RNG requested loss but jokers make it impossible, accepting win")
	}


	req.GameState.TotalWin = 0
	req.GameState.Cascading = false
	req.GameState.LastWinDetails = nil
	req.GameState.ScatterCount = 0
	req.GameState.SpecialSymbols.TargetSymbols = []Position{}
	req.GameState.SpecialSymbols.NewTargetSymbols = []Position{}

	return c.JSON(SpinResponse{
		Status:       "success",
		Message:      "",
		GameState:    req.GameState,
		WinDetails:   nil,
		TotalCost:    0,
		ReturnToSpin: shouldReturnToSpin,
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
	if req.GameState.SpecialSymbols.NewTargetSymbols == nil {
		req.GameState.SpecialSymbols.NewTargetSymbols = []Position{}
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID, req.GameState.Bet.Amount); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	if req.Option != 1 && req.Option != 2 {
		log.Printf("Invalid option, allowed values are 1 or 2")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid option, allowed values are 1 or 2",
		})
	}


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	totalBet := float64(MinBet) * float64(req.GameState.Bet.Multiplier) * Denomination
	costMultiplier := 50
	if req.Option == 2 {
		costMultiplier = 75
	}
	cost := float64(costMultiplier) * totalBet


	scatterCount := 0
	var specialSymbols SpecialSymbols
	for {
		req.GameState.Reels, specialSymbols = GenerateReelsWithWin(req.GameState.JokerCards, r)
		scatterCount, specialSymbols.TargetSymbols = CountScatters(req.GameState.Reels)
		if scatterCount >= 3 {
			break
		}
	}


	if req.Option == 2 {
		occupiedPositions := make(map[Position]bool)
		if req.GameState.JokerCards != nil {
			for _, joker := range req.GameState.JokerCards {
				occupiedPositions[joker.Position] = true
			}
		}
		for reel := 0; reel < Reels; reel++ {
			for row := 0; row < Rows; row++ {
				symbol := req.GameState.Reels[reel][row]
				if strings.Contains(symbol, "wild") || strings.HasPrefix(symbol, "golden_") || symbol == string(SymbolScatter) {
					occupiedPositions[Position{Reel: reel, Row: row}] = true
				}
			}
		}
		reel, row := getRandomPosition(req.GameState.Reels, r, -1, -1, occupiedPositions)
		if reel != -1 && row != -1 {
			newJoker := JokerCard{
				Position: Position{
					Reel: reel,
					Row:  row,
				},
				Mode:            ModeSuperJoker,
				RemainingRounds: 3,
			}
			if err := newJoker.ValidateMode(); err != nil {
				log.Printf("Invalid Joker Card mode in FeatureBuy: %v", err)
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"status":  "error",
					"message": "Failed to create Super Joker",
				})
			}
			if req.GameState.JokerCards == nil {
				req.GameState.JokerCards = []JokerCard{}
			}
			req.GameState.JokerCards = append(req.GameState.JokerCards, newJoker)
			req.GameState.Reels[reel][row] = string(SymbolWild)
			specialSymbols.JokerCards = req.GameState.JokerCards
		}
	}


	req.GameState.GameMode = "freeSpins"
	req.GameState.FreeSpins.ScattersTriggered = scatterCount
	if scatterCount == 3 {
		req.GameState.FreeSpins.Remaining = 10
		req.GameState.FreeSpins.TotalAwarded = 10
	} else if scatterCount == 4 {
		req.GameState.FreeSpins.Remaining = 12
		req.GameState.FreeSpins.TotalAwarded = 12
	} else {
		req.GameState.FreeSpins.Remaining = 15
		req.GameState.FreeSpins.TotalAwarded = 15
	}


	if req.GameState.Bet.ExtraBetEnabled {
		req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpinsExtraBet[0]
	} else {
		req.GameState.BoomingMultiplier = BoomingMultipliersFreeSpins[0]
	}


	req.GameState.ScatterCount = scatterCount

	req.GameState.SpecialSymbols = specialSymbols
	req.GameState.TotalWin = 0
	req.GameState.Cascading = false
	req.GameState.LastWinDetails = []WinDetail{}


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			if req.GameState.Reels[reel][row] == string(SymbolWild) {

				found := false
				if req.GameState.JokerCards != nil {
					for _, joker := range req.GameState.JokerCards {
						if joker.Position.Reel == reel && joker.Position.Row == row {
							found = true
							break
						}
					}
				}


				if !found {
					log.Printf("WARNING: Found wild symbol at %d,%d without a corresponding joker card in FeatureBuy - adding one", reel, row)


					newJoker := JokerCard{
						Position: Position{
							Reel: reel,
							Row:  row,
						},
						Mode:            ModeSmallJoker,
						RemainingRounds: 1,
					}


					if req.GameState.JokerCards == nil {
						req.GameState.JokerCards = []JokerCard{}
					}
					if req.GameState.SpecialSymbols.JokerCards == nil {
						req.GameState.SpecialSymbols.JokerCards = []JokerCard{}
					}


					req.GameState.JokerCards = append(req.GameState.JokerCards, newJoker)
					req.GameState.SpecialSymbols.JokerCards = req.GameState.JokerCards
				}
			}
		}
	}

	log.Printf("Feature Buy completed: option=%d, cost=%.2f", req.Option, cost)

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

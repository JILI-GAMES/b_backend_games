package birdsparty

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


	if req.GameState.CurrentLevel == 0 {
		req.GameState = InitializeGameState()
	}
	if req.GameState.GameMode == "" {
		req.GameState.GameMode = "base"
	}


	expectedGridSize := req.GameState.CurrentLevel.GetGridSize()
	if req.GameState.GridSize != expectedGridSize {
		req.GameState.GridSize = expectedGridSize
		log.Printf("Corrected grid size to %d for level %d", expectedGridSize, req.GameState.CurrentLevel)
	}


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	req.GameState.Bet.Multiplier = BetAmountToMultiplier[req.GameState.Bet.Amount]


	forbidFreeGame := req.GameState.GameMode == "freeSpins"
	req.GameState.Grid = GenerateGridWithWin(req.GameState.CurrentLevel, r, forbidFreeGame)


	stageClearedSymbols := FindStageClearedSymbols(req.GameState.Grid, req.GameState.CurrentLevel)
	req.GameState.StageClearedSymbols = stageClearedSymbols


	connections := FindRegularConnections(req.GameState.Grid, req.GameState.CurrentLevel)


	totalWinnings := 0.0
	for i, connection := range connections {
		payout := calculatePayout(connection.Symbol, connection.Count, req.GameState.CurrentLevel, req.GameState.Bet.Multiplier)
		connections[i].Payout = payout
		totalWinnings += payout
	}
	if req.GameState.GameMode == "freeSpins" {
		totalWinnings *= req.GameState.FreeSpins.Multiplier
	}
	totalWinnings = round(totalWinnings)


	if len(connections) > 0 {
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
			forbidFreeGame := req.GameState.GameMode == "freeSpins"
			req.GameState.Grid = GenerateLossGrid(req.GameState.CurrentLevel, r, forbidFreeGame)


			stageClearedSymbols = FindStageClearedSymbols(req.GameState.Grid, req.GameState.CurrentLevel)
			req.GameState.StageClearedSymbols = stageClearedSymbols

			connections = nil
			totalWinnings = 0
		}
	}


	req.GameState.CascadeCount = 0
	req.GameState.TotalWin = totalWinnings
	req.GameState.LastConnections = connections
	req.GameState.Cascading = len(connections) > 0


	freeGameCount := CountFreeGameSymbols(req.GameState.Grid)
	if req.GameState.GameMode == "base" && freeGameCount > 0 {
		req.GameState.GameMode = "freeSpins"
		req.GameState.FreeSpins.Remaining = FreeSpinsAwarded
		req.GameState.FreeSpins.TotalAwarded = FreeSpinsAwarded
		req.GameState.FreeSpins.Multiplier = GetRandomFreeSpinMultiplier(r)
		log.Printf("Free Spins triggered with %.1fx multiplier", req.GameState.FreeSpins.Multiplier)
	}


	if req.GameState.GameMode == "freeSpins" {
		req.GameState.FreeSpins.Remaining--
		if req.GameState.FreeSpins.Remaining <= 0 {
			req.GameState.GameMode = "base"
			req.GameState.FreeSpins = struct {
				Remaining    int     `json:"remaining"`
				TotalAwarded int     `json:"totalAwarded"`
				Multiplier   float64 `json:"multiplier"`
			}{0, 0, 1.0}
			log.Printf("Free Spins ended")
		}
	}


	var totalCost float64
	if req.GameState.GameMode == "freeSpins" {
		totalCost = 0
	} else {
		totalCost = req.GameState.Bet.Amount
	}


	hasStageCleared := len(stageClearedSymbols) > 0

	log.Printf("Spin completed: level=%d, gridSize=%dx%d, stageClearedSymbols=%d, hasStageCleared=%v, cascading=%v",
		req.GameState.CurrentLevel, req.GameState.GridSize, req.GameState.GridSize,
		len(stageClearedSymbols), hasStageCleared, req.GameState.Cascading)

	return c.JSON(SpinResponse{
		Status:              "success",
		Message:             "",
		GameState:           req.GameState,
		StageClearedSymbols: stageClearedSymbols,
		HasStageCleared:     hasStageCleared,
		TotalCost:           totalCost,
	})
}


func (rg *RouteGroup) ProcessStageClearedHandler(c *fiber.Ctx) error {
	rngClient, settingsClient := rg.getClientsForRequest(c)

	var req ProcessStageClearedRequest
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


	if !ValidateGridDimensions(req.GameState.Grid, req.GameState.CurrentLevel) {
		log.Printf("Invalid grid dimensions for level %d", req.GameState.CurrentLevel)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid grid dimensions",
		})
	}


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	stageClearedSymbols := req.GameState.StageClearedSymbols
	if len(stageClearedSymbols) == 0 {

		stageClearedSymbols = FindStageClearedSymbols(req.GameState.Grid, req.GameState.CurrentLevel)
	}

	stageClearedCount := len(stageClearedSymbols)


	originalGrid := make([][]string, len(req.GameState.Grid))
	for i := range req.GameState.Grid {
		originalGrid[i] = make([]string, len(req.GameState.Grid[i]))
		copy(originalGrid[i], req.GameState.Grid[i])
	}


	var (
		levelAdvanced bool
		oldLevel      = req.GameState.CurrentLevel
		newLevel      = req.GameState.CurrentLevel
	)


	var newPositions []Position
	{

		RemoveStageClearedSymbolsSurgical(req.GameState.Grid, stageClearedSymbols)

		newPositions = ApplyGravitySurgical(req.GameState.Grid, stageClearedSymbols, req.GameState.CurrentLevel, r, req.GameState.GameMode == "freeSpins")

		req.GameState.StageProgress += len(stageClearedSymbols)
		log.Printf("Added %d stage-cleared symbols to progress, total: %d/15", len(stageClearedSymbols), req.GameState.StageProgress)

		if req.GameState.StageProgress >= StageProgressTarget {
			newLevel = AdvanceLevel(oldLevel)
			excessProgress := req.GameState.StageProgress - StageProgressTarget
			UpdateGameStateForLevel(&req.GameState, newLevel)

			if oldLevel == Level3 {
				req.GameState.StageProgress = 0
			} else {
				req.GameState.StageProgress = excessProgress
			}


			forbidFreeGame := req.GameState.GameMode == "freeSpins"
			req.GameState.Grid = GenerateGrid(newLevel, r, forbidFreeGame)
			levelAdvanced = true
			log.Printf("Level advanced from %d to %d, excess progress: %d", oldLevel, newLevel, excessProgress)


			connections := FindRegularConnections(req.GameState.Grid, req.GameState.CurrentLevel)
			stageClearedSymbolsAfterLevelUp := FindStageClearedSymbols(req.GameState.Grid, req.GameState.CurrentLevel)
			req.GameState.StageClearedSymbols = stageClearedSymbolsAfterLevelUp


			totalWinnings := 0.0
			for i, connection := range connections {
				payout := calculatePayout(connection.Symbol, connection.Count, req.GameState.CurrentLevel, req.GameState.Bet.Multiplier)
				connections[i].Payout = payout
				totalWinnings += payout
			}


			freeGameCount := CountFreeGameSymbols(req.GameState.Grid)
			if req.GameState.GameMode == "base" && freeGameCount > 0 {
				req.GameState.GameMode = "freeSpins"
				req.GameState.FreeSpins.Remaining = FreeSpinsAwarded
				req.GameState.FreeSpins.TotalAwarded = FreeSpinsAwarded
				req.GameState.FreeSpins.Multiplier = GetRandomFreeSpinMultiplier(r)
				log.Printf("Free Spins triggered on new level with %.1fx multiplier", req.GameState.FreeSpins.Multiplier)

				totalWinnings *= req.GameState.FreeSpins.Multiplier
			}


			req.GameState.TotalWin = round(totalWinnings)
			req.GameState.LastConnections = connections
			req.GameState.Cascading = len(connections) > 0
			req.GameState.CascadeCount = 0

			return c.JSON(ProcessStageClearedResponse{
				Status:            "success",
				Message:           "",
				GameState:         req.GameState,
				StageClearedCount: stageClearedCount,
				LevelAdvanced:     levelAdvanced,
				OldLevel:          oldLevel,
				NewLevel:          newLevel,
				Connections:       connections,
				TotalCost:         0,
			})
		}
	}

	req.GameState.StageClearedSymbols = []StageClearedSymbol{}


	connections := FindRegularConnections(req.GameState.Grid, req.GameState.CurrentLevel)


	totalWinnings := 0.0
	for i, connection := range connections {
		payout := calculatePayout(connection.Symbol, connection.Count, req.GameState.CurrentLevel, req.GameState.Bet.Multiplier)
		connections[i].Payout = payout
		totalWinnings += payout
	}
	if req.GameState.GameMode == "freeSpins" {
		totalWinnings *= req.GameState.FreeSpins.Multiplier
	}
	totalWinnings = round(totalWinnings)


	rngBypassed := false
	if len(connections) > 0 {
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
		rngResp, err := rngClient.GetOutcome(req.ClientID, req.GameID, req.PlayerID, req.BetID, rtp, payoutMultiplier, req.GameState.Bet.Amount, ip, userAgent,false)
		if err != nil {
			log.Printf("Failed to call RNG API: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Failed to determine outcome",
			})
		}


		if rngResp.PrefOutcome == "loss" {
			log.Printf("RNG determined a loss outcome for stage-cleared processing")

			success := ApplySurgicalLoss(&req.GameState, originalGrid, stageClearedSymbols, req.GameState.CurrentLevel, r, newPositions)
			if !success {

				log.Printf("⚠️  RNG BYPASS: Surgical loss impossible after stage-cleared processing - preserving natural outcome")
				log.Printf("⚠️  GRID PRESERVATION: Maintaining grid structure as surgical loss would break game mechanics")
				log.Printf("⚠️  REASON: Stage-cleared symbol removal at positions %+v made loss impossible", stageClearedSymbols)
				rngBypassed = true


			} else {

				connections = nil
				totalWinnings = 0
				log.Printf("Surgical loss applied successfully after stage-cleared processing (new only)")
			}
		}
	}


	req.GameState.TotalWin = totalWinnings
	req.GameState.LastConnections = connections
	req.GameState.Cascading = len(connections) > 0


	if len(connections) > 0 {
		req.GameState.CascadeCount = 1
	} else {
		req.GameState.CascadeCount = 0
	}

	logMessage := fmt.Sprintf("ProcessStageCleared completed: stageClearedCount=%d, levelAdvanced=%v, oldLevel=%d, newLevel=%d, progress=%d, cascading=%v",
		stageClearedCount, levelAdvanced, oldLevel, newLevel, req.GameState.StageProgress, req.GameState.Cascading)

	if rngBypassed {
		logMessage += " [RNG BYPASSED - Surgical loss impossible]"
	}

	log.Printf(logMessage)

	return c.JSON(ProcessStageClearedResponse{
		Status:            "success",
		Message:           "",
		GameState:         req.GameState,
		StageClearedCount: stageClearedCount,
		LevelAdvanced:     levelAdvanced,
		OldLevel:          oldLevel,
		NewLevel:          newLevel,
		Connections:       connections,
		TotalCost:         0,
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


	if !ValidateGridDimensions(req.GameState.Grid, req.GameState.CurrentLevel) {
		log.Printf("Invalid grid dimensions for level %d", req.GameState.CurrentLevel)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid grid dimensions",
		})
	}


	req.GameState.CascadeCount++


	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	originalGrid := make([][]string, len(req.GameState.Grid))
	for i := range req.GameState.Grid {
		originalGrid[i] = make([]string, len(req.GameState.Grid[i]))
		copy(originalGrid[i], req.GameState.Grid[i])
	}

	var connections []Connection
	var totalWinnings float64
	var affectedPositions []Position
	var newPositions []Position


	if req.GameState.CascadeCount >= 1 && len(req.GameState.LastConnections) > 0 {

		affectedPositions = RemoveConnectionsSurgical(req.GameState.Grid, req.GameState.LastConnections)
		newPositions = ApplyGravitySurgicalForCascade(req.GameState.Grid, affectedPositions, req.GameState.CurrentLevel, r, req.GameState.GameMode == "freeSpins")
	} else {

		connections = FindRegularConnections(req.GameState.Grid, req.GameState.CurrentLevel)
		if len(connections) > 0 {

			for _, connection := range connections {
				affectedPositions = append(affectedPositions, connection.Positions...)
			}
			newPositions = ApplyGravitySurgicalForCascade(req.GameState.Grid, affectedPositions, req.GameState.CurrentLevel, r, req.GameState.GameMode == "freeSpins")
		}
	}


	if req.GameState.CascadeCount >= 1 || len(connections) == 0 {
		connections = FindRegularConnections(req.GameState.Grid, req.GameState.CurrentLevel)
	}


	totalWinnings = 0.0
	for i, connection := range connections {
		payout := calculatePayout(connection.Symbol, connection.Count, req.GameState.CurrentLevel, req.GameState.Bet.Multiplier)
		connections[i].Payout = payout
		totalWinnings += payout
	}
	if req.GameState.GameMode == "freeSpins" {
		totalWinnings *= req.GameState.FreeSpins.Multiplier
	}
	totalWinnings = round(totalWinnings)


	rngBypassed := false
	if len(connections) > 0 {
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
			log.Printf("RNG determined a loss outcome for cascade")


			success := ApplySurgicalLossForCascade(&req.GameState, originalGrid, newPositions, req.GameState.CurrentLevel, r)

			if !success {

				log.Printf("⚠️  RNG BYPASS: Surgical loss impossible after cascade processing - preserving natural outcome")
				log.Printf("⚠️  GRID PRESERVATION: Maintaining grid structure as surgical loss would break game mechanics")
				log.Printf("⚠️  REASON: Cascade processing at %d positions made loss impossible", len(affectedPositions))
				rngBypassed = true


			} else {

				connections = nil
				totalWinnings = 0
				log.Printf("Surgical loss applied successfully after cascade processing (new only)")
			}
		}
	}


	stageClearedSymbols := FindStageClearedSymbols(req.GameState.Grid, req.GameState.CurrentLevel)
	hasStageCleared := len(stageClearedSymbols) > 0


	req.GameState.StageClearedSymbols = stageClearedSymbols


	if len(connections) == 0 && !rngBypassed {
		freeGameCount := CountFreeGameSymbols(req.GameState.Grid)
		if req.GameState.GameMode == "base" && freeGameCount > 0 {
			req.GameState.GameMode = "freeSpins"
			req.GameState.FreeSpins.Remaining = FreeSpinsAwarded
			req.GameState.FreeSpins.TotalAwarded = FreeSpinsAwarded
			req.GameState.FreeSpins.Multiplier = GetRandomFreeSpinMultiplier(r)
			log.Printf("Free Spins triggered during cascade with %.1fx multiplier", req.GameState.FreeSpins.Multiplier)
		}
	}


	req.GameState.TotalWin = totalWinnings
	req.GameState.LastConnections = connections
	req.GameState.Cascading = len(connections) > 0

	logMessage := fmt.Sprintf("Cascade completed: level=%d, gridSize=%dx%d, totalWin=%.2f, cascading=%v, cascadeCount=%d, stageClearedDetected=%v",
		req.GameState.CurrentLevel, req.GameState.GridSize, req.GameState.GridSize,
		totalWinnings, req.GameState.Cascading, req.GameState.CascadeCount, hasStageCleared)

	if rngBypassed {
		logMessage += " [RNG BYPASSED - Surgical loss impossible]"
	}

	log.Printf(logMessage)

	return c.JSON(CascadeResponse{
		Status:              "success",
		Message:             "",
		GameState:           req.GameState,
		Connections:         connections,
		StageClearedSymbols: stageClearedSymbols,
		HasStageCleared:     hasStageCleared,
		TotalCost:           0,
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
		return fmt.Errorf("invalid bet amount, allowed values are 0.1, 0.2, 0.3, 0.5, 1.0, 2.0, 2.5")
	}
	return nil
}


func isValidBetAmount(amount float64) bool {
	validAmounts := []float64{0.1, 0.2, 0.3, 0.5, 1.0, 2.0, 2.5}
	for _, valid := range validAmounts {
		if amount == valid {
			return true
		}
	}
	return false
}

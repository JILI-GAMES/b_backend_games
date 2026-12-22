package winningmask

import (
	"fmt"
	"log"
	"math"
	"math/rand"

	"github.com/gofiber/fiber/v2"
)


func (rg *RouteGroup) SpinHandler(c *fiber.Ctx) error {
	var req SpinRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	betMultiplier, err := getBetMultiplierFromAmount(req.BetAmount)
	if err != nil {
		log.Printf("Invalid bet amount: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID, req.BetAmount, req.IsFreeSpin); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	rngClient, settingsClient := rg.getClientsForRequest(c)


	rtp, err := settingsClient.GetRTP(req.ClientID, req.GameID, req.PlayerID)
	if err != nil {
		log.Printf("Failed to get RTP: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve game settings",
		})
	}
	log.Printf("RTP retrieved: %v", rtp)

	var response SpinResponse

	if req.IsFreeSpin {
		log.Printf("Processing free spin %d with two-stage mask transformation logic", req.CurrentFreeSpinIndex+1)


		selectedScenario, err := HandleTwoStageMaskTransformation(betMultiplier, req, rngClient, rtp)
		if err != nil {
			log.Printf("Error in two-stage mask transformation: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Failed to process mask transformation",
			})
		}


		response = SpinResponse{

			Stage1Reels:      selectedScenario.Stage1Reels,
			Stage1WinAmount:  selectedScenario.Stage1Win,
			Stage1WinDetails: selectedScenario.Stage1Details,


			Stage2WinAmount:  selectedScenario.Stage2Win,
			Stage2WinDetails: selectedScenario.Stage2Details,


			TotalWinAmount:         selectedScenario.TotalWin,
			MaskTransformationUsed: selectedScenario.HasTransform,


			BetAmount:     req.BetAmount,
			BetMultiplier: betMultiplier,
		}


		if selectedScenario.HasTransform {
			response.Stage2Reels = selectedScenario.Stage2Reels
			response.SelectedMaskType = selectedScenario.MaskType


			filteredDetails := []WinDetail{}
			total := 0.0
			for _, wd := range selectedScenario.Stage2Details {
				if wd.Symbol == selectedScenario.MaskType {
					filteredDetails = append(filteredDetails, wd)
					total += wd.Payout
				}
			}
			response.Stage2WinDetails = filteredDetails
			response.Stage2WinAmount = total
			if response.MaskTransformationUsed {
				response.TotalWinAmount = response.Stage1WinAmount + response.Stage2WinAmount
			}
		}

		log.Printf("Free spin result: Stage1=%v, Stage2=%v, Total=%v, Transform=%v, Mask=%s",
			selectedScenario.Stage1Win, selectedScenario.Stage2Win, selectedScenario.TotalWin,
			selectedScenario.HasTransform, selectedScenario.MaskType)

	} else {
		log.Printf("Processing regular base game spin")


		reels := GenerateReelsWithWin(false)


		totalWinnings, winDetails, _, _, _ := CalculateWins(reels, betMultiplier, false)
		log.Printf("Base game calculation: totalWinnings=%v, winDetails=%v", totalWinnings, winDetails)


		payoutMultiplier := totalWinnings / req.BetAmount
		if math.IsNaN(payoutMultiplier) || math.IsInf(payoutMultiplier, 0) {
			payoutMultiplier = 0
			log.Printf("Payout multiplier is NaN or Inf, setting to 0")
		}
		log.Printf("Payout multiplier: %v", payoutMultiplier)


		ip := c.IP()
		userAgent := c.Get("User-Agent")

		log.Printf("✅IP: %v", ip)
		log.Printf("✅User-Agent: %v", userAgent)


		rngResp, err := rngClient.GetOutcome(req.ClientID, req.GameID, req.PlayerID, req.BetID, rtp, payoutMultiplier, req.BetAmount, ip, userAgent, false)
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
			reels = GenerateLossReels(false)
			totalWinnings = 0
			winDetails = nil
		}


		response = SpinResponse{

			Stage1Reels:      reels,
			Stage1WinAmount:  totalWinnings,
			Stage1WinDetails: winDetails,


			Stage2WinAmount:  0,
			Stage2WinDetails: nil,


			TotalWinAmount:         totalWinnings,
			MaskTransformationUsed: false,


			BetAmount:     req.BetAmount,
			BetMultiplier: betMultiplier,
		}
	}


	bonusPositions := GetSymbolPositions(response.Stage1Reels, string(SymbolBonus))
	maskReelPositions := GetMaskReelPositions(response.Stage1Reels)


	freeSpinTriggered := false
	freeSpinRetriggered := false
	maskReelTriggered := false


	if HasBonusOnFirstThreeReels(response.Stage1Reels) {
		if !req.IsFreeSpin {
			freeSpinTriggered = true
			log.Printf("Free Spin Bonus triggered")
		} else {
			freeSpinRetriggered = true
			log.Printf("Free Spin Bonus retriggered")
		}
	}


	if !req.IsFreeSpin && HasMaskReelOnLastThreeReels(response.Stage1Reels) {
		maskReelTriggered = true
		log.Printf("Mask Reel Bonus triggered")
	}


	bonusWinAmount := 0.0
	if len(bonusPositions) >= 3 {
		bonusPayValue := float64(Paytable[SymbolBonus][3])
		totalBetAmount := float64(betMultiplier*CreditMultiplier) * Denomination
		bonusWinAmount = bonusPayValue * totalBetAmount
		bonusWinAmount = math.Round(bonusWinAmount*100) / 100
		log.Printf("Bonus payout: count=%d, odds=%v, betMultiplier=%d, totalBetAmount=%v, payout=%v",
			len(bonusPositions), bonusPayValue, betMultiplier, totalBetAmount, bonusWinAmount)
	}


	remainingFreeSpins := req.RemainingFreeSpins
	totalFreeSpinsAwarded := req.TotalFreeSpinsAwarded


	if freeSpinTriggered {
		remainingFreeSpins = FreeSpinCount
		totalFreeSpinsAwarded = FreeSpinCount
	}


	if freeSpinRetriggered {
		remainingFreeSpins += FreeSpinCount
		totalFreeSpinsAwarded += FreeSpinCount


		if remainingFreeSpins > MaxTotalFreeSpins {
			remainingFreeSpins = MaxTotalFreeSpins
		}
	}


	currentFreeSpinIndex := req.CurrentFreeSpinIndex
	if req.IsFreeSpin {
		currentFreeSpinIndex++
		remainingFreeSpins--
	}


	isFreeSpin := req.IsFreeSpin
	if req.IsFreeSpin && remainingFreeSpins <= 0 {
		isFreeSpin = false
		currentFreeSpinIndex = 0
		remainingFreeSpins = 0
		totalFreeSpinsAwarded = 0
		log.Printf("Free Spin Bonus ended")
	}


	response.BonusCount = len(bonusPositions)
	response.BonusWinAmount = bonusWinAmount
	response.BonusPositions = bonusPositions
	response.MaskReelCount = len(maskReelPositions)
	response.MaskReelPositions = maskReelPositions
	response.FreeSpinTriggered = freeSpinTriggered
	response.FreeSpinRetriggered = freeSpinRetriggered
	response.MaskReelTriggered = maskReelTriggered
	response.IsFreeSpin = isFreeSpin
	response.RemainingFreeSpins = remainingFreeSpins
	response.CurrentFreeSpinIndex = currentFreeSpinIndex
	response.TotalFreeSpinsAwarded = totalFreeSpinsAwarded

	log.Printf("Spin completed: Stage1=%v, Stage2=%v, Total=%v, Transform=%v, freeSpinTriggered=%v, freeSpinRetriggered=%v, maskReelTriggered=%v",
		response.Stage1WinAmount, response.Stage2WinAmount, response.TotalWinAmount, response.MaskTransformationUsed,
		freeSpinTriggered, freeSpinRetriggered, maskReelTriggered)

	return c.JSON(response)
}


func (rg *RouteGroup) MaskReelBonusHandler(c *fiber.Ctx) error {
	var req MaskReelBonusRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if err := validateMaskReelBonusRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID, req.BetAmount); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	rngClient, settingsClient := rg.getClientsForRequest(c)


	rtp, err := settingsClient.GetRTP(req.ClientID, req.GameID, req.PlayerID)
	if err != nil {
		log.Printf("Failed to get RTP for mask bonus: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve game settings",
		})
	}


	potentialMultiplier := GenerateMaskReelMultiplier()
	potentialWinAmount := float64(potentialMultiplier) * req.BetAmount
	potentialWinAmount = math.Round(potentialWinAmount*100) / 100


	payoutMultiplier := potentialWinAmount / req.BetAmount

	log.Printf("Mask Reel Bonus RNG call: potentialMultiplier=%d, potentialWin=%v, payoutMultiplier=%v",
		potentialMultiplier, potentialWinAmount, payoutMultiplier)


	ip := c.IP()
	userAgent := c.Get("User-Agent")

	log.Printf("✅IP: %v", ip)
	log.Printf("✅User-Agent: %v", userAgent)


	rngResp, err := rngClient.GetOutcome(req.ClientID, req.GameID, req.PlayerID, req.BetID, rtp, payoutMultiplier, req.BetAmount, ip, userAgent, false)
	if err != nil {
		log.Printf("Failed to call RNG API for mask bonus: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to determine mask bonus outcome",
		})
	}

	log.Printf("Mask Bonus RNG response: %v", rngResp)

	var actualMultiplier int
	var actualWinAmount float64

	if rngResp.PrefOutcome == "win" {

		actualMultiplier = potentialMultiplier
		actualWinAmount = potentialWinAmount
		log.Printf("RNG approved full mask bonus: multiplier=%d, winAmount=%v", actualMultiplier, actualWinAmount)
	} else {

		minMultipliers := []int{5, 10}
		actualMultiplier = minMultipliers[rand.Intn(len(minMultipliers))]
		actualWinAmount = float64(actualMultiplier) * req.BetAmount
		actualWinAmount = math.Round(actualWinAmount*100) / 100
		log.Printf("RNG declined full bonus, awarding minimum: multiplier=%d, winAmount=%v", actualMultiplier, actualWinAmount)
	}

	return c.JSON(MaskReelBonusResponse{
		Multiplier: actualMultiplier,
		WinAmount:  actualWinAmount,
	})
}


func getBetMultiplierFromAmount(betAmount float64) (int, error) {
	multiplier, exists := BetAmountMap[betAmount]
	if !exists {
		return 0, fmt.Errorf("invalid bet amount, allowed values are 5,10,50,100")
	}
	return multiplier, nil
}


func validateRequest(clientID, gameID, playerID, betID string, betAmount float64, isFreeSpin bool) error {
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
	if !isFreeSpin && !isValidBetAmount(betAmount) {
		return fmt.Errorf("invalid bet amount, allowed values are 10,15,20,250")
	}
	return nil
}


func validateMaskReelBonusRequest(clientID, gameID, playerID, betID string, betAmount float64) error {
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
		return fmt.Errorf("invalid bet amount, allowed values are 5,10,50,100")
	}
	return nil
}


func isValidBetAmount(amount float64) bool {
	validAmounts := []float64{5,10,50,100}
	for _, valid := range validAmounts {
		if amount == valid {
			return true
		}
	}
	return false
}

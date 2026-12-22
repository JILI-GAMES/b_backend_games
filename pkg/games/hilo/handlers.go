package hilo

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)


func (rg *RouteGroup) StartGameHandler(c *fiber.Ctx) error {
	var req StartGameRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	if req.BetAmount <= 0 || req.BetAmount > 1000 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid bet amount",
		})
	}


	req.BetAmount = RoundToTwo(req.BetAmount)


	var startingCard string
	var seed string
	var deck []string
	var deckHash string

	if req.Card != "" {

		startingCard = req.Card
		log.Printf("Using card from Unity frontend: %s", startingCard)


		seed = GenerateUniqueSeed()
		deck = GenerateDeckWithFirstCard(seed, startingCard)
		deckHash = HashDeck(deck)
		log.Printf("Generated deck with Unity card: firstCard=%s, deck[0]=%s", startingCard, deck[0])
	} else {

		seed = GenerateUniqueSeed()
		deck = GenerateDeck(seed)
		startingCard = deck[0]
		deckHash = HashDeck(deck)
		log.Printf("Generated random card: %s", startingCard)
	}


	gameState := GameState{
		Seed:                      seed,
		DeckHash:                  deckHash,
		CurrentCard:               startingCard,
		UnityCard:                 req.Card,
		Position:                  0,
		BetAmount:                 RoundToTwo(req.BetAmount),
		SkipsUsed:                 0,
		SkipsRemaining:            5,
		MaxSkips:                  5,
		MultiplierModifier:        1.0,
		PreviousWinningMultiplier: 1.0,
		GameHistory:               []Card{{Card: startingCard, Value: GetCardValue(startingCard), Position: 0}},
		IsGameOver:                false,
		FinalWin:                  0,
	}


	betOptions := GetBaseHiloOptions(gameState.CurrentCard)


	currentMultiplier := GetBaseMultiplierForBet(gameState.CurrentCard, "higher_or_same")
	signature := ComputeHMAC(seed, 0, currentMultiplier, req.BetAmount)

	cardSource := "Random"
	if req.Card != "" {
		cardSource = "Unity"
	}
	log.Printf("Started new Hilo game: seed=%s, currentCard=%s, betAmount=%.2f, cardSource=%s",
		seed, gameState.CurrentCard, req.BetAmount, cardSource)

	return c.JSON(StartGameResponse{
		Status:     "success",
		Message:    "Game started successfully",
		GameState:  gameState,
		BetOptions: betOptions,
		Signature:  signature,
	})
}


func (rg *RouteGroup) GuessHandler(c *fiber.Ctx) error {
	rngClient, settingsClient := rg.getClientsForRequest(c)

	var req GuessRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	req.GameState.BetAmount = RoundToTwo(req.GameState.BetAmount)


	var verificationMultiplier float64
	if req.GameState.MultiplierModifier == 1.0 && req.GameState.PreviousWinningMultiplier == 1.0 {

		verificationMultiplier = GetBaseMultiplierForBet(req.GameState.CurrentCard, "higher_or_same")
	} else {

		verificationMultiplier = GetMultiplierForBet(req.GameState.CurrentCard, "higher_or_same", req.GameState.MultiplierModifier, req.GameState.PreviousWinningMultiplier)
	}
	if !VerifyHMAC(req.GameState.Seed, req.GameState.Position, verificationMultiplier, req.GameState.BetAmount, req.Signature) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid signature",
		})
	}


	currentValue := GetCardValue(req.GameState.CurrentCard)
	if !IsValidBetChoice(currentValue, req.BetChoice) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid bet choice for current card",
		})
	}


	if req.GameState.IsGameOver {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Game is already over",
		})
	}


	var deck []string
	if req.GameState.UnityCard != "" {

		deck = GenerateDeckWithFirstCard(req.GameState.Seed, req.GameState.UnityCard)
		log.Printf("Using Unity deck generation: unityCard=%s", req.GameState.UnityCard)
	} else {

		deck = GenerateDeck(req.GameState.Seed)
	}


	if len(req.GameState.RNGModifications) > 0 {
		deck = ApplyRNGModifications(deck, req.GameState.RNGModifications)
		log.Printf("Applied %d RNG modifications to deck", len(req.GameState.RNGModifications))
	}


	regeneratedDeckHash := HashDeck(deck)
	log.Printf("Deck hash verification: expected=%s, actual=%s", req.GameState.DeckHash, regeneratedDeckHash)
	if regeneratedDeckHash != req.GameState.DeckHash {
		log.Printf("❌ Deck hash verification failed: expected=%s, actual=%s", req.GameState.DeckHash, regeneratedDeckHash)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid deck hash",
		})
	}

	log.Printf("Verifying game state: position=%d, currentCard=%s, deckCard=%s, deckLength=%d, seed=%s, unityCard=%s",
		req.GameState.Position, req.GameState.CurrentCard, deck[req.GameState.Position], len(deck), req.GameState.Seed, req.GameState.UnityCard)

	if req.GameState.Position >= len(deck) || deck[req.GameState.Position] != req.GameState.CurrentCard {
		log.Printf("❌ Game state verification failed: expected=%s, actual=%s", req.GameState.CurrentCard, deck[req.GameState.Position])
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid game state",
		})
	}


	if req.GameState.Position+1 >= len(deck) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "No more cards in deck",
		})
	}


	var payoutMultiplier float64
	if req.GameState.MultiplierModifier == 1.0 && req.GameState.PreviousWinningMultiplier == 1.0 {

		payoutMultiplier = GetBaseMultiplierForBet(req.GameState.CurrentCard, req.BetChoice)
	} else {

		payoutMultiplier = GetMultiplierForBet(req.GameState.CurrentCard, req.BetChoice, req.GameState.MultiplierModifier, req.GameState.PreviousWinningMultiplier)
	}
	if payoutMultiplier == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid bet for current card",
		})
	}


	totalWinAmount := RoundToTwo(payoutMultiplier * req.GameState.BetAmount)
	rngPayoutMultiplier := RoundToTwo(totalWinAmount / req.GameState.BetAmount)


	rtp, err := settingsClient.GetRTP(req.ClientID, req.GameID, req.PlayerID)
	if err != nil {
		log.Printf("Failed to get RTP: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve game settings",
		})
	}


	ip := c.IP()
	userAgent := c.Get("User-Agent")

	log.Printf("✅IP: %v", ip)
	log.Printf("✅User-Agent: %v", userAgent)
	rngResp, err := rngClient.GetOutcome(req.ClientID, req.GameID, req.PlayerID, req.BetID, rtp, rngPayoutMultiplier, req.GameState.BetAmount, ip, userAgent, false)
	if err != nil {
		log.Printf("Failed to call RNG API: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to determine outcome",
		})
	}

	log.Printf("RNG Decision: %s for potential win of %.2f (multiplier: %.2fx)",
		rngResp.PrefOutcome, totalWinAmount, rngPayoutMultiplier)


	nextCard := deck[req.GameState.Position+1]
	naturalResult := CheckBetResult(currentValue, GetCardValue(nextCard), req.BetChoice)


	forced := false
	actualResult := naturalResult
	finalCard := nextCard

	if naturalResult && rngResp.PrefOutcome == "loss" {

		remainingCards := deck[req.GameState.Position+1:]
		forcedCard := FindLosingCard(currentValue, req.BetChoice, remainingCards)
		finalCard = forcedCard
		actualResult = false
		forced = true

		deck[req.GameState.Position+1] = forcedCard
		log.Printf("RNG FORCED LOSS: Natural %s would win, forced %s instead (saving %.2f)",
			nextCard, forcedCard, totalWinAmount)
	} else if !naturalResult && rngResp.PrefOutcome == "win" {

		remainingCards := deck[req.GameState.Position+1:]
		forcedCard := FindWinningCard(currentValue, req.BetChoice, remainingCards)
		if forcedCard != "" {
			finalCard = forcedCard
			actualResult = true
			forced = true

			deck[req.GameState.Position+1] = forcedCard
			log.Printf("RNG FORCED WIN: Natural %s would lose, forced %s for retention",
				nextCard, forcedCard)
		}
	}


	newGameState := req.GameState
	newGameState.Position++
	newGameState.CurrentCard = finalCard


	if forced {
		newGameState.DeckHash = HashDeck(deck)

		rngMod := RNGModification{
			Position:     req.GameState.Position + 1,
			OriginalCard: nextCard,
			ForcedCard:   finalCard,
		}
		newGameState.RNGModifications = append(req.GameState.RNGModifications, rngMod)
		log.Printf("Updated deck hash due to RNG modification: %s", newGameState.DeckHash)
	}


	newGameState.GameHistory = append(newGameState.GameHistory, Card{
		Card:     finalCard,
		Value:    GetCardValue(finalCard),
		Position: newGameState.Position,
	})

	guessResult := GuessResult{
		NextCard:       finalCard,
		NextValue:      GetCardValue(finalCard),
		PayoutMultiple: payoutMultiplier,
		TotalWinAmount: totalWinAmount,
		WasCorrect:     actualResult,
		Forced:         forced,
	}

	var newSignature string
	var betOptions []BetOption

	if actualResult {

		newGameState.PreviousWinningMultiplier = payoutMultiplier
		newGameState.MultiplierModifier = payoutMultiplier


		var signatureMultiplier float64
		if newGameState.MultiplierModifier == 1.0 && newGameState.PreviousWinningMultiplier == 1.0 {

			signatureMultiplier = GetBaseMultiplierForBet(newGameState.CurrentCard, "higher_or_same")
		} else {

			signatureMultiplier = GetMultiplierForBet(newGameState.CurrentCard, "higher_or_same", newGameState.MultiplierModifier, newGameState.PreviousWinningMultiplier)
		}
		newSignature = ComputeHMAC(newGameState.Seed, newGameState.Position, signatureMultiplier, newGameState.BetAmount)
		guessResult.Success = true


		betOptions = GetHiloOptions(newGameState.CurrentCard, newGameState.Position, newGameState.MultiplierModifier, newGameState.PreviousWinningMultiplier)

		log.Printf("Player WON: current multiplier=%.2f, previous winning=%.2f", payoutMultiplier, newGameState.PreviousWinningMultiplier)
	} else {

		newGameState.PreviousWinningMultiplier = 1.0
		newGameState.MultiplierModifier = 1.0
		newGameState.IsGameOver = true
		newGameState.FinalWin = 0
		guessResult.Success = false
		guessResult.TotalWinAmount = 0.0


		betOptions = GetBaseHiloOptions(newGameState.CurrentCard)
		newSignature = ""


		log.Printf("Player LOST: game over, showing next card with base multipliers for new game")
	}

	return c.JSON(GuessResponse{
		Status:      "success",
		Message:     "",
		GameState:   newGameState,
		GuessResult: guessResult,
		BetOptions:  betOptions,
		Signature:   newSignature,
	})
}


func (rg *RouteGroup) SkipHandler(c *fiber.Ctx) error {
	var req SkipRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	req.GameState.BetAmount = RoundToTwo(req.GameState.BetAmount)


	var verificationMultiplier float64
	if req.GameState.MultiplierModifier == 1.0 && req.GameState.PreviousWinningMultiplier == 1.0 {

		verificationMultiplier = GetBaseMultiplierForBet(req.GameState.CurrentCard, "higher_or_same")
	} else {

		verificationMultiplier = GetMultiplierForBet(req.GameState.CurrentCard, "higher_or_same", req.GameState.MultiplierModifier, req.GameState.PreviousWinningMultiplier)
	}
	if !VerifyHMAC(req.GameState.Seed, req.GameState.Position, verificationMultiplier, req.GameState.BetAmount, req.Signature) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid signature",
		})
	}


	if req.GameState.SkipsRemaining <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "No skips remaining",
		})
	}


	if req.GameState.IsGameOver {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Game is already over",
		})
	}


	if req.GameState.Position > 0 && req.GameState.SkipsRemaining <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "No skips remaining",
		})
	}


	var deck []string
	if req.GameState.UnityCard != "" {

		deck = GenerateDeckWithFirstCard(req.GameState.Seed, req.GameState.UnityCard)
	} else {

		deck = GenerateDeck(req.GameState.Seed)
	}


	if len(req.GameState.RNGModifications) > 0 {
		deck = ApplyRNGModifications(deck, req.GameState.RNGModifications)
		log.Printf("Applied %d RNG modifications to deck", len(req.GameState.RNGModifications))
	}


	regeneratedDeckHash := HashDeck(deck)
	if regeneratedDeckHash != req.GameState.DeckHash {
		log.Printf("❌ Deck hash verification failed: expected=%s, actual=%s", req.GameState.DeckHash, regeneratedDeckHash)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid deck hash",
		})
	}

	if req.GameState.Position >= len(deck) || deck[req.GameState.Position] != req.GameState.CurrentCard {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid game state",
		})
	}


	if req.GameState.Position+1 >= len(deck) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "No more cards in deck",
		})
	}


	nextCard := deck[req.GameState.Position+1]


	newGameState := req.GameState
	newGameState.Position++
	newGameState.CurrentCard = nextCard


	if req.GameState.Position > 0 {
		newGameState.SkipsUsed++
		newGameState.SkipsRemaining--
	}


	newGameState.GameHistory = append(newGameState.GameHistory, Card{
		Card:     nextCard,
		Value:    GetCardValue(nextCard),
		Position: newGameState.Position,
	})


	betOptions := GetHiloOptions(newGameState.CurrentCard, newGameState.Position, newGameState.MultiplierModifier, newGameState.PreviousWinningMultiplier)


	newCurrentMultiplier := GetMultiplierForBet(newGameState.CurrentCard, "higher_or_same", newGameState.MultiplierModifier, newGameState.PreviousWinningMultiplier)
	newSignature := ComputeHMAC(newGameState.Seed, newGameState.Position, newCurrentMultiplier, newGameState.BetAmount)

	log.Printf("Player skipped: newCard=%s, skipsRemaining=%d", nextCard, newGameState.SkipsRemaining)

	return c.JSON(SkipResponse{
		Status:     "success",
		Message:    fmt.Sprintf("Skipped to next card: %s", nextCard),
		GameState:  newGameState,
		BetOptions: betOptions,
		Signature:  newSignature,
	})
}


func (rg *RouteGroup) CashoutHandler(c *fiber.Ctx) error {
	var req CashoutRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if err := validateRequest(req.ClientID, req.GameID, req.PlayerID, req.BetID); err != nil {
		log.Printf("Request validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}


	req.GameState.BetAmount = RoundToTwo(req.GameState.BetAmount)


	var verificationMultiplier float64
	if req.GameState.MultiplierModifier == 1.0 && req.GameState.PreviousWinningMultiplier == 1.0 {

		verificationMultiplier = GetBaseMultiplierForBet(req.GameState.CurrentCard, "higher_or_same")
	} else {

		verificationMultiplier = GetMultiplierForBet(req.GameState.CurrentCard, "higher_or_same", req.GameState.MultiplierModifier, req.GameState.PreviousWinningMultiplier)
	}
	if !VerifyHMAC(req.GameState.Seed, req.GameState.Position, verificationMultiplier, req.GameState.BetAmount, req.Signature) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid signature",
		})
	}


	if req.GameState.Position == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Cannot cash out before making any guesses",
		})
	}

	if req.GameState.IsGameOver {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Game is already over",
		})
	}


	multiplier := req.GameState.MultiplierModifier
	if multiplier > MaxMultiplier {
		multiplier = MaxMultiplier
		log.Printf("CASHOUT CAP APPLIED: Original multiplier %.2f capped at %.0fx", req.GameState.MultiplierModifier, MaxMultiplier)
	} else {
		multiplier = req.GameState.MultiplierModifier
	}

	finalWin := RoundToTwo(multiplier * req.GameState.BetAmount)


	newGameState := req.GameState
	newGameState.IsGameOver = true
	newGameState.FinalWin = finalWin
	newGameState.MultiplierModifier = multiplier
	newGameState.PreviousWinningMultiplier = multiplier

	log.Printf("Player cashed out: finalWin=%.2f, multiplier=%.2f (capped from %.2f)", finalWin, multiplier, req.GameState.MultiplierModifier)

	return c.JSON(CashoutResponse{
		Status:    "success",
		Message:   fmt.Sprintf("Cashed out successfully: %.2f", finalWin),
		FinalWin:  finalWin,
		GameState: newGameState,
	})
}


func (rg *RouteGroup) VerifyDeckHandler(c *fiber.Ctx) error {
	var req VerifyRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}

	if req.Seed == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Seed is required",
		})
	}


	deck := GenerateDeck(req.Seed)
	deckHash := HashDeck(deck)

	return c.JSON(VerifyResponse{
		Status:   "success",
		Seed:     req.Seed,
		Deck:     deck,
		DeckHash: deckHash,
	})
}


func validateRequest(clientID, gameID, playerID, betID string) error {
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
	return nil
}


func (rg *RouteGroup) PreviewHandler(c *fiber.Ctx) error {
	var req PreviewRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if req.ClientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "client_id is required",
		})
	}
	if req.GameID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "game_id is required",
		})
	}
	if req.PlayerID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "player_id is required",
		})
	}


	if req.BetAmount <= 0 || req.BetAmount > 1000 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid bet amount",
		})
	}


	req.BetAmount = RoundToTwo(req.BetAmount)


	var currentCard string

	if req.Card != "" {

		currentCard = req.Card
		log.Printf("Preview: Using card from Unity frontend: %s", currentCard)
	} else {

		seed := GenerateUniqueSeed()
		deck := GenerateDeck(seed)
		currentCard = deck[0]
		log.Printf("Preview: Generated random card: %s", currentCard)
	}


	betOptions := GetBaseHiloOptions(currentCard)

	cardSource := "Random"
	if req.Card != "" {
		cardSource = "Unity"
	}
	log.Printf("Preview: Showing card %s (source: %s) with bet amount %.2f",
		currentCard, cardSource, req.BetAmount)

	return c.JSON(PreviewResponse{
		Status:      "success",
		Message:     "Card preview ready",
		CurrentCard: currentCard,
		BetOptions:  betOptions,
	})
}


func (rg *RouteGroup) PreviewSkipHandler(c *fiber.Ctx) error {
	var req PreviewSkipRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
		})
	}


	if req.ClientID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "client_id is required",
		})
	}
	if req.GameID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "game_id is required",
		})
	}
	if req.PlayerID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "player_id is required",
		})
	}
	if req.CurrentCard == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "current_card is required",
		})
	}


	seed := GenerateUniqueSeed()
	deck := GenerateDeck(seed)
	nextCard := deck[0]


	betOptions := GetBaseHiloOptions(nextCard)

	log.Printf("Preview Skip: Skipped from %s to %s", req.CurrentCard, nextCard)

	return c.JSON(PreviewSkipResponse{
		Status:      "success",
		Message:     fmt.Sprintf("Skipped to next card: %s", nextCard),
		CurrentCard: nextCard,
		BetOptions:  betOptions,
	})
}

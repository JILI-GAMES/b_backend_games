package magicaceoriginal

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"strings"
)


const (
	Denomination          = 1
	GoldenCardProbability = 0.05
	Reels                 = 5
	Rows                  = 4
	MinBet                = 20
)


var SymbolWeights = map[Symbol]float64{
	SymbolACE:     0.11,
	SymbolKING:    0.11,
	SymbolQUEEN:   0.11,
	SymbolJACK:    0.11,
	SymbolHeart:   0.12,
	SymbolSpade:   0.12,
	SymbolClub:    0.12,
	SymbolDiamond: 0.12,
	SymbolTarget:  0.01,
}


var Paytable = map[Symbol]map[int]float64{
	SymbolACE:     {3: 10, 4: 20, 5: 50},
	SymbolKING:    {3: 8, 4: 16, 5: 40},
	SymbolQUEEN:   {3: 6, 4: 12, 5: 30},
	SymbolJACK:    {3: 4, 4: 8, 5: 20},
	SymbolHeart:   {3: 2, 4: 4, 5: 10},
	SymbolSpade:   {3: 2, 4: 4, 5: 10},
	SymbolClub:    {3: 1, 4: 2, 5: 5},
	SymbolDiamond: {3: 1, 4: 2, 5: 5},
}


var BoomingMultipliers = []int{1, 2, 3, 5}


var BoomingMultipliersFreeSpins = []int{2, 4, 6, 10}


var BetAmountToMultiplier = map[float64]int{
	10: 1,
	15: 2,
	20: 3,
	250: 5,
}


var WaysToWin = generateWaysToWin()

func generateWaysToWin() [][]int {
	ways := make([][]int, 0, 1024)
	for r0 := 0; r0 < 4; r0++ {
		for r1 := 0; r1 < 4; r1++ {
			for r2 := 0; r2 < 4; r2++ {
				for r3 := 0; r3 < 4; r3++ {
					for r4 := 0; r4 < 4; r4++ {
						ways = append(ways, []int{r0, r1, r2, r3, r4})
					}
				}
			}
		}
	}
	return ways
}


func CountSuperJokers(jokerCards []JokerCard) int {
	count := 0
	for _, joker := range jokerCards {
		if joker.Mode == ModeSuperJoker {
			count++
		}
	}
	return count
}


func WeightedRandomSymbol(r *rand.Rand) Symbol {
	totalWeight := 0.0
	for _, weight := range SymbolWeights {
		totalWeight += weight
	}

	roll := r.Float64() * totalWeight
	currentWeight := 0.0
	for symbol, weight := range SymbolWeights {
		currentWeight += weight
		if roll <= currentWeight {
			return symbol
		}
	}
	return SymbolACE
}


func GenerateReelsWithWin(jokerCards []JokerCard, r *rand.Rand) ([][]string, SpecialSymbols) {
	var reels [][]string
	var specialSymbols SpecialSymbols


	for {
		reels = make([][]string, Reels)
		specialSymbols = SpecialSymbols{
			GoldenCards:   nil,
			JokerCards:    jokerCards,
			TargetSymbols: nil,
		}


		reelMap := make(map[Position]string)
		if jokerCards != nil {
			for _, joker := range jokerCards {
				pos := Position{Reel: joker.Position.Reel, Row: joker.Position.Row}
				reelMap[pos] = string(SymbolWild)
			}
		}


		for reel := 0; reel < Reels; reel++ {
			reels[reel] = make([]string, Rows)
			for row := 0; row < Rows; row++ {
				pos := Position{Reel: reel, Row: row}
				if symbol, exists := reelMap[pos]; exists {
					reels[reel][row] = symbol
					continue
				}

				symbol := WeightedRandomSymbol(r)

				if reel >= 1 && reel <= 3 && symbol != SymbolTarget && r.Float64() < GoldenCardProbability {
					specialSymbols.GoldenCards = append(specialSymbols.GoldenCards, pos)
					reels[reel][row] = fmt.Sprintf("golden_%s", string(symbol))
				} else {
					reels[reel][row] = string(symbol)
				}

				if symbol == SymbolTarget {
					specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
				}
			}
		}


		betMultiplier := 1
		totalWinnings, _ := CalculateWins(reels, betMultiplier, 1, jokerCards)
		if totalWinnings > 0 {
			break
		}
	}

	return reels, specialSymbols
}


func GenerateLossReels(jokerCards []JokerCard, r *rand.Rand) ([][]string, SpecialSymbols) {
	var reels [][]string
	var specialSymbols SpecialSymbols


	for {
		reels = make([][]string, Reels)
		specialSymbols = SpecialSymbols{
			GoldenCards:   nil,
			JokerCards:    jokerCards,
			TargetSymbols: nil,
		}


		reelMap := make(map[Position]string)
		if jokerCards != nil {
			for _, joker := range jokerCards {
				pos := Position{Reel: joker.Position.Reel, Row: joker.Position.Row}
				reelMap[pos] = string(SymbolWild)
			}
		}


		for reel := 0; reel < Reels; reel++ {
			reels[reel] = make([]string, Rows)
			for row := 0; row < Rows; row++ {
				pos := Position{Reel: reel, Row: row}
				if symbol, exists := reelMap[pos]; exists {
					reels[reel][row] = symbol
					continue
				}


				availableSymbols := []Symbol{
					SymbolACE, SymbolKING, SymbolQUEEN, SymbolJACK,
					SymbolHeart, SymbolSpade, SymbolClub, SymbolDiamond, SymbolTarget,
				}
				symbol := availableSymbols[r.Intn(len(availableSymbols))]


				if reel > 0 {
					previousSymbol := reels[reel-1][row]
					attempts := 0
					for string(symbol) == previousSymbol && attempts < 5 {
						symbol = availableSymbols[r.Intn(len(availableSymbols))]
						attempts++
					}
				}

				reels[reel][row] = string(symbol)

				if symbol == SymbolTarget {
					specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
				}
			}
		}


		totalWinnings, _ := CalculateWins(reels, 1, 1, jokerCards)
		if totalWinnings == 0 {
			break
		}
	}

	return reels, specialSymbols
}


func GenerateReelsForCascade(reels [][]string, winningPositions map[Position]bool, jokerCards []JokerCard, lastWinDetails []WinDetail, newlyCreatedJokerPositions map[Position]bool, r *rand.Rand) ([][]string, SpecialSymbols, []JokerCard) {

	newReels := make([][]string, Reels)
	for reel := 0; reel < Reels; reel++ {
		newReels[reel] = make([]string, Rows)
		copy(newReels[reel], reels[reel])
	}


	var remainingJokers []JokerCard
	for _, joker := range jokerCards {

		isNewlyCreated := newlyCreatedJokerPositions[joker.Position]

		if isNewlyCreated {

			remainingJokers = append(remainingJokers, joker)
			log.Printf("Joker at %d,%d was newly created - keeping for next cascade", joker.Position.Reel, joker.Position.Row)
			continue
		}


		wasInWin := false
		for _, win := range lastWinDetails {
			for _, pos := range win.Payline {
				if pos.Reel == joker.Position.Reel && pos.Row == joker.Position.Row {
					wasInWin = true
					log.Printf("Existing joker at %d,%d was in win - will be removed", joker.Position.Reel, joker.Position.Row)
					break
				}
			}
			if wasInWin {
				break
			}
		}

		if !wasInWin {

			remainingJokers = append(remainingJokers, joker)
			log.Printf("Existing joker at %d,%d was not in win - keeping", joker.Position.Reel, joker.Position.Row)
		} else {

			randomSymbol := WeightedRandomSymbol(r)
			for randomSymbol == SymbolWild || randomSymbol == SymbolTarget ||
				strings.HasPrefix(string(randomSymbol), "golden_") {
				randomSymbol = WeightedRandomSymbol(r)
			}
			newReels[joker.Position.Reel][joker.Position.Row] = string(randomSymbol)
			log.Printf("Existing joker at %d,%d was in win - replaced with %s", joker.Position.Reel, joker.Position.Row, randomSymbol)
		}
	}


	specialSymbols := SpecialSymbols{
		GoldenCards:   nil,
		JokerCards:    remainingJokers,
		TargetSymbols: nil,
	}


	jokerPositions := make(map[Position]bool)
	if remainingJokers != nil {
		for _, joker := range remainingJokers {
			jokerPositions[joker.Position] = true

			newReels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)
		}
	}


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			pos := Position{Reel: reel, Row: row}
			if newReels[reel][row] == string(SymbolTarget) && !winningPositions[pos] {
				specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
			}
		}
	}


	maxAttempts := 1000
	for attempts := 0; attempts < maxAttempts; attempts++ {

		specialSymbols.GoldenCards = nil


		for pos := range winningPositions {

			if jokerPositions[pos] {

				newReels[pos.Reel][pos.Row] = string(SymbolWild)
				continue
			}


			symbol := WeightedRandomSymbol(r)


			if pos.Reel >= 1 && pos.Reel <= 3 && symbol != SymbolTarget && r.Float64() < GoldenCardProbability {
				specialSymbols.GoldenCards = append(specialSymbols.GoldenCards, pos)
				newReels[pos.Reel][pos.Row] = fmt.Sprintf("golden_%s", string(symbol))
			} else {
				newReels[pos.Reel][pos.Row] = string(symbol)
			}


			if symbol == SymbolTarget {
				specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
			}
		}


		for _, joker := range remainingJokers {
			newReels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)
		}


		totalWinnings, _ := CalculateWins(newReels, 1, 1, remainingJokers)
		if totalWinnings > 0 {
			return newReels, specialSymbols, remainingJokers
		}
	}
	log.Printf("ERROR: Max attempts reached in GenerateReelsForCascade. Returning last generated reels.")
	return newReels, specialSymbols, remainingJokers
}


func GenerateLossForCascade(reels [][]string, winningPositions map[Position]bool, jokerCards []JokerCard, lastWinDetails []WinDetail, newlyCreatedJokerPositions map[Position]bool, r *rand.Rand) ([][]string, SpecialSymbols, []JokerCard) {
	newReels := make([][]string, Reels)
	for reel := 0; reel < Reels; reel++ {
		newReels[reel] = make([]string, Rows)
		copy(newReels[reel], reels[reel])
	}


	var remainingJokers []JokerCard
	for _, joker := range jokerCards {

		isNewlyCreated := newlyCreatedJokerPositions[joker.Position]

		if isNewlyCreated {

			remainingJokers = append(remainingJokers, joker)
			log.Printf("Joker at %d,%d was newly created - keeping for next cascade", joker.Position.Reel, joker.Position.Row)
			continue
		}


		wasInWin := false
		for _, win := range lastWinDetails {
			for _, pos := range win.Payline {
				if pos.Reel == joker.Position.Reel && pos.Row == joker.Position.Row {
					wasInWin = true
					log.Printf("Existing joker at %d,%d was in win - will be removed", joker.Position.Reel, joker.Position.Row)
					break
				}
			}
			if wasInWin {
				break
			}
		}

		if !wasInWin {

			remainingJokers = append(remainingJokers, joker)
			log.Printf("Existing joker at %d,%d was not in win - keeping", joker.Position.Reel, joker.Position.Row)
		} else {

			randomSymbol := WeightedRandomSymbol(r)
			for randomSymbol == SymbolWild || randomSymbol == SymbolTarget ||
				strings.HasPrefix(string(randomSymbol), "golden_") {
				randomSymbol = WeightedRandomSymbol(r)
			}
			newReels[joker.Position.Reel][joker.Position.Row] = string(randomSymbol)
			log.Printf("Existing joker at %d,%d was in win - replaced with %s", joker.Position.Reel, joker.Position.Row, randomSymbol)
		}
	}

	var specialSymbols SpecialSymbols
	specialSymbols.JokerCards = remainingJokers


	jokerPositions := make(map[Position]bool)
	if remainingJokers != nil {
		for _, joker := range remainingJokers {
			jokerPositions[joker.Position] = true
			newReels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)
		}
	}


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			pos := Position{Reel: reel, Row: row}
			if newReels[reel][row] == string(SymbolTarget) {
				specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
			}
		}
	}


	maxAttempts := 1000
	for attempts := 0; attempts < maxAttempts; attempts++ {
		specialSymbols.GoldenCards = nil


		for pos := range winningPositions {

			if jokerPositions[pos] {

				newReels[pos.Reel][pos.Row] = string(SymbolWild)
				continue
			}


			availableSymbols := []Symbol{
				SymbolACE, SymbolKING, SymbolQUEEN, SymbolJACK,
				SymbolHeart, SymbolSpade, SymbolClub, SymbolDiamond,
			}
			symbol := availableSymbols[r.Intn(len(availableSymbols))]


			if pos.Reel > 0 {
				adjacentSymbol := newReels[pos.Reel-1][pos.Row]
				attemptsAdj := 0
				for string(symbol) == adjacentSymbol && attemptsAdj < 3 {
					symbol = availableSymbols[r.Intn(len(availableSymbols))]
					attemptsAdj++
				}
			}

			newReels[pos.Reel][pos.Row] = string(symbol)

			if symbol == SymbolTarget {
				specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
			}
		}


		for _, joker := range remainingJokers {
			newReels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)
		}


		totalWinnings, _ := CalculateWins(newReels, 1, 1, remainingJokers)
		if totalWinnings == 0 {
			return newReels, specialSymbols, remainingJokers
		}
	}
	log.Printf("ERROR: Max attempts reached in GenerateLossForCascade. Returning last generated reels.")
	return newReels, specialSymbols, remainingJokers
}


func CalculateWins(reels [][]string, betMultiplier int, boomingMultiplier int, jokerCards []JokerCard) (float64, []WinDetail) {
	var winDetails []WinDetail
	seenWins := make(map[string]bool)


	for row0 := 0; row0 < Rows; row0++ {
		symbol := reels[0][row0]
		baseSymbol := symbol
		if strings.HasPrefix(symbol, "golden_") {
			baseSymbol = strings.TrimPrefix(symbol, "golden_")
		}
		if baseSymbol == string(SymbolTarget) {
			continue
		}


		initialPath := Path{
			Positions:   []Position{{Reel: 0, Row: row0}},
			Symbols:     []string{symbol},
			GoldenCards: nil,
		}
		if strings.HasPrefix(symbol, "golden_") {
			initialPath.GoldenCards = append(initialPath.GoldenCards, Position{Reel: 0, Row: row0})
		}


		paths := findAllPaths(reels, jokerCards, Symbol(baseSymbol), 0, row0, initialPath)


		longestPaths := filterLongestPaths(paths)


		for _, path := range longestPaths {

			var positions []string
			for _, pos := range path.Positions {
				positions = append(positions, fmt.Sprintf("%d,%d", pos.Reel, pos.Row))
			}
			winKey := strings.Join(positions, "|")
			if seenWins[winKey] {
				continue
			}
			seenWins[winKey] = true


			matchCount := len(path.Positions)
			if payoutMap, exists := Paytable[Symbol(baseSymbol)]; exists {
				if payout, found := payoutMap[matchCount]; found {
					payout = payout * Denomination * float64(betMultiplier) * float64(boomingMultiplier)

					payout = math.Round(payout*100) / 100


					winDetails = append(winDetails, WinDetail{
						Symbols:     path.Symbols,
						Payline:     path.Positions,
						Payout:      payout,
						GoldenCards: path.GoldenCards,
					})
				}
			}
		}
	}


	totalPayout := 0.0
	for _, win := range winDetails {
		totalPayout += win.Payout
	}

	return totalPayout, winDetails
}


func CountTargets(reels [][]string) (int, []Position) {
	count := 0
	var positions []Position
	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			if reels[reel][row] == string(SymbolTarget) {
				count++
				positions = append(positions, Position{Reel: reel, Row: row})
			}
		}
	}
	return count, positions
}


func TransformGoldenCards(reels [][]string, lastWinDetails []WinDetail, r *rand.Rand) []JokerCard {
	var newJokerCards []JokerCard
	occupiedPositions := make(map[Position]bool)


	transformed := make(map[Position]bool)

	for _, win := range lastWinDetails {

		paylinePositions := make(map[Position]bool)
		for _, p := range win.Payline {
			paylinePositions[p] = true
		}

		for _, pos := range win.GoldenCards {
			if transformed[pos] {
				continue
			}


			if !paylinePositions[pos] {
				continue
			}

			symbol := reels[pos.Reel][pos.Row]
			if !strings.HasPrefix(symbol, "golden_") {
				continue
			}

			log.Printf("TRANSFORM: Golden card at position %d,%d will be transformed to a joker", pos.Reel, pos.Row)


			roll := r.Intn(100)
			var mode string


			if roll < 20 {
				mode = ModeSuperJoker
			} else if roll < 30 {
				mode = ModeBigJoker
			} else {
				mode = ModeSmallJoker
			}

			joker := JokerCard{
				Position: pos,
				Mode:     mode,
			}

			newJokerCards = append(newJokerCards, joker)
			occupiedPositions[pos] = true
			transformed[pos] = true


			reels[pos.Reel][pos.Row] = string(SymbolWild)
			log.Printf("Created %s joker at position %d,%d", mode, pos.Reel, pos.Row)


			if mode == ModeBigJoker {

				const maxAttempts = 20
				var newReel, newRow int = -1, -1

				for attempt := 0; attempt < maxAttempts; attempt++ {
					candidateReel := r.Intn(Reels)
					candidateRow := r.Intn(Rows)
					candidatePos := Position{Reel: candidateReel, Row: candidateRow}


					if !occupiedPositions[candidatePos] {
						symbol := reels[candidateReel][candidateRow]
						if symbol != string(SymbolTarget) && !strings.HasPrefix(symbol, "golden_") {
							newReel, newRow = candidateReel, candidateRow
							break
						}
					}
				}


				if newReel != -1 && newRow != -1 {
					newPos := Position{Reel: newReel, Row: newRow}
					duplicateJoker := JokerCard{
						Position: newPos,
						Mode:     ModeBigJoker,
					}

					newJokerCards = append(newJokerCards, duplicateJoker)
					reels[newReel][newRow] = string(SymbolWild)
					occupiedPositions[newPos] = true

					log.Printf("Created duplicate Big Joker at position %d,%d", newReel, newRow)
				}
			}
		}
	}

	return newJokerCards
}


func UpdateBaseGameCollector(collector *BaseGameCollector, superJokerCount int) {
	if superJokerCount > 0 && !collector.IsActive {

		collector.CollectedCount += superJokerCount
		log.Printf("@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@Base game collector: Added %d Super Jokers, total collected: %d/5", superJokerCount, collector.CollectedCount)


		if collector.CollectedCount >= 5 {
			collector.IsActive = true
			collector.RemainingRounds = 3
			collector.CollectedCount = 5
			log.Printf("Base game collector ACTIVATED! 3 rounds of enhanced multipliers")
		}
	} else if superJokerCount > 0 && collector.IsActive {

		log.Printf("Base game collector already active, Super Jokers ignored")
	}
}


func UpdateBaseGameCollectorRounds(collector *BaseGameCollector, hasWins bool) {
	if collector.IsActive && collector.RemainingRounds > 0 && hasWins {
		collector.RemainingRounds--
		log.Printf("Base game collector: Round used, remaining: %d", collector.RemainingRounds)

		if collector.RemainingRounds <= 0 {

			collector.IsActive = false
			collector.CollectedCount = 0
			collector.RemainingRounds = 0
			log.Printf("Base game collector EXPIRED - completely reset")
		}
	}
}


func UpdateFreeSpinsCollector(collector *FreeSpinsCollector, superJokerCount int, extraBetEnabled bool) {
	if superJokerCount > 0 {

		if extraBetEnabled {
			collector.MaxUpgrades = 999
		} else {
			collector.MaxUpgrades = 10
		}


		if collector.UpgradeCount < collector.MaxUpgrades {
			newUpgradeCount := collector.UpgradeCount + superJokerCount
			if newUpgradeCount > collector.MaxUpgrades {
				newUpgradeCount = collector.MaxUpgrades
			}

			actualUpgrades := newUpgradeCount - collector.UpgradeCount
			collector.UpgradeCount = newUpgradeCount

			log.Printf("********************Free spins collector: Added %d upgrades, total: %d/%d", actualUpgrades, collector.UpgradeCount, collector.MaxUpgrades)
		} else {
			log.Printf("Free spins collector: Max upgrades reached (%d), Super Jokers ignored", collector.MaxUpgrades)
		}
	}
}


func ResetFreeSpinsCollector(collector *FreeSpinsCollector) {
	collector.UpgradeCount = 0
	collector.MaxUpgrades = 10
	log.Printf("Free spins collector RESET for base game")
}


func GetBoomingMultiplier(cascadeCount int, gameMode string, baseGameCollector BaseGameCollector, freeSpinsCollector FreeSpinsCollector) int {
	index := cascadeCount - 1
	if index < 0 {
		index = 0
	}

	var multipliers []int

	if gameMode == "freeSpins" {

		multipliers = make([]int, len(BoomingMultipliersFreeSpins))
		copy(multipliers, BoomingMultipliersFreeSpins)


		for i := range multipliers {
			multipliers[i] += freeSpinsCollector.UpgradeCount
		}
	} else {

		multipliers = make([]int, len(BoomingMultipliers))
		copy(multipliers, BoomingMultipliers)


		if baseGameCollector.IsActive {
			for i := range multipliers {
				multipliers[i] += 1
			}
		}
	}

	if index < len(multipliers) {
		return multipliers[index]
	} else {

		return multipliers[len(multipliers)-1]
	}
}


type Path struct {
	Positions   []Position
	Symbols     []string
	GoldenCards []Position
}


func findAllPaths(reels [][]string, jokerCards []JokerCard, symbol Symbol, currentReel, currentRow int, currentPath Path) []Path {
	var paths []Path


	if currentReel == Reels-1 {
		if len(currentPath.Positions) >= 3 {
			paths = append(paths, currentPath)
		}
		return paths
	}


	nextReel := currentReel + 1
	for nextRow := 0; nextRow < Rows; nextRow++ {
		nextPos := Position{Reel: nextReel, Row: nextRow}
		nextSymbol := reels[nextReel][nextRow]


		isJoker := false
		if jokerCards != nil {
			for _, joker := range jokerCards {
				if joker.Position.Reel == nextReel && joker.Position.Row == nextRow {
					nextSymbol = string(SymbolWild)
					isJoker = true
					break
				}
			}
		}


		baseNextSymbol := nextSymbol
		if strings.HasPrefix(nextSymbol, "golden_") {
			baseNextSymbol = strings.TrimPrefix(nextSymbol, "golden_")
		}
		if baseNextSymbol == string(symbol) || nextSymbol == string(SymbolWild) || (isJoker && string(symbol) != string(SymbolTarget)) {
			newPath := Path{
				Positions:   append([]Position{}, currentPath.Positions...),
				Symbols:     append([]string{}, currentPath.Symbols...),
				GoldenCards: append([]Position{}, currentPath.GoldenCards...),
			}
			newPath.Positions = append(newPath.Positions, nextPos)
			newPath.Symbols = append(newPath.Symbols, nextSymbol)
			if strings.HasPrefix(nextSymbol, "golden_") {
				newPath.GoldenCards = append(newPath.GoldenCards, nextPos)
			}
			subPaths := findAllPaths(reels, jokerCards, symbol, nextReel, nextRow, newPath)
			paths = append(paths, subPaths...)
		}
	}


	if len(currentPath.Positions) >= 3 {
		paths = append(paths, currentPath)
	}

	return paths
}


func filterLongestPaths(paths []Path) []Path {
	if len(paths) == 0 {
		return nil
	}


	maxLength := 0
	for _, path := range paths {
		if len(path.Positions) > maxLength {
			maxLength = len(path.Positions)
		}
	}


	var longestPaths []Path
	for _, path := range paths {
		if len(path.Positions) == maxLength {
			longestPaths = append(longestPaths, path)
		}
	}

	return longestPaths
}

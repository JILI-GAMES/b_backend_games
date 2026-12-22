package magicace

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"strings"
	"time"
)


const (
	Denomination          = 1
	GoldenCardProbability = 0.05
	Reels                 = 5
	Rows                  = 4
	MinBet                = 20
)


var SymbolWeights = map[Symbol]float64{
	SymbolACE:     0.1,
	SymbolKING:    0.1,
	SymbolQUEEN:   0.1,
	SymbolJACK:    0.1,
	SymbolHeart:   0.1,
	SymbolSpade:   0.1,
	SymbolClub:    0.1,
	SymbolDiamond: 0.1,
	SymbolScatter: 0.04,
}


var globalRand = rand.New(rand.NewSource(time.Now().UnixNano()))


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


var (
	BoomingMultipliers                  = []int{1, 2, 3, 5}
	BoomingMultipliersFreeSpins         = []int{2, 4, 6, 10}
	BoomingMultipliersExtraBet          = []int{1, 2, 3}
	BoomingMultipliersFreeSpinsExtraBet = []int{2, 4, 6}
)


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

				if reel >= 1 && reel <= 3 && symbol != SymbolScatter && r.Float64() < GoldenCardProbability {
					specialSymbols.GoldenCards = append(specialSymbols.GoldenCards, pos)
					reels[reel][row] = fmt.Sprintf("golden_%s", string(symbol))
				} else {
					reels[reel][row] = string(symbol)
				}

				if symbol == SymbolScatter {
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
					SymbolHeart, SymbolSpade, SymbolClub, SymbolDiamond,
				}
				symbol := availableSymbols[r.Intn(len(availableSymbols))]

				if reel > 0 {
					previousSymbol := reels[reel-1][row]
					for {
						symbol = availableSymbols[r.Intn(len(availableSymbols))]
						if string(symbol) != previousSymbol {
							break
						}
					}
				}
				reels[reel][row] = string(symbol)
			}
		}


		totalWinnings, _ := CalculateWins(reels, 1, 1, jokerCards)
		if totalWinnings == 0 {
			break
		}
	}

	return reels, specialSymbols
}


func GenerateReelsForCascade(reels [][]string, winningPositions map[Position]bool, jokerCards []JokerCard, r *rand.Rand) ([][]string, SpecialSymbols) {

	newReels := make([][]string, Reels)
	for reel := 0; reel < Reels; reel++ {
		newReels[reel] = make([]string, Rows)
		copy(newReels[reel], reels[reel])
	}

	log.Printf("NEW REELS ENTRY: %v", newReels)


	specialSymbols := SpecialSymbols{
		GoldenCards:      nil,
		JokerCards:       jokerCards,
		TargetSymbols:    nil,
		NewTargetSymbols: nil,
	}


	jokerPositions := make(map[Position]bool)
	if jokerCards != nil {
		for _, joker := range jokerCards {
			jokerPositions[joker.Position] = true

			newReels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)
		}
	}


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			pos := Position{Reel: reel, Row: row}
			if newReels[reel][row] == string(SymbolScatter) && !winningPositions[pos] {
				specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
			}
		}
	}


	for {

		specialSymbols.GoldenCards = nil
		specialSymbols.NewTargetSymbols = nil


		for pos := range winningPositions {

			if jokerPositions[pos] {
				continue
			}


			var symbol Symbol
			for {
				symbol = WeightedRandomSymbol(r)
				if symbol != SymbolWild && symbol != SymbolScatter && !strings.HasPrefix(string(symbol), "golden_") {
					break
				}
			}

			if pos.Reel >= 1 && pos.Reel <= 3 && r.Float64() < GoldenCardProbability {
				specialSymbols.GoldenCards = append(specialSymbols.GoldenCards, pos)
				newReels[pos.Reel][pos.Row] = fmt.Sprintf("golden_%s", string(symbol))
			} else {
				newReels[pos.Reel][pos.Row] = string(symbol)
			}


			if symbol == SymbolScatter {
				specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
				specialSymbols.NewTargetSymbols = append(specialSymbols.NewTargetSymbols, pos)
			}
		}


		totalWinnings, _ := CalculateWins(newReels, 1, 1, jokerCards)
		if totalWinnings > 0 {
			break
		}
	}
	log.Printf("NEW REELS EXIT: %v", newReels)

	return newReels, specialSymbols
}


func GenerateLossForCascade(reels [][]string, winningPositions map[Position]bool, jokerCards []JokerCard, r *rand.Rand) ([][]string, SpecialSymbols) {
	newReels := make([][]string, Reels)
	for reel := 0; reel < Reels; reel++ {
		newReels[reel] = make([]string, Rows)
		copy(newReels[reel], reels[reel])
	}

	var specialSymbols SpecialSymbols
	specialSymbols.JokerCards = jokerCards


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			pos := Position{Reel: reel, Row: row}
			if newReels[reel][row] == string(SymbolScatter) {
				specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
			}
		}
	}


	for {
		specialSymbols.GoldenCards = nil
		specialSymbols.NewTargetSymbols = nil


		for pos := range winningPositions {

			isJoker := false
			if jokerCards != nil {
				for _, joker := range jokerCards {
					if joker.Position.Reel == pos.Reel && joker.Position.Row == pos.Row {
						isJoker = true
						break
					}
				}
			}
			if isJoker {
				continue
			}


			availableSymbols := []Symbol{
				SymbolACE, SymbolKING, SymbolQUEEN, SymbolJACK,
				SymbolHeart, SymbolSpade, SymbolClub, SymbolDiamond,
			}
			symbol := availableSymbols[r.Intn(len(availableSymbols))]

			if pos.Reel > 0 {
				previousSymbol := newReels[pos.Reel-1][pos.Row]
				for _, joker := range jokerCards {
					if joker.Position.Reel == pos.Reel-1 && joker.Position.Row == pos.Row {
						previousSymbol = string(SymbolWild)
						break
					}
				}
				for {
					symbol = availableSymbols[r.Intn(len(availableSymbols))]
					if string(symbol) != previousSymbol {
						break
					}
				}
			}
			newReels[pos.Reel][pos.Row] = string(symbol)
		}


		totalWinnings, _ := CalculateWins(newReels, 1, 1, jokerCards)
		if totalWinnings == 0 {
			break
		}
	}

	return newReels, specialSymbols
}


func GenerateLossForCascadePreservingJokers(reels [][]string, winningPositions map[Position]bool, jokerCards []JokerCard, r *rand.Rand) ([][]string, SpecialSymbols, bool) {
	newReels := make([][]string, Reels)
	for reel := 0; reel < Reels; reel++ {
		newReels[reel] = make([]string, Rows)
		copy(newReels[reel], reels[reel])
	}

	var specialSymbols SpecialSymbols
	specialSymbols.JokerCards = jokerCards


	jokerPositions := make(map[Position]bool)
	if jokerCards != nil {
		for _, joker := range jokerCards {
			jokerPositions[joker.Position] = true

			newReels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)
		}
	}


	specialSymbols.TargetSymbols = nil
	specialSymbols.NewTargetSymbols = nil


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			if newReels[reel][row] == string(SymbolScatter) {
				pos := Position{Reel: reel, Row: row}

				if winningPositions[pos] {
					specialSymbols.NewTargetSymbols = append(specialSymbols.NewTargetSymbols, pos)
				}

				specialSymbols.TargetSymbols = append(specialSymbols.TargetSymbols, pos)
			}
		}
	}


	maxAttempts := 100
	attempts := 0

	for attempts < maxAttempts {
		attempts++
		specialSymbols.GoldenCards = nil
		specialSymbols.NewTargetSymbols = nil


		for pos := range winningPositions {

			if jokerPositions[pos] {
				continue
			}


			availableSymbols := []Symbol{
				SymbolACE, SymbolKING, SymbolQUEEN, SymbolJACK,
				SymbolHeart, SymbolSpade, SymbolClub, SymbolDiamond, SymbolScatter,
			}

			hasNearbyJoker := false
			if jokerCards != nil {
				for _, joker := range jokerCards {
					if (joker.Position.Reel == pos.Reel-1 || joker.Position.Reel == pos.Reel+1) &&
						(joker.Position.Row == pos.Row) {
						hasNearbyJoker = true
						break
					}
				}
			}

			if hasNearbyJoker {

				symbolsToTry := make([]Symbol, len(availableSymbols))
				copy(symbolsToTry, availableSymbols)
				r.Shuffle(len(symbolsToTry), func(i, j int) { symbolsToTry[i], symbolsToTry[j] = symbolsToTry[j], symbolsToTry[i] })

				foundNonMatchingSymbol := false
				for _, trySymbol := range symbolsToTry {
					newReels[pos.Reel][pos.Row] = string(trySymbol)
					tempWinnings, _ := CalculateWins(newReels, 1, 1, jokerCards)
					if tempWinnings == 0 {
						foundNonMatchingSymbol = true
						break
					}
				}

				if !foundNonMatchingSymbol {
					newReels[pos.Reel][pos.Row] = string(availableSymbols[r.Intn(len(availableSymbols))])
				}
			} else {
				newReels[pos.Reel][pos.Row] = string(availableSymbols[r.Intn(len(availableSymbols))])
			}
		}


		totalWinnings, _ := CalculateWins(newReels, 1, 1, jokerCards)
		if totalWinnings == 0 {
			log.Printf("LOSS GENERATED: Successfully created loss after %d attempts", attempts)
			return newReels, specialSymbols, false
		}
	}


	log.Printf("✅✅✅✅WIN ACCEPTED: Could not generate loss after %d attempts, accepting natural win", maxAttempts)


	for reel := 0; reel < Reels; reel++ {
		copy(newReels[reel], reels[reel])
	}


	if jokerCards != nil {
		for _, joker := range jokerCards {
			newReels[joker.Position.Reel][joker.Position.Row] = string(SymbolWild)
		}
	}

	return newReels, specialSymbols, true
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
		if baseSymbol == string(SymbolScatter) {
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


func CountScatters(reels [][]string) (int, []Position) {
	count := 0
	var positions []Position
	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			if reels[reel][row] == string(SymbolScatter) {
				count++
				positions = append(positions, Position{Reel: reel, Row: row})
			}
		}
	}
	return count, positions
}


func countGoldenCards(winDetails []WinDetail) int {
	count := 0
	for _, win := range winDetails {
		count += len(win.GoldenCards)
	}
	return count
}


func TransformGoldenCards(reels [][]string, lastWinDetails []WinDetail, existingJokerCards []JokerCard, r *rand.Rand) []JokerCard {
	log.Printf("TransformGoldenCards: Examining %d golden cards from %d win details",
		countGoldenCards(lastWinDetails), len(lastWinDetails))

	var newJokerCards []JokerCard
	occupiedPositions := make(map[Position]bool)


	if existingJokerCards != nil {
		for _, joker := range existingJokerCards {
			occupiedPositions[joker.Position] = true
			log.Printf("Existing joker at position %d,%d marked as occupied",
				joker.Position.Reel, joker.Position.Row)
		}
	}


	for reel := 0; reel < Reels; reel++ {
		for row := 0; row < Rows; row++ {
			symbol := reels[reel][row]
			if strings.Contains(symbol, "wild") || symbol == string(SymbolScatter) {
				occupiedPositions[Position{Reel: reel, Row: row}] = true
				if strings.HasPrefix(symbol, "golden_") {
					log.Printf("Golden card at position %d,%d marked as occupied", reel, row)
				}
			}
		}
	}


	transformed := make(map[Position]bool)

	for winIndex, win := range lastWinDetails {
		log.Printf("Processing win #%d with %d golden cards", winIndex, len(win.GoldenCards))


		paylinePositions := make(map[Position]bool)
		for _, p := range win.Payline {
			paylinePositions[p] = true
			log.Printf("Payline includes position %d,%d", p.Reel, p.Row)
		}

		for _, pos := range win.GoldenCards {
			log.Printf("Checking golden card at position %d,%d", pos.Reel, pos.Row)

			if transformed[pos] {
				log.Printf("Position %d,%d already transformed - skipping", pos.Reel, pos.Row)
				continue
			}


			if !paylinePositions[pos] {
				log.Printf("Position %d,%d not in current payline - skipping", pos.Reel, pos.Row)
				continue
			}

			symbol := reels[pos.Reel][pos.Row]
			log.Printf("Symbol at position %d,%d is %s", pos.Reel, pos.Row, symbol)

			if !strings.HasPrefix(symbol, "golden_") {
				log.Printf("Symbol %s is not a golden card - skipping", symbol)
				continue
			}


			if occupiedPositions[pos] {
				log.Printf("Position %d,%d already occupied - skipping", pos.Reel, pos.Row)
				continue
			}

			log.Printf("TRANSFORM: Golden card at position %d,%d will be transformed to a joker", pos.Reel, pos.Row)


			roll := r.Intn(100)
			var mode string
			var remainingRounds int


			if roll < 20 {
				mode = ModeSuperJoker
				remainingRounds = 3
				log.Printf("Selected Super Joker (roll: %d)", roll)
			} else if roll < 30 {
				mode = ModeBigJoker
				remainingRounds = 1
				log.Printf("Selected Big Joker (roll: %d)", roll)
			} else {
				mode = ModeSmallJoker
				remainingRounds = 1
				log.Printf("Selected Small Joker (roll: %d)", roll)
			}

			joker := JokerCard{
				Position:        pos,
				Mode:            mode,
				RemainingRounds: remainingRounds,
			}

			newJokerCards = append(newJokerCards, joker)
			occupiedPositions[pos] = true
			transformed[pos] = true


			reels[pos.Reel][pos.Row] = string(SymbolWild)
			log.Printf("Replaced golden_%s with wild at position %d,%d",
				strings.TrimPrefix(symbol, "golden_"), pos.Reel, pos.Row)


			if mode == ModeBigJoker {

				const maxAttempts = 20
				var newReel, newRow int = -1, -1

				for attempt := 0; attempt < maxAttempts; attempt++ {

					candidateReel := r.Intn(4) + 1
					candidateRow := r.Intn(Rows)
					candidatePos := Position{Reel: candidateReel, Row: candidateRow}


					if !occupiedPositions[candidatePos] {
						symbol := reels[candidateReel][candidateRow]
						if symbol != string(SymbolScatter) && !strings.HasPrefix(symbol, "golden_") {
							newReel, newRow = candidateReel, candidateRow
							break
						}
					}
				}


				if newReel != -1 && newRow != -1 {
					newPos := Position{Reel: newReel, Row: newRow}
					duplicateJoker := JokerCard{
						Position:        newPos,
						Mode:            ModeBigJoker,
						RemainingRounds: remainingRounds,
					}

					newJokerCards = append(newJokerCards, duplicateJoker)
					reels[newReel][newRow] = string(SymbolWild)
					occupiedPositions[newPos] = true

					log.Printf("Created duplicate Big Joker at position %d,%d",
						newReel, newRow)
				} else {
					log.Printf("Could not find position for duplicate Big Joker after %d attempts",
						maxAttempts)
				}
			}
		}
	}

	log.Printf("TransformGoldenCards: Created %d new joker cards", len(newJokerCards))
	return newJokerCards
}


func getRandomPosition(reels [][]string, r *rand.Rand, excludeReel, excludeRow int, occupiedPositions map[Position]bool) (int, int) {

	maxAttempts := 100
	attempts := 0

	for attempts < maxAttempts {
		attempts++
		reel := r.Intn(Reels)
		row := r.Intn(Rows)
		pos := Position{Reel: reel, Row: row}
		symbol := reels[reel][row]
		if (reel != excludeReel || row != excludeRow) &&
			!occupiedPositions[pos] &&
			symbol != string(SymbolScatter) &&
			!strings.HasPrefix(symbol, "golden_") {
			return reel, row
		}
	}


	log.Printf("Warning: Could not find suitable random position after %d attempts", maxAttempts)
	return -1, -1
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
		if baseNextSymbol == string(symbol) || nextSymbol == string(SymbolWild) || (isJoker && string(symbol) != string(SymbolScatter)) {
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

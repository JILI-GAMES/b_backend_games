package opensesame2

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"strings"
	"sync"
	"time"
)


const (
	Denomination       = 0.01
	Reels              = 5
	Rows               = 3
	CreditMultiplier   = 60
	MinFreeSpins       = 5
	MaxFreeSpins       = 15
	MinFreeSpinMult    = 2
	MaxFreeSpinMult    = 6
	MinExtraFreeSpins  = 2
	MaxExtraFreeSpins  = 10
	MinExtraMultiplier = 1
	MaxExtraMultiplier = 5
	MaxTotalFreeSpins  = 250
)


var SymbolWeights = map[Symbol]float64{
	SymbolWoman:      0.05,
	SymbolMan:        0.08,
	SymbolHorse:      0.08,
	SymbolPottery:    0.08,
	SymbolA:          0.09,
	SymbolK:          0.09,
	SymbolQ:          0.11,
	SymbolJ:          0.11,
	Symbol10:         0.11,
	Symbol9:          0.11,
	SymbolWild:       0.05,
	SymbolScatter:    0.06,
	SymbolFreeSpins:  0.05,
	SymbolMysteryBox: 0.04,
}


var Paytable = map[Symbol]map[int]int{
	SymbolWoman:   {3: 60, 4: 200, 5: 360},
	SymbolMan:     {3: 30, 4: 100, 5: 200},
	SymbolHorse:   {3: 24, 4: 48, 5: 120},
	SymbolPottery: {3: 24, 4: 48, 5: 120},
	SymbolA:       {3: 18, 4: 30, 5: 80},
	SymbolK:       {3: 18, 4: 30, 5: 80},
	SymbolQ:       {3: 18, 4: 24, 5: 72},
	SymbolJ:       {3: 18, 4: 24, 5: 72},
	Symbol10:      {3: 18, 4: 24, 5: 60},
	Symbol9:       {3: 18, 4: 24, 5: 60},
	SymbolScatter: {3: 2, 4: 10, 5: 40},
}


const (
	FreeSpinCombinationPayout   = 2
	MysteryBoxCombinationPayout = 5
)


var BetAmountMap = map[float64]int{
	0.6:  1,
	1.2:  2,
	3.0:  5,
	6.0:  10,
	15.0: 25,
}


var ChestOptions = []int{5, 8, 10, 15}


var LampOptions = []int{2, 3, 4, 5, 6}


var TreasureMultiplierOptions = []int{1, 2, 3, 4, 5}
var TreasureFreeSpinOptions = []int{2, 4, 6, 8, 10}


var WaysToWin = generateWaysToWin()

func generateWaysToWin() [][]int {
	ways := make([][]int, 0, 243)
	for r0 := 0; r0 < 3; r0++ {
		for r1 := 0; r1 < 3; r1++ {
			for r2 := 0; r2 < 3; r2++ {
				for r3 := 0; r3 < 3; r3++ {
					for r4 := 0; r4 < 3; r4++ {
						ways = append(ways, []int{r0, r1, r2, r3, r4})
					}
				}
			}
		}
	}
	return ways
}


func generateReelWithConstraints(r *rand.Rand, reelIndex int, isFreeSpin bool) []string {
	reel := make([]string, Rows)


	hasSpecialSymbol := false
	hasScatterSymbol := false
	specialSymbolPosition := -1
	scatterSymbolPosition := -1

	log.Println("has scatter symbol: ", hasScatterSymbol)
	log.Println("has special symbol: ", hasSpecialSymbol)


	if reelIndex <= 2 {

		if r.Float64() < SymbolWeights[SymbolFreeSpins] {
			specialSymbolPosition = r.Intn(Rows)
			reel[specialSymbolPosition] = string(SymbolFreeSpins)
			hasSpecialSymbol = true
			log.Printf("Placed Free Spin symbol on reel %d at position %d", reelIndex, specialSymbolPosition)
		}
	}


	if reelIndex == 2 && !hasSpecialSymbol && !isFreeSpin {

		if r.Float64() < SymbolWeights[SymbolMysteryBox] {
			specialSymbolPosition = r.Intn(Rows)
			reel[specialSymbolPosition] = string(SymbolMysteryBox)
			hasSpecialSymbol = true
			log.Printf("Placed Mystery Box symbol on reel %d at position %d", reelIndex, specialSymbolPosition)
		}
	}


	if !hasSpecialSymbol {

		if r.Float64() < SymbolWeights[SymbolScatter] {
			scatterSymbolPosition = r.Intn(Rows)
			reel[scatterSymbolPosition] = string(SymbolScatter)
			hasScatterSymbol = true
			log.Printf("Placed Scatter symbol on reel %d at position %d", reelIndex, scatterSymbolPosition)
		}
	}


	for row := 0; row < Rows; row++ {
		if reel[row] != "" {
			continue
		}


		totalWeight := 0.0
		availableSymbols := make(map[Symbol]float64)

		for symbol, weight := range SymbolWeights {

			if symbol == SymbolFreeSpins || symbol == SymbolMysteryBox || symbol == SymbolScatter {
				continue
			}

			if symbol == SymbolWild && reelIndex < 1 {
				continue
			}
			availableSymbols[symbol] = weight
			totalWeight += weight
		}


		roll := r.Float64() * totalWeight
		currentWeight := 0.0
		selectedSymbol := SymbolA

		for symbol, weight := range availableSymbols {
			currentWeight += weight
			if roll <= currentWeight {
				selectedSymbol = symbol
				break
			}
		}

		reel[row] = string(selectedSymbol)
	}

	return reel
}


func GenerateReelsWithWin(isFreeSpin bool) [][]string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var reels [][]string


	for {
		reels = make([][]string, Reels)
		for reel := 0; reel < Reels; reel++ {
			reels[reel] = generateReelWithConstraints(r, reel, isFreeSpin)
		}


		totalWinnings, _, _, _, _, _, _ := CalculateWins(reels, 1, 1, 1, false, false)
		if totalWinnings > 0 {
			log.Printf("Generated reels with win: %v", reels)
			break
		}
	}

	return reels
}


func GenerateLossReels(isFreeSpin bool) [][]string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var reels [][]string


	for {
		reels = make([][]string, Reels)
		for reel := 0; reel < Reels; reel++ {
			reels[reel] = generateReelWithConstraints(r, reel, isFreeSpin)
		}


		totalWinnings, _, _, _, _, _, _ := CalculateWins(reels, 1, 1, 1, false, false)
		if totalWinnings == 0 {
			log.Printf("Generated reels with no wins: %v", reels)
			break
		}
	}

	return reels
}


func CheckCombinationPayouts(reels [][]string, betMultiplier int) (float64, string, []Position) {

	hasFreeSpinReel1 := false
	var freeSpinReel1Pos Position
	for row := 0; row < Rows; row++ {
		if reels[0][row] == string(SymbolFreeSpins) {
			hasFreeSpinReel1 = true
			freeSpinReel1Pos = Position{Reel: 0, Row: row}
			break
		}
	}


	hasFreeSpinReel2 := false
	var freeSpinReel2Pos Position
	for row := 0; row < Rows; row++ {
		if reels[1][row] == string(SymbolFreeSpins) {
			hasFreeSpinReel2 = true
			freeSpinReel2Pos = Position{Reel: 1, Row: row}
			break
		}
	}


	hasFreeSpinReel3 := false
	hasMysteryBoxReel3 := false
	var reel3Pos Position
	for row := 0; row < Rows; row++ {
		if reels[2][row] == string(SymbolFreeSpins) {
			hasFreeSpinReel3 = true
			reel3Pos = Position{Reel: 2, Row: row}
			break
		} else if reels[2][row] == string(SymbolMysteryBox) {
			hasMysteryBoxReel3 = true
			reel3Pos = Position{Reel: 2, Row: row}
			break
		}
	}


	totalBetAmount := float64(betMultiplier*CreditMultiplier) * Denomination


	if hasFreeSpinReel1 && hasFreeSpinReel2 && hasMysteryBoxReel3 {
		payout := float64(MysteryBoxCombinationPayout) * totalBetAmount
		payout = math.Round(payout*100) / 100
		positions := []Position{freeSpinReel1Pos, freeSpinReel2Pos, reel3Pos}
		log.Printf("Mystery Box combination payout: 2 Free Spins + 1 Mystery Box = %v credits × %v = %v",
			MysteryBoxCombinationPayout, totalBetAmount, payout)
		return payout, "MysteryBoxCombination", positions
	}


	if hasFreeSpinReel1 && hasFreeSpinReel2 && hasFreeSpinReel3 {
		payout := float64(FreeSpinCombinationPayout) * totalBetAmount
		payout = math.Round(payout*100) / 100
		positions := []Position{freeSpinReel1Pos, freeSpinReel2Pos, reel3Pos}
		log.Printf("Free Spin combination payout: 3 Free Spins = %v credits × %v = %v",
			FreeSpinCombinationPayout, totalBetAmount, payout)
		return payout, "FreeSpinCombination", positions
	}


	return 0, "", []Position{}
}


func CalculateWins(reels [][]string, betMultiplier int, freeSpinMultiplier int, extraMultiplier int, isFreeSpin bool, isExtraFreeSpin bool) (float64, []WinDetail, float64, float64, string, []Position, []Position) {
	totalPayout := 0.0
	var winDetails []WinDetail
	scatterPayout := 0.0
	combinationPayout := 0.0
	combinationType := ""
	var combinationPositions []Position


	uniqueWins := make(map[string]WinDetail)

	seenCombinations := make(map[string]map[int]bool)
	var winsMu sync.Mutex


	const maxWorkers = 50
	jobs := make(chan struct {
		wayIndex int
		way      []int
	}, len(WaysToWin))
	results := make(chan WinDetail, len(WaysToWin))
	var wg sync.WaitGroup


	for w := 0; w < maxWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				way := job.way


				symbols := make([]string, 0, 5)
				payline := make([]Position, 0, 5)

				for reel, row := range way {
					symbol := reels[reel][row]
					symbols = append(symbols, symbol)
					pos := Position{Reel: reel, Row: row}
					payline = append(payline, pos)
				}


				firstSymbol := symbols[0]
				if firstSymbol == string(SymbolScatter) ||
					firstSymbol == string(SymbolFreeSpins) ||
					firstSymbol == string(SymbolMysteryBox) {
					continue
				}

				matchCount := 1
				for i := 1; i < len(symbols); i++ {
					currentSymbol := symbols[i]
					if currentSymbol == firstSymbol || currentSymbol == string(SymbolWild) {
						matchCount++
					} else {
						break
					}
				}

				if matchCount >= 3 {

					effectiveMultiplier := 1
					if (isFreeSpin || isExtraFreeSpin) && (firstSymbol != string(SymbolWoman) || matchCount < 5) {
						effectiveMultiplier = freeSpinMultiplier


						if isExtraFreeSpin {
							effectiveMultiplier *= extraMultiplier
						}
					}


					payoutValue, exists := Paytable[Symbol(firstSymbol)][matchCount]
					if !exists {
						continue
					}


					payout := float64(payoutValue) * float64(betMultiplier) * float64(effectiveMultiplier) * Denomination
					payout = math.Round(payout*100) / 100
					win := WinDetail{
						Symbol:    firstSymbol,
						Count:     matchCount,
						Payout:    payout,
						Positions: payline[:matchCount],
					}
					results <- win
				}
			}
		}()
	}


	for wayIndex, way := range WaysToWin {
		jobs <- struct {
			wayIndex int
			way      []int
		}{wayIndex: wayIndex, way: way}
	}
	close(jobs)


	go func() {
		wg.Wait()
		close(results)
	}()


	for win := range results {
		if len(win.Positions) < 3 {
			continue
		}


		startKey := fmt.Sprintf("%s|%d,%d",
			win.Symbol,
			win.Positions[0].Reel, win.Positions[0].Row)


		var pathKey strings.Builder
		pathKey.WriteString(win.Symbol)
		for _, pos := range win.Positions {
			pathKey.WriteString(fmt.Sprintf("|%d,%d", pos.Reel, pos.Row))
		}

		winsMu.Lock()


		if _, exists := seenCombinations[startKey]; !exists {
			seenCombinations[startKey] = make(map[int]bool)
		}


		longerMatchExists := false
		for count := range seenCombinations[startKey] {
			if count > win.Count {
				longerMatchExists = true
				break
			}
		}

		if !longerMatchExists {

			for count := range seenCombinations[startKey] {
				if count < win.Count {
					delete(seenCombinations[startKey], count)


					for existingPathKey, existingWin := range uniqueWins {
						if existingWin.Symbol == win.Symbol &&
							existingWin.Positions[0].Reel == win.Positions[0].Reel &&
							existingWin.Positions[0].Row == win.Positions[0].Row &&
							existingWin.Count < win.Count {
							delete(uniqueWins, existingPathKey)
						}
					}
				}
			}


			seenCombinations[startKey][win.Count] = true


			uniqueWins[pathKey.String()] = win
		}

		winsMu.Unlock()
	}


	winsMu.Lock()
	for _, win := range uniqueWins {
		effectiveMultiplier := 1
		if (isFreeSpin || isExtraFreeSpin) && (win.Symbol != string(SymbolWoman) || win.Count < 5) {
			effectiveMultiplier = freeSpinMultiplier


			if isExtraFreeSpin {
				effectiveMultiplier *= extraMultiplier
			}
		}

		log.Printf("Calculating payout: symbol=%s, matchCount=%d, betMultiplier=%d, effectiveMultiplier=%d, payout=%v",
			win.Symbol, win.Count, betMultiplier, effectiveMultiplier, win.Payout)

		totalPayout += win.Payout
		totalPayout = math.Round(totalPayout*100) / 100
		winDetails = append(winDetails, win)
	}
	winsMu.Unlock()


	scatterPositions := GetSymbolPositions(reels, string(SymbolScatter))
	scatterCount := len(scatterPositions)
	if scatterCount >= 3 {

		scatterPayValue := float64(Paytable[SymbolScatter][scatterCount])
		totalBetAmount := float64(betMultiplier*CreditMultiplier) * Denomination
		scatterPayout = scatterPayValue * totalBetAmount
		scatterPayout = math.Round(scatterPayout*100) / 100
		log.Printf("Scatter payout: count=%d, odds=%v, betMultiplier=%d, totalBetAmount=%v, payout=%v",
			scatterCount, scatterPayValue, betMultiplier, totalBetAmount, scatterPayout)
	}


	combinationPayout, combinationType, combinationPositions = CheckCombinationPayouts(reels, betMultiplier)

	return totalPayout, winDetails, scatterPayout, combinationPayout, combinationType, combinationPositions, scatterPositions
}


func GetSymbolPositions(reels [][]string, symbol string) []Position {
	var positions []Position

	for reel := 0; reel < len(reels); reel++ {
		for row := 0; row < len(reels[reel]); row++ {
			if reels[reel][row] == symbol {
				positions = append(positions, Position{
					Reel: reel,
					Row:  row,
				})
			}
		}
	}

	return positions
}


func GetFreeSpinSymbolPositions(reels [][]string) []Position {
	var positions []Position


	for reel := 0; reel < 3 && reel < len(reels); reel++ {
		for row := 0; row < len(reels[reel]); row++ {
			if reels[reel][row] == string(SymbolFreeSpins) {
				positions = append(positions, Position{
					Reel: reel,
					Row:  row,
				})
			}
		}
	}

	return positions
}


func CountFreeSpinSymbolsOnFirstThreeReels(reels [][]string) int {
	return len(GetFreeSpinSymbolPositions(reels))
}


func HasFreeSpinSymbolsOnFirstThreeReels(reels [][]string) bool {
	for reel := 0; reel < 3; reel++ {
		hasFreeSpinSymbol := false
		for row := 0; row < Rows; row++ {
			if reels[reel][row] == string(SymbolFreeSpins) {
				hasFreeSpinSymbol = true
				break
			}
		}
		if !hasFreeSpinSymbol {
			return false
		}
	}
	return true
}


func CheckForExtraFreeSpinTrigger(reels [][]string) bool {

	hasReel1FreeSpins := false
	hasReel2FreeSpins := false

	for row := 0; row < Rows; row++ {
		if reels[0][row] == string(SymbolFreeSpins) {
			hasReel1FreeSpins = true
		}
		if reels[1][row] == string(SymbolFreeSpins) {
			hasReel2FreeSpins = true
		}
	}


	hasMysteryBox := false
	for row := 0; row < Rows; row++ {
		if reels[2][row] == string(SymbolMysteryBox) {
			hasMysteryBox = true
			break
		}
	}

	return hasReel1FreeSpins && hasReel2FreeSpins && hasMysteryBox
}


func GenerateFreeSpinOptions() (int, int) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	freeSpinCount := ChestOptions[r.Intn(len(ChestOptions))]


	multiplier := LampOptions[r.Intn(len(LampOptions))]

	return freeSpinCount, multiplier
}


func GenerateExtraFreeSpinOption() (int, int, bool) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	isMultiplier := r.Intn(2) == 0

	if isMultiplier {

		extraMultiplier := TreasureMultiplierOptions[r.Intn(len(TreasureMultiplierOptions))]
		return extraMultiplier, 0, true
	} else {

		extraFreeSpins := TreasureFreeSpinOptions[r.Intn(len(TreasureFreeSpinOptions))]
		return 0, extraFreeSpins, false
	}
}


func GetSelectedFreeSpinOptions(chestIndex, lampIndex int) (int, int, error) {

	if chestIndex < 0 || chestIndex >= len(ChestOptions) {
		return 0, 0, fmt.Errorf("invalid chest index: %d", chestIndex)
	}
	if lampIndex < 0 || lampIndex >= len(LampOptions) {
		return 0, 0, fmt.Errorf("invalid lamp index: %d", lampIndex)
	}

	return ChestOptions[chestIndex], LampOptions[lampIndex], nil
}


func GetSelectedExtraOption(treasureIndex int) (int, int, bool, error) {

	if treasureIndex < 0 || treasureIndex >= 10 {
		return 0, 0, false, fmt.Errorf("invalid treasure index: %d", treasureIndex)
	}


	if treasureIndex < 5 {

		return TreasureMultiplierOptions[treasureIndex], 0, true, nil
	} else {

		return 0, TreasureFreeSpinOptions[treasureIndex-5], false, nil
	}
}

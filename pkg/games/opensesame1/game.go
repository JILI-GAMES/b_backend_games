package opensesame1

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
	Denomination      = 0.01
	Reels             = 5
	Rows              = 3
	CreditMultiplier  = 25
	MinFreeSpins      = 8
	MaxFreeSpins      = 20
	MinFreeSpinMult   = 2
	MaxFreeSpinMult   = 6
	MaxTotalFreeSpins = 250
)


var SymbolWeights = map[Symbol]float64{
	SymbolWoman:     0.05,
	SymbolMan:       0.08,
	SymbolHorse:     0.08,
	SymbolPottery:   0.08,
	SymbolA:         0.09,
	SymbolK:         0.09,
	SymbolQ:         0.11,
	SymbolJ:         0.11,
	Symbol10:        0.11,
	Symbol9:         0.11,
	SymbolWild:      0.05,
	SymbolScatter:   0.04,
	SymbolFreeSpins: 0.05,
}


var Paytable = map[Symbol]map[int]int{
	SymbolWoman:     {3: 75, 4: 500, 5: 5000},
	SymbolMan:       {3: 50, 4: 200, 5: 500},
	SymbolHorse:     {3: 25, 4: 75, 5: 250},
	SymbolPottery:   {3: 25, 4: 75, 5: 250},
	SymbolA:         {3: 15, 4: 50, 5: 150},
	SymbolK:         {3: 15, 4: 50, 5: 150},
	SymbolQ:         {3: 10, 4: 25, 5: 125},
	SymbolJ:         {3: 10, 4: 25, 5: 125},
	Symbol10:        {3: 5, 4: 25, 5: 100},
	Symbol9:         {3: 5, 4: 25, 5: 100},
	SymbolScatter:   {3: 2, 4: 10, 5: 50},
	SymbolFreeSpins: {3: 2},
}


var BetAmountMap = map[float64]int{
	0.25: 1,
	0.5:  2,
	1.25: 5,
	2.5:  10,
	6.25: 25,
}


var ChestOptions = []int{8, 12, 16, 20}


var LampOptions = []int{2, 3, 4, 5, 6}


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


func WeightedRandomSymbol(r *rand.Rand, reelIndex int, freeSpinsPlacedInReel bool) Symbol {
	totalWeight := 0.0
	for symbol, weight := range SymbolWeights {

		if symbol == SymbolWild && reelIndex == 0 {
			continue
		}

		if symbol == SymbolFreeSpins && (reelIndex > 2 || freeSpinsPlacedInReel) {
			continue
		}
		totalWeight += weight
	}

	roll := r.Float64() * totalWeight
	currentWeight := 0.0
	for symbol, weight := range SymbolWeights {

		if symbol == SymbolWild && reelIndex == 0 {
			continue
		}
		if symbol == SymbolFreeSpins && (reelIndex > 2 || freeSpinsPlacedInReel) {
			continue
		}

		currentWeight += weight
		if roll <= currentWeight {
			return symbol
		}
	}
	return SymbolA
}


func GenerateReelsWithWin() [][]string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var reels [][]string


	for {
		reels = make([][]string, Reels)
		for reel := 0; reel < Reels; reel++ {
			reels[reel] = make([]string, Rows)
			freeSpinsPlaced := false
			for row := 0; row < Rows; row++ {
				symbol := WeightedRandomSymbol(r, reel, freeSpinsPlaced)
				if symbol == SymbolFreeSpins {
					freeSpinsPlaced = true
				}
				reels[reel][row] = string(symbol)
			}
		}


		totalWinnings, _, _, _, _ := CalculateWins(reels, 1, 1, false)
		if totalWinnings > 0 {
			log.Printf("Generated reels with win: %v", reels)
			break
		}
	}

	return reels
}


func GenerateLossReels() [][]string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var reels [][]string


	for {
		reels = make([][]string, Reels)
		for reel := 0; reel < Reels; reel++ {
			reels[reel] = make([]string, Rows)
			freeSpinsPlaced := false
			for row := 0; row < Rows; row++ {
				symbol := WeightedRandomSymbol(r, reel, freeSpinsPlaced)
				if symbol == SymbolFreeSpins {
					freeSpinsPlaced = true
				}
				reels[reel][row] = string(symbol)
			}
		}


		totalWinnings, _, _, _, _ := CalculateWins(reels, 1, 1, false)
		if totalWinnings == 0 {
			log.Printf("Generated reels with no wins: %v", reels)
			break
		}
	}

	return reels
}


func CalculateWins(reels [][]string, betMultiplier int, freeSpinMultiplier int, isFreeSpin bool) (float64, []WinDetail, float64, int, float64) {
	totalPayout := 0.0
	var winDetails []WinDetail
	scatterPayout := 0.0
	freeSpinCount := 0
	freeSpinPayout := 0.0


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
				if firstSymbol == string(SymbolScatter) || firstSymbol == string(SymbolFreeSpins) {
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
					if isFreeSpin && (firstSymbol != string(SymbolWoman) || matchCount < 5) {
						effectiveMultiplier = freeSpinMultiplier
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
		log.Printf("Calculating payout: symbol=%s, matchCount=%d, betMultiplier=%d, effectiveMultiplier=%d, payout=%v",
			win.Symbol, win.Count, betMultiplier,
			func() int {
				if isFreeSpin && (win.Symbol != string(SymbolWoman) || win.Count < 5) {
					return freeSpinMultiplier
				}
				return 1
			}(), win.Payout)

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


	freeSpinPositions := GetFreeSpinSymbolPositions(reels)
	freeSpinCount = len(freeSpinPositions)
	if freeSpinCount >= 3 {

		freeSpinPayValue := float64(Paytable[SymbolFreeSpins][freeSpinCount])
		totalBetAmount := float64(betMultiplier*CreditMultiplier) * Denomination
		freeSpinPayout = freeSpinPayValue * totalBetAmount
		freeSpinPayout = math.Round(freeSpinPayout*100) / 100
		log.Printf("Free Spin symbol payout: count=%d, odds=%v, betMultiplier=%d, totalBetAmount=%v, payout=%v",
			freeSpinCount, freeSpinPayValue, betMultiplier, totalBetAmount, freeSpinPayout)
	}

	return totalPayout, winDetails, scatterPayout, freeSpinCount, freeSpinPayout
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


func GenerateFreeSpinOptions() (int, int) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	freeSpinCount := ChestOptions[r.Intn(len(ChestOptions))]


	multiplier := LampOptions[r.Intn(len(LampOptions))]

	return freeSpinCount, multiplier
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

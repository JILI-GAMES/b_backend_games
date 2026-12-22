package winningmask

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"


	"github.com/JILI-GAMES/b_backend_games/pkg/common/rng"
)


const (
	Denomination      = 1
	Reels             = 5
	Rows              = 4
	CreditMultiplier  = 50
	FreeSpinCount     = 10
	MaxTotalFreeSpins = 150
	MaxMaskMultiplier = 200
)


var SymbolWeights = map[Symbol]float64{
	SymbolPurpleMask: 0.04,
	SymbolOrangeMask: 0.06,
	SymbolGreenMask:  0.06,
	SymbolYellowMask: 0.08,
	SymbolBlueMask:   0.08,
	SymbolA:          0.10,
	SymbolK:          0.10,
	SymbolQ:          0.12,
	SymbolJ:          0.12,
	Symbol10:         0.12,
	SymbolWild:       0.02,
	SymbolBonus:      0.02,
	SymbolMaskReel:   0.02,
}


var Paytable = map[Symbol]map[int]int{
	SymbolPurpleMask: {3: 50, 4: 200, 5: 1000},
	SymbolOrangeMask: {3: 25, 4: 150, 5: 400},
	SymbolGreenMask:  {3: 25, 4: 150, 5: 400},
	SymbolYellowMask: {3: 20, 4: 75, 5: 200},
	SymbolBlueMask:   {3: 20, 4: 75, 5: 200},
	SymbolA:          {3: 10, 4: 50, 5: 150},
	SymbolK:          {3: 10, 4: 50, 5: 150},
	SymbolQ:          {3: 5, 4: 20, 5: 100},
	SymbolJ:          {3: 5, 4: 20, 5: 100},
	Symbol10:         {3: 5, 4: 20, 5: 100},
	SymbolBonus:      {3: 2},
}


var BetAmountMap = map[float64]int{
	5: 1,
	10: 2,
	50: 3,
	100: 4,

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


func WeightedRandomSymbol(r *rand.Rand, reelIndex int, bonusPlacedInReel bool, maskReelPlacedInReel bool, isFreeSpin bool) Symbol {
	totalWeight := 0.0
	for symbol, weight := range SymbolWeights {

		if symbol == SymbolWild && reelIndex == 0 {
			continue
		}

		if symbol == SymbolBonus && (reelIndex > 2 || bonusPlacedInReel) {
			continue
		}

		if symbol == SymbolMaskReel && (reelIndex < 2 || maskReelPlacedInReel || isFreeSpin) {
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
		if symbol == SymbolBonus && (reelIndex > 2 || bonusPlacedInReel) {
			continue
		}
		if symbol == SymbolMaskReel && (reelIndex < 2 || maskReelPlacedInReel || isFreeSpin) {
			continue
		}

		currentWeight += weight
		if roll <= currentWeight {
			return symbol
		}
	}
	return SymbolA
}


func GenerateReelsWithWin(isFreeSpin bool) [][]string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var reels [][]string


	for {
		reels = make([][]string, Reels)
		for reel := 0; reel < Reels; reel++ {
			reels[reel] = make([]string, Rows)
			bonusPlaced := false
			maskReelPlaced := false
			for row := 0; row < Rows; row++ {
				symbol := WeightedRandomSymbol(r, reel, bonusPlaced, maskReelPlaced, isFreeSpin)
				if symbol == SymbolBonus {
					bonusPlaced = true
				}
				if symbol == SymbolMaskReel {
					maskReelPlaced = true
				}
				reels[reel][row] = string(symbol)
			}
		}


		totalWinnings, _, bonusPayout, _, _ := CalculateWins(reels, 1, isFreeSpin)
		if totalWinnings > 0 || bonusPayout > 0 {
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
			reels[reel] = make([]string, Rows)
			bonusPlaced := false
			maskReelPlaced := false
			for row := 0; row < Rows; row++ {
				symbol := WeightedRandomSymbol(r, reel, bonusPlaced, maskReelPlaced, isFreeSpin)
				if symbol == SymbolBonus {
					bonusPlaced = true
				}
				if symbol == SymbolMaskReel {
					maskReelPlaced = true
				}
				reels[reel][row] = string(symbol)
			}
		}


		totalWinnings, _, _, _, _ := CalculateWins(reels, 1, isFreeSpin)
		if totalWinnings == 0 {
			log.Printf("Generated reels with no wins: %v", reels)
			break
		}
	}

	return reels
}


func CalculateWins(reels [][]string, betMultiplier int, isFreeSpin bool) (float64, []WinDetail, float64, int, int) {
	totalPayout := 0.0
	var winDetails []WinDetail
	bonusPayout := 0.0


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
				if firstSymbol == string(SymbolBonus) || firstSymbol == string(SymbolMaskReel) {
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

					payoutValue, exists := Paytable[Symbol(firstSymbol)][matchCount]
					if !exists {
						continue
					}


					payout := float64(payoutValue) * float64(betMultiplier) * Denomination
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
		log.Printf("Calculating payout: symbol=%s, matchCount=%d, betMultiplier=%d, payout=%v",
			win.Symbol, win.Count, betMultiplier, win.Payout)

		totalPayout += win.Payout
		totalPayout = math.Round(totalPayout*100) / 100
		winDetails = append(winDetails, win)
	}
	winsMu.Unlock()


	bonusPositions := GetBonusPositionsOnFirstThreeReels(reels)
	bonusCount := len(bonusPositions)
	if bonusCount >= 3 {

		bonusPayValue := float64(Paytable[SymbolBonus][3])
		totalBetAmount := float64(betMultiplier*CreditMultiplier) * Denomination
		bonusPayout = bonusPayValue * totalBetAmount
		bonusPayout = math.Round(bonusPayout*100) / 100
		log.Printf("Bonus payout: count=%d, odds=%v, betMultiplier=%d, totalBetAmount=%v, payout=%v",
			bonusCount, bonusPayValue, betMultiplier, totalBetAmount, bonusPayout)
	}


	maskReelPositions := GetMaskReelPositions(reels)

	return totalPayout, winDetails, bonusPayout, len(bonusPositions), len(maskReelPositions)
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


func GetBonusPositionsOnFirstThreeReels(reels [][]string) []Position {
	var positions []Position


	for reel := 0; reel < 3 && reel < len(reels); reel++ {
		for row := 0; row < len(reels[reel]); row++ {
			if reels[reel][row] == string(SymbolBonus) {
				positions = append(positions, Position{
					Reel: reel,
					Row:  row,
				})
			}
		}
	}

	return positions
}


func GetMaskReelPositions(reels [][]string) []Position {
	var positions []Position


	for reel := 2; reel < 5 && reel < len(reels); reel++ {
		for row := 0; row < len(reels[reel]); row++ {
			if reels[reel][row] == string(SymbolMaskReel) {
				positions = append(positions, Position{
					Reel: reel,
					Row:  row,
				})
			}
		}
	}

	return positions
}


func HasBonusOnFirstThreeReels(reels [][]string) bool {
	bonusCount := 0
	for reel := 0; reel < 3; reel++ {
		for row := 0; row < Rows; row++ {
			if reels[reel][row] == string(SymbolBonus) {
				bonusCount++
				break
			}
		}
	}
	return bonusCount >= 3
}


func HasMaskReelOnLastThreeReels(reels [][]string) bool {
	maskCount := 0
	for reel := 2; reel < 5; reel++ {
		for row := 0; row < Rows; row++ {
			if reels[reel][row] == string(SymbolMaskReel) {
				maskCount++
				break
			}
		}
	}
	return maskCount >= 3
}


func GenerateMaskReelMultiplier() int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))


	multipliers := []int{5, 10, 15, 20, 50, 100, 200}
	weights := []float64{0.35, 0.25, 0.15, 0.10, 0.08, 0.05, 0.02}

	totalWeight := 0.0
	for _, weight := range weights {
		totalWeight += weight
	}

	roll := r.Float64() * totalWeight
	currentWeight := 0.0

	for i, weight := range weights {
		currentWeight += weight
		if roll <= currentWeight {
			return multipliers[i]
		}
	}

	return 2
}


func GetAllMaskTypes() []Symbol {
	return []Symbol{
		SymbolPurpleMask,
		SymbolOrangeMask,
		SymbolGreenMask,
		SymbolYellowMask,
		SymbolBlueMask,
	}
}


func HasAtLeastOneMaskInEachFirstThreeReels(reels [][]string) bool {
	maskSymbols := map[string]bool{
		string(SymbolPurpleMask): true,
		string(SymbolOrangeMask): true,
		string(SymbolGreenMask):  true,
		string(SymbolYellowMask): true,
		string(SymbolBlueMask):   true,
		string(SymbolWild):       true,
	}


	for reelIndex := 0; reelIndex < 3; reelIndex++ {
		hasMaskOrWildInThisReel := false


		for _, symbol := range reels[reelIndex] {
			if maskSymbols[symbol] {
				hasMaskOrWildInThisReel = true
				log.Printf("Reel %d has %s, contributing to transformation condition", reelIndex, symbol)
				break
			}
		}


		if !hasMaskOrWildInThisReel {
			log.Printf("Reel %d has no mask or wild symbols, transformation condition not met", reelIndex)
			return false
		}
	}

	log.Printf("All first 3 reels have at least one mask or wild, transformation condition met")
	return true
}


func TransformAllMasksInGrid(reels [][]string, targetMask Symbol) [][]string {
	transformed := make([][]string, len(reels))
	maskSymbols := map[string]bool{
		string(SymbolPurpleMask): true,
		string(SymbolOrangeMask): true,
		string(SymbolGreenMask):  true,
		string(SymbolYellowMask): true,
		string(SymbolBlueMask):   true,
	}

	transformationCount := 0
	for i, reel := range reels {
		transformed[i] = make([]string, len(reel))
		for j, symbol := range reel {
			if maskSymbols[symbol] {

				transformed[i][j] = string(targetMask)
				transformationCount++
				log.Printf("Transformed mask at reel %d, row %d from %s to %s",
					i, j, symbol, string(targetMask))
			} else {

				transformed[i][j] = symbol
			}
		}
	}

	log.Printf("Transformed %d masks to %s in entire grid", transformationCount, string(targetMask))
	return transformed
}


func sanitizeMaskReel(reels [][]string) {
	for i := range reels {
		for j := range reels[i] {
			if reels[i][j] == string(SymbolMaskReel) {
				reels[i][j] = string(SymbolA)
			}
		}
	}
}


func GenerateStage1Scenarios(betMultiplier int, isFreeSpin bool) []Stage1Result {
	scenarios := make([]Stage1Result, 0, 2)


	winReels := GenerateReelsWithWin(isFreeSpin)
	if isFreeSpin {
		sanitizeMaskReel(winReels)
	}
	winAmount, winDetails, _, _, _ := CalculateWins(winReels, betMultiplier, isFreeSpin)

	scenarios = append(scenarios, Stage1Result{
		Reels:      winReels,
		WinAmount:  winAmount,
		WinDetails: winDetails,
	})


	lossReels := GenerateLossReels(isFreeSpin)
	if isFreeSpin {
		sanitizeMaskReel(lossReels)
	}
	lossAmount, lossDetails, _, _, _ := CalculateWins(lossReels, betMultiplier, isFreeSpin)

	scenarios = append(scenarios, Stage1Result{
		Reels:      lossReels,
		WinAmount:  lossAmount,
		WinDetails: lossDetails,
	})

	log.Printf("Generated %d Stage1 scenarios", len(scenarios))
	return scenarios
}


func GenerateTransformationScenarios(stage1Reels [][]string, betMultiplier int, isFreeSpin bool) []TransformationResult {
	maskTypes := GetAllMaskTypes()
	transformations := make([]TransformationResult, 0, len(maskTypes))

	for _, maskType := range maskTypes {

		transformedReels := TransformAllMasksInGrid(stage1Reels, maskType)
		if isFreeSpin {
			sanitizeMaskReel(transformedReels)
		}

		winAmount, winDetails, _, _, _ := CalculateWins(transformedReels, betMultiplier, isFreeSpin)

		transformation := TransformationResult{
			MaskType:   maskType,
			Reels:      transformedReels,
			WinAmount:  winAmount,
			WinDetails: winDetails,
		}

		transformations = append(transformations, transformation)

		log.Printf("Transformation scenario - Type: %s, Win: %v", maskType, winAmount)
	}

	return transformations
}


func GenerateCombinedScenarios(betMultiplier int, isFreeSpin bool) []CombinedScenario {
	combinedScenarios := make([]CombinedScenario, 0)


	stage1Scenarios := GenerateStage1Scenarios(betMultiplier, isFreeSpin)

	for _, stage1 := range stage1Scenarios {

		if HasAtLeastOneMaskInEachFirstThreeReels(stage1.Reels) {
			log.Printf("Stage1 win: %v - Transformation condition met, generating transformation scenarios", stage1.WinAmount)


			transformations := GenerateTransformationScenarios(stage1.Reels, betMultiplier, isFreeSpin)

			for _, transform := range transformations {

				totalWin := math.Round(stage1.WinAmount+transform.WinAmount*100) / 100
				combined := CombinedScenario{
					Stage1Win:     stage1.WinAmount,
					Stage2Win:     transform.WinAmount,
					TotalWin:      totalWin,
					Stage1Reels:   stage1.Reels,
					Stage2Reels:   transform.Reels,
					Stage1Details: stage1.WinDetails,
					Stage2Details: transform.WinDetails,
					MaskType:      string(transform.MaskType),
					HasTransform:  true,
				}
				combinedScenarios = append(combinedScenarios, combined)

				log.Printf("Combined scenario - Stage1: %v, Stage2: %v, Total: %v, Mask: %s",
					combined.Stage1Win, combined.Stage2Win, combined.TotalWin, combined.MaskType)
			}
		} else {
			log.Printf("Stage1 win: %v - Transformation condition NOT met, no transformation", stage1.WinAmount)


			combined := CombinedScenario{
				Stage1Win:     stage1.WinAmount,
				Stage2Win:     0,
				TotalWin:      stage1.WinAmount,
				Stage1Reels:   stage1.Reels,
				Stage2Reels:   nil,
				Stage1Details: stage1.WinDetails,
				Stage2Details: nil,
				MaskType:      "",
				HasTransform:  false,
			}
			combinedScenarios = append(combinedScenarios, combined)
		}
	}


	sort.Slice(combinedScenarios, func(i, j int) bool {
		return combinedScenarios[i].TotalWin < combinedScenarios[j].TotalWin
	})

	log.Printf("Generated %d combined scenarios, sorted by total win", len(combinedScenarios))
	return combinedScenarios
}


func HandleTwoStageMaskTransformation(betMultiplier int, req SpinRequest, rngClient *rng.Client, rtp float64) (CombinedScenario, error) {
	log.Printf("Starting two-stage mask transformation for free spin %d", req.CurrentFreeSpinIndex+1)


	combinedScenarios := GenerateCombinedScenarios(betMultiplier, req.IsFreeSpin)


	selectedScenario, err := SelectBestScenarioWithRNG(combinedScenarios, rngClient, req, rtp)
	if err != nil {
		log.Printf("Error selecting combined scenario: %v", err)
		return CombinedScenario{}, err
	}

	log.Printf("Selected combined scenario: Stage1=%v, Stage2=%v, Total=%v, Transform=%v, Mask=%s",
		selectedScenario.Stage1Win, selectedScenario.Stage2Win, selectedScenario.TotalWin,
		selectedScenario.HasTransform, selectedScenario.MaskType)

	return selectedScenario, nil
}


func SelectBestScenarioWithRNG(scenarios []CombinedScenario, rngClient *rng.Client, req SpinRequest, rtp float64) (CombinedScenario, error) {

	if len(scenarios) == 0 {
		return CombinedScenario{}, fmt.Errorf("no scenarios provided")
	}

	log.Printf("Testing %d combined scenarios with RNG", len(scenarios))


	for i := len(scenarios) - 1; i >= 0; i-- {
		scenario := scenarios[i]


		if scenario.TotalWin == 0 && i > 0 {
			continue
		}


		payoutMultiplier := scenario.TotalWin / req.BetAmount
		if math.IsNaN(payoutMultiplier) || math.IsInf(payoutMultiplier, 0) {
			payoutMultiplier = 0
		}

		log.Printf("Testing combined scenario: Stage1=%v, Stage2=%v, Total=%v, Transform=%v, Mask=%s, Multiplier=%v",
			scenario.Stage1Win, scenario.Stage2Win, scenario.TotalWin,
			scenario.HasTransform, scenario.MaskType, payoutMultiplier)


		rngResp, err := rngClient.GetOutcome(
			req.ClientID, req.GameID, req.PlayerID, req.BetID,
			rtp, payoutMultiplier, req.BetAmount,
			"ip", "userAgent",
			false,
		)
		if err != nil {
			log.Printf("RNG call failed for combined scenario (total: %v): %v", scenario.TotalWin, err)
			continue
		}

		log.Printf("RNG response for combined scenario (total: %v): outcome=%s, winAmount=%v",
			scenario.TotalWin, rngResp.PrefOutcome, rngResp.WinAmount)

		if rngResp.PrefOutcome == "win" {
			log.Printf("RNG approved combined scenario: Stage1=%v, Stage2=%v, Total=%v, Transform=%v",
				scenario.Stage1Win, scenario.Stage2Win, scenario.TotalWin, scenario.HasTransform)
			return scenario, nil
		}

		log.Printf("RNG rejected combined scenario: Stage1=%v, Stage2=%v, Total=%v",
			scenario.Stage1Win, scenario.Stage2Win, scenario.TotalWin)
	}


	selectedScenario := scenarios[0]
	log.Printf("All combined scenarios rejected by RNG, using lowest scenario: Stage1=%v, Stage2=%v, Total=%v",
		selectedScenario.Stage1Win, selectedScenario.Stage2Win, selectedScenario.TotalWin)

	return selectedScenario, nil
}

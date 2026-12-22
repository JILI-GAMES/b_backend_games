package kong

import (
	"log"
	"math/rand"
	"runtime"
	"sync"
	"time"
)


type Symbol string

const (
	SymbolTreasureChest Symbol = "Treasure Chest"
	SymbolExplorer      Symbol = "Explorer"
	SymbolCompass       Symbol = "Compass"
	SymbolBinoculars    Symbol = "Binoculars"
	SymbolA             Symbol = "A"
	SymbolK             Symbol = "K"
	SymbolQ             Symbol = "Q"
	SymbolJ             Symbol = "J"
	SymbolWild          Symbol = "Wild"
	SymbolScatter       Symbol = "Scatter"
)


var Paytable = map[Symbol]map[int]float64{
	SymbolTreasureChest: {3: 40, 4: 100, 5: 250},
	SymbolExplorer:      {3: 30, 4: 80, 5: 200},
	SymbolCompass:       {3: 25, 4: 60, 5: 175},
	SymbolBinoculars:    {3: 20, 4: 50, 5: 150},
	SymbolA:             {3: 10, 4: 20, 5: 100},
	SymbolK:             {3: 8, 4: 15, 5: 90},
	SymbolQ:             {3: 6, 4: 12, 5: 80},
	SymbolJ:             {3: 5, 4: 10, 5: 70},
}


var AllSymbols = []Symbol{
	SymbolTreasureChest,
	SymbolExplorer,
	SymbolCompass,
	SymbolBinoculars,
	SymbolA,
	SymbolK,
	SymbolQ,
	SymbolJ,
	SymbolWild,
	SymbolScatter,
}


var ReelConfig = map[int][]Symbol{
	1: {SymbolTreasureChest, SymbolExplorer, SymbolCompass, SymbolBinoculars, SymbolA, SymbolK, SymbolQ, SymbolJ, SymbolScatter},
	2: {SymbolTreasureChest, SymbolExplorer, SymbolCompass, SymbolBinoculars, SymbolA, SymbolK, SymbolQ, SymbolJ, SymbolWild, SymbolScatter},
	3: {SymbolTreasureChest, SymbolExplorer, SymbolCompass, SymbolBinoculars, SymbolA, SymbolK, SymbolQ, SymbolJ, SymbolWild, SymbolScatter},
	4: {SymbolTreasureChest, SymbolExplorer, SymbolCompass, SymbolBinoculars, SymbolA, SymbolK, SymbolQ, SymbolJ, SymbolWild, SymbolScatter},
	5: {SymbolTreasureChest, SymbolExplorer, SymbolCompass, SymbolBinoculars, SymbolA, SymbolK, SymbolQ, SymbolJ, SymbolWild, SymbolScatter},
}


var NonWinningSymbols = []Symbol{
	SymbolA,
	SymbolK,
	SymbolQ,
	SymbolJ,
}


type WinData struct {
	Symbol    Symbol
	Count     int
	Ways      int
	WinAmount float64
	Positions [][]int
}


const Denomination = 0.01


func generateSingleReelSet() [][]string {
	reels := make([][]string, 5)
	for i := 0; i < 5; i++ {
		reels[i] = make([]string, 3)
	}

	for reel := 0; reel < 5; reel++ {
		allowedSymbols := ReelConfig[reel+1]
		for row := 0; row < 3; row++ {
			reels[reel][row] = string(allowedSymbols[rand.Intn(len(allowedSymbols))])
		}
	}

	return reels
}


func GenerateReels(guaranteeWin bool) [][]string {

	numWorkers := runtime.NumCPU()
	if numWorkers < 1 {
		numWorkers = 1
	}


	resultChan := make(chan [][]string, 1)

	stopChan := make(chan struct{})

	var closeOnce sync.Once

	var wg sync.WaitGroup


	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			rand.Seed(time.Now().UnixNano() + int64(workerID))

			attempts := 0
			for {
				attempts++
				select {
				case <-stopChan:
					log.Printf("Worker %d stopping after %d attempts", workerID, attempts)
					return
				default:

					reels := generateSingleReelSet()
					winAmount, _ := CalculateRegularWin(reels, false, 1, 0)

					if guaranteeWin {

						if winAmount > 0 {
							log.Printf("Worker %d found a winning reel set after %d attempts: %v, winAmount: %f", workerID, attempts, reels, winAmount)
							select {
							case resultChan <- reels:
								closeOnce.Do(func() {
									close(stopChan)
								})
								return
							case <-stopChan:
								log.Printf("Worker %d stopping after %d attempts (stopChan received)", workerID, attempts)
								return
							}
						}
					} else {

						if winAmount == 0 {

							for reel := 0; reel < 5; reel++ {
								for row := 0; row < 3; row++ {
									if rand.Float32() < 0.10 {
										reels[reel][row] = string(SymbolScatter)
									}
								}
							}

							winAmount2, _ := CalculateRegularWin(reels, false, 1, 0)
							if winAmount2 == 0 {
								log.Printf("Worker %d found a losing reel set after %d attempts: %v", workerID, attempts, reels)
								select {
								case resultChan <- reels:
									closeOnce.Do(func() {
										close(stopChan)
									})
									return
								case <-stopChan:
									log.Printf("Worker %d stopping after %d attempts (stopChan received)", workerID, attempts)
									return
								}
							}
						}
					}
				}
			}
		}(i)
	}


	reels := <-resultChan


	wg.Wait()
	close(resultChan)


	if guaranteeWin {
		winAmount, _ := CalculateRegularWin(reels, false, 1, 0)
		if winAmount <= 0 {
			log.Printf("Error: Generated reels do not have a win despite guaranteeWin=true: %v", reels)

			reels = generateSingleReelSet()

			winningSymbol := SymbolTreasureChest
			row := rand.Intn(3)
			reels[0][row] = string(winningSymbol)
			reels[1][row] = string(winningSymbol)
			reels[2][row] = string(winningSymbol)
			winAmount, _ = CalculateRegularWin(reels, false, 1, 0)
			log.Printf("Forced a win in row %d: %v, winAmount: %f", row, reels, winAmount)
		}
	}

	return reels
}


func CalculateRegularWin(reels [][]string, isFreeSpin bool, betMultiplier int, bonusMultiplier int) (float64, []WinningPosition) {
	totalWin := 0.0
	var winningPositions []WinningPosition


	for symbol, payouts := range Paytable {

		positions := make([][]int, 5)
		for reel := 0; reel < 5; reel++ {
			for row := 0; row < 3; row++ {
				if reels[reel][row] == string(symbol) || reels[reel][row] == string(SymbolWild) {
					positions[reel] = append(positions[reel], row)
				}
			}
		}


		maxConsecutive := 0
		for i := 0; i < 5; i++ {
			if len(positions[i]) > 0 {
				maxConsecutive = i + 1
			} else {
				break
			}
		}


		if maxConsecutive >= 3 {

			ways := 1
			for i := 0; i < maxConsecutive; i++ {
				ways *= len(positions[i])
			}


			if baseWin, ok := payouts[maxConsecutive]; ok {

				win := baseWin
				if isFreeSpin {
					win *= Denomination
					win *= float64(betMultiplier)
					win *= float64(ways)
					win *= float64(bonusMultiplier)
				} else {
					win *= Denomination
					win *= float64(betMultiplier)
					win *= float64(ways)
				}
				totalWin += win

				log.Printf("Win for %s (count=%d, ways=%d): %f", symbol, maxConsecutive, ways, win)


				for reel := 0; reel < maxConsecutive; reel++ {
					for _, row := range positions[reel] {
						winningPositions = append(winningPositions, WinningPosition{
							Symbol:   reels[reel][row],
							Reel:     reel,
							Row:      row,
							Count:    maxConsecutive,
							Ways:     ways,
							WinValue: win,
						})
					}
				}
			}
		}
	}

	return totalWin, winningPositions
}


func CountScatters(reels [][]string) int {
	count := 0
	for reel := 0; reel < 5; reel++ {
		for row := 0; row < 3; row++ {
			if reels[reel][row] == string(SymbolScatter) {
				count++
			}
		}
	}
	return count
}


func HasScatterOnEachReel(reels [][]string) bool {
	for reel := 0; reel < 5; reel++ {
		hasScatter := false
		for row := 0; row < 3; row++ {
			if reels[reel][row] == string(SymbolScatter) {
				hasScatter = true
				break
			}
		}
		if !hasScatter {
			return false
		}
	}
	return true
}


func GetBonusMultiplier(scatterCount int) int {
	switch scatterCount {
	case 5:
		return 3
	case 6:
		return 6
	case 7:
		return 9
	case 8:
		return 18
	case 9:
		return 36
	case 10:
		return 72
	default:
		return 0
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

package moneybagsman2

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
    Denomination = 1
    Reels       = 5
    Rows        = 3
)


var SymbolWeights = map[Symbol]float64{
    SymbolAirplane:   0.1,
    SymbolYacht:      0.1,
    SymbolCar:        0.1,
    SymbolMotorcycle: 0.1,
    SymbolA:          0.1,
    SymbolK:          0.1,
    SymbolQ:          0.1,
    SymbolJ:          0.1,
    SymbolWild:       0.08,
    SymbolScatter:    0.02,
}


var Paytable = map[Symbol]map[int]float64{
    SymbolAirplane:   {3: 95, 4: 200, 5: 500},
    SymbolYacht:      {3: 60, 4: 180, 5: 350},
    SymbolCar:        {3: 50, 4: 120, 5: 300},
    SymbolMotorcycle: {3: 35, 4: 120, 5: 240},
    SymbolA:          {3: 20, 4: 35, 5: 150},
    SymbolK:          {3: 20, 4: 30, 5: 130},
    SymbolQ:          {3: 15, 4: 25, 5: 120},
    SymbolJ:          {3: 15, 4: 25, 5: 120},
}


var BetAmountToMultiplier = map[float64]int{
    5: 1,
    10: 2,
    50: 3,
    100: 4,
}


var FreeSpinOptions = map[int]struct {
    TotalSpins      int
    InitialMultiplier int
    MaxSpins        int
    MultiplierIncrease int
}{
    1: {TotalSpins: 12, InitialMultiplier: 1, MaxSpins: 50, MultiplierIncrease: 1},
    2: {TotalSpins: 8, InitialMultiplier: 2, MaxSpins: 24, MultiplierIncrease: 2},
    3: {TotalSpins: 5, InitialMultiplier: 5, MaxSpins: 15, MultiplierIncrease: 5},
    4: {TotalSpins: 3, InitialMultiplier: 12, MaxSpins: 9, MultiplierIncrease: 12},
    5: {TotalSpins: 1, InitialMultiplier: 50, MaxSpins: 3, MultiplierIncrease: 0},
}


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
    return SymbolA
}


func GenerateReelsWithWin() [][]string {
    r := rand.New(rand.NewSource(time.Now().UnixNano()))
    var reels [][]string


    for {
        reels = make([][]string, Reels)
        for reel := 0; reel < Reels; reel++ {
            reels[reel] = make([]string, Rows)
            for row := 0; row < Rows; row++ {
                symbol := WeightedRandomSymbol(r)

                if reel == 0 && symbol == SymbolWild {
                    symbol = WeightedRandomSymbol(r)
                    for symbol == SymbolWild {
                        symbol = WeightedRandomSymbol(r)
                    }
                }
                reels[reel][row] = string(symbol)
            }
        }


        totalWinnings, _ := CalculateWins(reels, 1, 1, false)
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
            for row := 0; row < Rows; row++ {
                symbol := WeightedRandomSymbol(r)

                if reel == 0 && symbol == SymbolWild {
                    symbol = WeightedRandomSymbol(r)
                    for symbol == SymbolWild {
                        symbol = WeightedRandomSymbol(r)
                    }
                }

                if reel > 0 {
                    previousSymbol := reels[reel-1][row]
                    for string(symbol) == previousSymbol && symbol != SymbolScatter {
                        symbol = WeightedRandomSymbol(r)
                        if reel == 0 && symbol == SymbolWild {
                            symbol = WeightedRandomSymbol(r)
                            for symbol == SymbolWild {
                                symbol = WeightedRandomSymbol(r)
                            }
                        }
                    }
                }
                reels[reel][row] = string(symbol)
            }
        }


        totalWinnings, _ := CalculateWins(reels, 1, 1, false)
        if totalWinnings == 0 {
            break
        }
    }

    log.Printf("Generated reels with no wins: %v", reels)

    return reels
}


func CalculateWins(reels [][]string, betMultiplier int, freeSpinMultiplier int, isFreeSpin bool) (float64, []WinDetail) {
    totalPayout := 0.0
    var winDetails []WinDetail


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
                if firstSymbol == string(SymbolScatter) {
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
                    if isFreeSpin {
                        effectiveMultiplier = freeSpinMultiplier
                    }


                    payoutValue, exists := Paytable[Symbol(firstSymbol)][matchCount]
                    if !exists {
                        continue
                    }

                    payout := payoutValue * float64(betMultiplier) * float64(effectiveMultiplier) * Denomination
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
                if isFreeSpin {
                    return freeSpinMultiplier
                }
                return 1
            }(), win.Payout)

        totalPayout += win.Payout
        totalPayout = math.Round(totalPayout*100) / 100
        winDetails = append(winDetails, win)
    }
    winsMu.Unlock()

    return totalPayout, winDetails
}


func CountScatters(reels [][]string) int {
    count := 0
    for reel := 0; reel < Reels; reel++ {
        for row := 0; row < Rows; row++ {
            if reels[reel][row] == string(SymbolScatter) {
                count++
            }
        }
    }
    return count
}


func HasScatterOnEachReel(reels [][]string) bool {
    for reel := 0; reel < Reels; reel++ {
        hasScatter := false
        for row := 0; row < Rows; row++ {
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


func CalculateExtraBonusMultiplier(scatterCount int) int {
    if scatterCount >= 7 {
        return 3
    } else if scatterCount == 6 {
        return 2
    } else if scatterCount == 5 {
        return 1
    }
    return 0
}

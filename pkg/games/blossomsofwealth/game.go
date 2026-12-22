package blossomsofwealth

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
    MinBet      = 20
)


var SymbolWeights = map[Symbol]float64{
    SymbolGoldTreasure:   0.08,
    SymbolPurpleTreasure: 0.08,
    SymbolBlueTreasure:   0.08,
    SymbolCompass:        0.08,
    SymbolA:              0.10,
    SymbolK:              0.10,
    SymbolQ:              0.10,
    SymbolJ:              0.10,
    SymbolWild:           0.06,
    SymbolSilverFlower:   0.02,
    SymbolGoldFlower:     0.02,
}


var Paytable = map[Symbol]map[int]float64{
    SymbolGoldTreasure:   {3: 75, 4: 150, 5: 400},
    SymbolPurpleTreasure: {3: 50, 4: 150, 5: 300},
    SymbolBlueTreasure:   {3: 40, 4: 100, 5: 250},
    SymbolCompass:        {3: 30, 4: 100, 5: 200},
    SymbolA:              {3: 15, 4: 25, 5: 80},
    SymbolK:              {3: 15, 4: 25, 5: 80},
    SymbolQ:              {3: 10, 4: 15, 5: 60},
    SymbolJ:              {3: 10, 4: 15, 5: 60},
}


var BetAmountToMultiplier = map[float64]int{
    5:  1,
    10:  2,
    50:  3,
    100:  4,
}


const (
    MinGoldFlowerMultiplier = 10
    MaxGoldFlowerMultiplier = 25
)


const (
    MinSilverFlowerSpins = 3
    MaxSilverFlowerSpins = 10
    MaxTotalFreeSpins    = 100
)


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


func WeightedRandomSymbolExcluding(r *rand.Rand, excludeSymbols []Symbol) Symbol {

    tempWeights := make(map[Symbol]float64)
    for symbol, weight := range SymbolWeights {
        excluded := false
        for _, excludeSymbol := range excludeSymbols {
            if symbol == excludeSymbol {
                excluded = true
                break
            }
        }
        if !excluded {
            tempWeights[symbol] = weight
        }
    }

    totalWeight := 0.0
    for _, weight := range tempWeights {
        totalWeight += weight
    }

    roll := r.Float64() * totalWeight
    currentWeight := 0.0
    for symbol, weight := range tempWeights {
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
                var symbol Symbol

                if reel == 0 {

                    symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolWild, SymbolSilverFlower, SymbolGoldFlower})
                } else if reel <= 2 {

                    symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolGoldFlower})
                } else {

                    symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolSilverFlower})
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
                var symbol Symbol

                if reel == 0 {

                    symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolWild, SymbolSilverFlower, SymbolGoldFlower})
                } else if reel <= 2 {

                    symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolGoldFlower})
                } else {

                    symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolSilverFlower})
                }


                if reel > 0 {
                    previousSymbol := reels[reel-1][row]
                    attempts := 0
                    for string(symbol) == previousSymbol && symbol != SymbolSilverFlower && symbol != SymbolGoldFlower && attempts < 10 {
                        if reel == 0 {
                            symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolWild, SymbolSilverFlower, SymbolGoldFlower})
                        } else if reel <= 2 {
                            symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolGoldFlower})
                        } else {
                            symbol = WeightedRandomSymbolExcluding(r, []Symbol{SymbolSilverFlower})
                        }
                        attempts++
                    }
                }

                reels[reel][row] = string(symbol)
            }
        }


        totalWinnings, _ := CalculateWins(reels, 1, 1, false)
        if totalWinnings == 0 {
            log.Printf("Generated reels with no wins: %v", reels)
            break
        }
    }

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
                if firstSymbol == string(SymbolSilverFlower) || firstSymbol == string(SymbolGoldFlower) {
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


                    effectiveMultiplier := 1
                    if isFreeSpin {
                        effectiveMultiplier = freeSpinMultiplier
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
        log.Printf("Calculating payout: symbol=%s, matchCount=%d, betMultiplier=%d, freeSpinMultiplier=%d, isFreeSpin=%v, payout=%v",
            win.Symbol, win.Count, betMultiplier, freeSpinMultiplier, isFreeSpin, win.Payout)

        totalPayout += win.Payout
        totalPayout = math.Round(totalPayout*100) / 100
        winDetails = append(winDetails, win)
    }
    winsMu.Unlock()

    return totalPayout, winDetails
}


func CountSilverFlowers(reels [][]string) int {
    count := 0
    for reel := 0; reel < Reels; reel++ {
        for row := 0; row < Rows; row++ {
            if reels[reel][row] == string(SymbolSilverFlower) {
                count++
            }
        }
    }
    return count
}


func CountGoldFlowers(reels [][]string) int {
    count := 0
    for reel := 0; reel < Reels; reel++ {
        for row := 0; row < Rows; row++ {
            if reels[reel][row] == string(SymbolGoldFlower) {
                count++
            }
        }
    }
    return count
}


func GetSilverFlowerPositions(reels [][]string) []Position {
    var positions []Position
    for reel := 0; reel < Reels; reel++ {
        for row := 0; row < Rows; row++ {
            if reels[reel][row] == string(SymbolSilverFlower) {
                positions = append(positions, Position{Reel: reel, Row: row})
            }
        }
    }
    return positions
}


func GetGoldFlowerPositions(reels [][]string) []Position {
    var positions []Position
    for reel := 0; reel < Reels; reel++ {
        for row := 0; row < Rows; row++ {
            if reels[reel][row] == string(SymbolGoldFlower) {
                positions = append(positions, Position{Reel: reel, Row: row})
            }
        }
    }
    return positions
}


func HasSilverFlowerOnEachFirstReel(reels [][]string) bool {

    for reel := 0; reel < 3; reel++ {
        hasSilverFlower := false
        for row := 0; row < Rows; row++ {
            if reels[reel][row] == string(SymbolSilverFlower) {
                hasSilverFlower = true
                break
            }
        }
        if !hasSilverFlower {

            return false
        }
    }
    return true
}


func CheckBonusMultiplierCondition(reels [][]string) bool {

    if !HasSilverFlowerOnEachFirstReel(reels) {
        return false
    }


    for reel := 3; reel < 5; reel++ {
        for row := 0; row < Rows; row++ {
            if reels[reel][row] == string(SymbolGoldFlower) {
                return true
            }
        }
    }
    return false
}


func HasThreeSilverFlowers(reels [][]string) bool {
    return HasSilverFlowerOnEachFirstReel(reels)
}


func GenerateRandomBonusMultiplier() int {
    r := rand.New(rand.NewSource(time.Now().UnixNano()))
    return r.Intn(MaxGoldFlowerMultiplier-MinGoldFlowerMultiplier+1) + MinGoldFlowerMultiplier
}


func GenerateRandomFreeSpins() int {
    r := rand.New(rand.NewSource(time.Now().UnixNano()))
    return r.Intn(MaxSilverFlowerSpins-MinSilverFlowerSpins+1) + MinSilverFlowerSpins
}

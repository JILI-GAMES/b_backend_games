package onepiece

import (
	"math/rand"
	"time"
)

const (
	Reels = 5
	Rows  = 3
)

// SymbolWeights are the chances used when a reel cell is filled.
var SymbolWeights = map[Symbol]float64{
	SymbolAirplane:   0.04,
	SymbolYacht:      0.05,
	SymbolCar:        0.06,
	SymbolMotorcycle: 0.07,
	SymbolA:          0.13,
	SymbolK:          0.14,
	SymbolQ:          0.16,
	SymbolJ:          0.20,
	SymbolWild:       0.03,
	SymbolScatter:    0.02,
}

// WeightedRandomSymbol picks one symbol from the reel weights.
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

// GenerateReels builds a 5x3 grid. Each cell is filled independently.
// Wild is not placed on the first reel.
func GenerateReels() [][]string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	reels := make([][]string, Reels)
	for reel := 0; reel < Reels; reel++ {
		reels[reel] = make([]string, Rows)
		for row := 0; row < Rows; row++ {
			symbol := WeightedRandomSymbol(r)
			if reel == 0 && symbol == SymbolWild {
				for symbol == SymbolWild {
					symbol = WeightedRandomSymbol(r)
				}
			}
			reels[reel][row] = string(symbol)
		}
	}
	return reels
}

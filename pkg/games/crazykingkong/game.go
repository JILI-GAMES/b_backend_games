package crazykingkong

import (
	"math/rand"
)


var BoulderMultipliers = map[BoulderType]struct {
	Min float64
	Max float64
}{
	BoulderGold:  {Min: 1.5, Max: 100.0},
	BoulderBlue:  {Min: 1.4, Max: 50.0},
	BoulderRed:   {Min: 1.3, Max: 20.0},
	BoulderWhite: {Min: 1.2, Max: 10.0},
}


var StoneMultipliers = map[StoneType]struct {
	Min float64
	Max float64
}{
	StoneGold:   {Min: 28.0, Max: 888.0},
	StoneSilver: {Min: 18.0, Max: 18.0},
	StoneBronze: {Min: 8.0, Max: 8.0},
}


var ValidBetAmounts = []float64{5,10,50,100}


func GenerateBoulderMultiplier(boulderType BoulderType) float64 {
	multiplierRange := BoulderMultipliers[boulderType]


	randomValue := rand.Float64()


	exponentialValue := 1.0 - (randomValue * randomValue * randomValue)

	multiplier := multiplierRange.Min + (exponentialValue * (multiplierRange.Max - multiplierRange.Min))


	return float64(int(multiplier*10)) / 10
}


func GenerateStoneMultiplier(stoneType StoneType) float64 {
	multiplierRange := StoneMultipliers[stoneType]

	if stoneType == StoneSilver || stoneType == StoneBronze {
		return multiplierRange.Min
	}


	randomValue := rand.Float64()
	exponentialValue := 1.0 - (randomValue * randomValue)

	multiplier := multiplierRange.Min + (exponentialValue * (multiplierRange.Max - multiplierRange.Min))


	return float64(int(multiplier))
}


func ShouldTriggerBonus() bool {

	return rand.Float64() < 0.10
}


func GenerateAvailableStones() []Stone {
	stoneTypes := []StoneType{StoneGold, StoneSilver, StoneBronze}
	stones := make([]Stone, 3)


	for i := 0; i < 3; i++ {
		randomType := stoneTypes[rand.Intn(len(stoneTypes))]
		stones[i] = Stone{
			Type:        randomType,
			DisplayName: string(randomType) + " stone",
		}
	}

	return stones
}


func ValidateBetAmount(betAmount float64) bool {
	for _, validAmount := range ValidBetAmounts {
		if betAmount == validAmount {
			return true
		}
	}
	return false
}


func ValidateBoulderType(boulderType BoulderType) bool {
	_, exists := BoulderMultipliers[boulderType]
	return exists
}


func ValidateStoneType(stoneType StoneType) bool {
	_, exists := StoneMultipliers[stoneType]
	return exists
}

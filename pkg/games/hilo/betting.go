package hilo

import (
	"log"
	"math"
)


var baseMultipliers = map[string]map[string]float64{

	"ACE_SPADES": {
		"higher":         1.04,
		"lower":          0.0,
		"same":           16.69,
		"higher_or_same": 0.0,
		"lower_or_same":  0.0,
	},
	"ACE_HEARTS": {
		"higher":         1.04,
		"lower":          0.0,
		"same":           16.69,
		"higher_or_same": 0.0,
		"lower_or_same":  0.0,
	},
	"ACE_DIAMONDS": {
		"higher":         1.04,
		"lower":          0.0,
		"same":           16.69,
		"higher_or_same": 0.0,
		"lower_or_same":  0.0,
	},
	"ACE_CLUBS": {
		"higher":         1.04,
		"lower":          0.0,
		"same":           16.69,
		"higher_or_same": 0.0,
		"lower_or_same":  0.0,
	},


	"TWO_SPADES": {
		"higher":         1.07,
		"lower":          7.15,
		"same":           16.69,
		"higher_or_same": 1.07,
		"lower_or_same":  7.15,
	},
	"TWO_HEARTS": {
		"higher":         1.07,
		"lower":          7.15,
		"same":           16.69,
		"higher_or_same": 1.07,
		"lower_or_same":  7.15,
	},
	"TWO_DIAMONDS": {
		"higher":         1.07,
		"lower":          7.15,
		"same":           16.69,
		"higher_or_same": 1.07,
		"lower_or_same":  7.15,
	},
	"TWO_CLUBS": {
		"higher":         1.07,
		"lower":          7.15,
		"same":           16.69,
		"higher_or_same": 1.07,
		"lower_or_same":  7.15,
	},


	"THREE_SPADES": {
		"higher":         1.16,
		"lower":          4.55,
		"same":           16.69,
		"higher_or_same": 1.16,
		"lower_or_same":  4.55,
	},
	"THREE_HEARTS": {
		"higher":         1.16,
		"lower":          4.55,
		"same":           16.69,
		"higher_or_same": 1.16,
		"lower_or_same":  4.55,
	},
	"THREE_DIAMONDS": {
		"higher":         1.16,
		"lower":          4.55,
		"same":           16.69,
		"higher_or_same": 1.16,
		"lower_or_same":  4.55,
	},
	"THREE_CLUBS": {
		"higher":         1.16,
		"lower":          4.55,
		"same":           16.69,
		"higher_or_same": 1.16,
		"lower_or_same":  4.55,
	},


	"FOUR_SPADES": {
		"higher":         1.28,
		"lower":          3.34,
		"same":           16.69,
		"higher_or_same": 1.28,
		"lower_or_same":  3.34,
	},
	"FOUR_HEARTS": {
		"higher":         1.28,
		"lower":          3.34,
		"same":           16.69,
		"higher_or_same": 1.28,
		"lower_or_same":  3.34,
	},
	"FOUR_DIAMONDS": {
		"higher":         1.28,
		"lower":          3.34,
		"same":           16.69,
		"higher_or_same": 1.28,
		"lower_or_same":  3.34,
	},
	"FOUR_CLUBS": {
		"higher":         1.28,
		"lower":          3.34,
		"same":           16.69,
		"higher_or_same": 1.28,
		"lower_or_same":  3.34,
	},


	"FIVE_SPADES": {
		"higher":         1.43,
		"lower":          2.64,
		"same":           16.69,
		"higher_or_same": 1.43,
		"lower_or_same":  2.64,
	},
	"FIVE_HEARTS": {
		"higher":         1.43,
		"lower":          2.64,
		"same":           16.69,
		"higher_or_same": 1.43,
		"lower_or_same":  2.64,
	},
	"FIVE_DIAMONDS": {
		"higher":         1.43,
		"lower":          2.64,
		"same":           16.69,
		"higher_or_same": 1.43,
		"lower_or_same":  2.64,
	},
	"FIVE_CLUBS": {
		"higher":         1.43,
		"lower":          2.64,
		"same":           16.69,
		"higher_or_same": 1.43,
		"lower_or_same":  2.64,
	},


	"SIX_SPADES": {
		"higher":         1.62,
		"lower":          2.18,
		"same":           16.69,
		"higher_or_same": 1.62,
		"lower_or_same":  2.18,
	},
	"SIX_HEARTS": {
		"higher":         1.62,
		"lower":          2.18,
		"same":           16.69,
		"higher_or_same": 1.62,
		"lower_or_same":  2.18,
	},
	"SIX_DIAMONDS": {
		"higher":         1.62,
		"lower":          2.18,
		"same":           16.69,
		"higher_or_same": 1.62,
		"lower_or_same":  2.18,
	},
	"SIX_CLUBS": {
		"higher":         1.62,
		"lower":          2.18,
		"same":           16.69,
		"higher_or_same": 1.62,
		"lower_or_same":  2.18,
	},


	"SEVEN_SPADES": {
		"higher":         1.85,
		"lower":          1.64,
		"same":           16.69,
		"higher_or_same": 1.85,
		"lower_or_same":  1.64,
	},
	"SEVEN_HEARTS": {
		"higher":         1.85,
		"lower":          1.64,
		"same":           16.69,
		"higher_or_same": 1.85,
		"lower_or_same":  1.64,
	},
	"SEVEN_DIAMONDS": {
		"higher":         1.85,
		"lower":          1.64,
		"same":           16.69,
		"higher_or_same": 1.85,
		"lower_or_same":  1.64,
	},
	"SEVEN_CLUBS": {
		"higher":         1.85,
		"lower":          1.64,
		"same":           16.69,
		"higher_or_same": 1.85,
		"lower_or_same":  1.64,
	},


	"EIGHT_SPADES": {
		"higher":         2.18,
		"lower":          1.62,
		"same":           16.69,
		"higher_or_same": 2.18,
		"lower_or_same":  1.62,
	},
	"EIGHT_HEARTS": {
		"higher":         2.18,
		"lower":          1.62,
		"same":           16.69,
		"higher_or_same": 2.18,
		"lower_or_same":  1.62,
	},
	"EIGHT_DIAMONDS": {
		"higher":         2.18,
		"lower":          1.62,
		"same":           16.69,
		"higher_or_same": 2.18,
		"lower_or_same":  1.62,
	},
	"EIGHT_CLUBS": {
		"higher":         2.18,
		"lower":          1.62,
		"same":           16.69,
		"higher_or_same": 2.18,
		"lower_or_same":  1.62,
	},


	"NINE_SPADES": {
		"higher":         2.64,
		"lower":          1.43,
		"same":           16.69,
		"higher_or_same": 2.64,
		"lower_or_same":  1.43,
	},
	"NINE_HEARTS": {
		"higher":         2.64,
		"lower":          1.43,
		"same":           16.69,
		"higher_or_same": 2.64,
		"lower_or_same":  1.43,
	},
	"NINE_DIAMONDS": {
		"higher":         2.64,
		"lower":          1.43,
		"same":           16.69,
		"higher_or_same": 2.64,
		"lower_or_same":  1.43,
	},
	"NINE_CLUBS": {
		"higher":         2.64,
		"lower":          1.43,
		"same":           16.69,
		"higher_or_same": 2.64,
		"lower_or_same":  1.43,
	},


	"TEN_SPADES": {
		"higher":         3.34,
		"lower":          1.28,
		"same":           16.69,
		"higher_or_same": 3.34,
		"lower_or_same":  1.28,
	},
	"TEN_HEARTS": {
		"higher":         3.34,
		"lower":          1.28,
		"same":           16.69,
		"higher_or_same": 3.34,
		"lower_or_same":  1.28,
	},
	"TEN_DIAMONDS": {
		"higher":         3.34,
		"lower":          1.28,
		"same":           16.69,
		"higher_or_same": 3.34,
		"lower_or_same":  1.28,
	},
	"TEN_CLUBS": {
		"higher":         3.34,
		"lower":          1.28,
		"same":           16.69,
		"higher_or_same": 3.34,
		"lower_or_same":  1.28,
	},


	"JACK_SPADES": {
		"higher":         4.55,
		"lower":          1.16,
		"same":           16.69,
		"higher_or_same": 4.55,
		"lower_or_same":  1.16,
	},
	"JACK_HEARTS": {
		"higher":         4.55,
		"lower":          1.16,
		"same":           16.69,
		"higher_or_same": 4.55,
		"lower_or_same":  1.16,
	},
	"JACK_DIAMONDS": {
		"higher":         4.55,
		"lower":          1.16,
		"same":           16.69,
		"higher_or_same": 4.55,
		"lower_or_same":  1.16,
	},
	"JACK_CLUBS": {
		"higher":         4.55,
		"lower":          1.16,
		"same":           16.69,
		"higher_or_same": 4.55,
		"lower_or_same":  1.16,
	},


	"QUEEN_SPADES": {
		"higher":         7.15,
		"lower":          1.07,
		"same":           16.69,
		"higher_or_same": 7.15,
		"lower_or_same":  1.07,
	},
	"QUEEN_HEARTS": {
		"higher":         7.15,
		"lower":          1.07,
		"same":           16.69,
		"higher_or_same": 7.15,
		"lower_or_same":  1.07,
	},
	"QUEEN_DIAMONDS": {
		"higher":         7.15,
		"lower":          1.07,
		"same":           16.69,
		"higher_or_same": 7.15,
		"lower_or_same":  1.07,
	},
	"QUEEN_CLUBS": {
		"higher":         7.15,
		"lower":          1.07,
		"same":           16.69,
		"higher_or_same": 7.15,
		"lower_or_same":  1.07,
	},


	"KING_SPADES": {
		"higher":         0.0,
		"lower":          1.04,
		"same":           16.69,
		"higher_or_same": 0.0,
		"lower_or_same":  0.0,
	},
	"KING_HEARTS": {
		"higher":         0.0,
		"lower":          1.04,
		"same":           16.69,
		"higher_or_same": 0.0,
		"lower_or_same":  0.0,
	},
	"KING_DIAMONDS": {
		"higher":         0.0,
		"lower":          1.04,
		"same":           16.69,
		"higher_or_same": 0.0,
		"lower_or_same":  0.0,
	},
	"KING_CLUBS": {
		"higher":         0.0,
		"lower":          1.04,
		"same":           16.69,
		"higher_or_same": 0.0,
		"lower_or_same":  0.0,
	},
}


func getCardRank(card string) string {
	if len(card) == 0 {
		return ""
	}


	return card
}


func getBaseMultipliers(card string) map[string]float64 {
	rank := getCardRank(card)
	if multipliers, exists := baseMultipliers[rank]; exists {
		return multipliers
	}

	return map[string]float64{
		"higher":         1.0,
		"lower":          1.0,
		"same":           16.69,
		"higher_or_same": 1.0,
		"lower_or_same":  1.0,
	}
}


func getJDBMultipliers(card string, multiplierModifier float64, previousWinningMultiplier float64) map[string]float64 {
	baseMultipliers := getBaseMultipliers(card)
	jdbMultipliers := make(map[string]float64)


	log.Printf("Base multipliers: %v", baseMultipliers)
	for betType, baseMultiplier := range baseMultipliers {
		if baseMultiplier > 0 {

			bonusStreak := 1.0 + (baseMultiplier * 0.00588)


			newMultiplier := previousWinningMultiplier * baseMultiplier * bonusStreak


			newMultiplier = applyMultiplierCap(newMultiplier)

			jdbMultipliers[betType] = roundToTwo(newMultiplier)
		} else {
			jdbMultipliers[betType] = 0.0
		}
	}

	return jdbMultipliers
}

const (
	HouseEdge     = 0.95
	MaxMultiplier = 1000.0
)


func GetBaseHiloOptions(currentCard string) []BetOption {

	baseMultipliers := getBaseMultipliers(currentCard)

	options := []BetOption{}


	options = append(options, BetOption{
		ID:         "higher",
		Name:       "HIGH",
		Multiplier: roundToTwo(baseMultipliers["higher"]),
		IsEnabled:  baseMultipliers["higher"] > 0,
	})


	options = append(options, BetOption{
		ID:         "lower",
		Name:       "LOW",
		Multiplier: roundToTwo(baseMultipliers["lower"]),
		IsEnabled:  baseMultipliers["lower"] > 0,
	})


	options = append(options, BetOption{
		ID:         "same",
		Name:       "SAME",
		Multiplier: roundToTwo(baseMultipliers["same"]),
		IsEnabled:  true,
	})


	options = append(options, BetOption{
		ID:         "higher_or_same",
		Name:       "HIGH OR SAME",
		Multiplier: roundToTwo(baseMultipliers["higher_or_same"]),
		IsEnabled:  baseMultipliers["higher_or_same"] > 0,
	})


	options = append(options, BetOption{
		ID:         "lower_or_same",
		Name:       "LOW OR SAME",
		Multiplier: roundToTwo(baseMultipliers["lower_or_same"]),
		IsEnabled:  baseMultipliers["lower_or_same"] > 0,
	})

	return options
}


func GetHiloOptions(currentCard string, position int, multiplierModifier float64, previousWinningMultiplier float64) []BetOption {

	jdbMultipliers := getJDBMultipliers(currentCard, multiplierModifier, previousWinningMultiplier)

	options := []BetOption{}


	options = append(options, BetOption{
		ID:         "higher",
		Name:       "HIGH",
		Multiplier: roundToTwo(jdbMultipliers["higher"]),
		IsEnabled:  jdbMultipliers["higher"] > 0,
	})


	options = append(options, BetOption{
		ID:         "lower",
		Name:       "LOW",
		Multiplier: roundToTwo(jdbMultipliers["lower"]),
		IsEnabled:  jdbMultipliers["lower"] > 0,
	})


	options = append(options, BetOption{
		ID:         "same",
		Name:       "SAME",
		Multiplier: roundToTwo(jdbMultipliers["same"]),
		IsEnabled:  true,
	})


	options = append(options, BetOption{
		ID:         "higher_or_same",
		Name:       "HIGH OR SAME",
		Multiplier: roundToTwo(jdbMultipliers["higher_or_same"]),
		IsEnabled:  jdbMultipliers["higher_or_same"] > 0,
	})


	options = append(options, BetOption{
		ID:         "lower_or_same",
		Name:       "LOW OR SAME",
		Multiplier: roundToTwo(jdbMultipliers["lower_or_same"]),
		IsEnabled:  jdbMultipliers["lower_or_same"] > 0,
	})

	return options
}


func GetBaseMultiplierForBet(currentCard string, betChoice string) float64 {
	baseMultipliers := getBaseMultipliers(currentCard)
	return roundToTwo(baseMultipliers[betChoice])
}


func GetMultiplierForBet(currentCard string, betChoice string, multiplierModifier float64, previousWinningMultiplier float64) float64 {
	jdbMultipliers := getJDBMultipliers(currentCard, multiplierModifier, previousWinningMultiplier)
	return roundToTwo(jdbMultipliers[betChoice])
}


func IsValidBetChoice(currentValue int, betChoice string) bool {
	switch betChoice {
	case "higher":
		return currentValue < 13
	case "lower":
		return currentValue > 1
	case "same", "higher_or_same", "lower_or_same":
		return true
	default:
		return false
	}
}


func CheckBetResult(currentValue, nextValue int, betChoice string) bool {
	switch betChoice {
	case "higher":
		return nextValue > currentValue
	case "lower":
		return nextValue < currentValue
	case "same":
		return nextValue == currentValue
	case "higher_or_same":
		return nextValue >= currentValue
	case "lower_or_same":
		return nextValue <= currentValue
	default:
		return false
	}
}


func FindLosingCard(currentValue int, betChoice string, remainingCards []string) string {
	for _, card := range remainingCards {
		cardValue := GetCardValue(card)
		if !CheckBetResult(currentValue, cardValue, betChoice) {
			return card
		}
	}
	return remainingCards[0]
}


func FindWinningCard(currentValue int, betChoice string, remainingCards []string) string {
	for _, card := range remainingCards {
		cardValue := GetCardValue(card)
		if CheckBetResult(currentValue, cardValue, betChoice) {
			return card
		}
	}
	return ""
}


func applyMultiplierCap(multiplier float64) float64 {
	if multiplier > MaxMultiplier {
		return MaxMultiplier
	}
	return multiplier
}

func roundToTwo(val float64) float64 {
	return math.Round(val*100) / 100
}

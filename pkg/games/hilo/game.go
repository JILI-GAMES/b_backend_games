package hilo

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"
)

var secretKey = []byte("hilo_secret_key_change_in_production")


var ranks = []string{"ACE", "TWO", "THREE", "FOUR", "FIVE", "SIX", "SEVEN", "EIGHT", "NINE", "TEN", "JACK", "QUEEN", "KING"}
var suits = []string{"SPADES", "CLUBS", "DIAMONDS", "HEARTS"}


func GenerateDeck(seed string) []string {

	h := sha256.Sum256([]byte(seed))
	seedInt := int64(0)
	for i := 0; i < 8; i++ {
		seedInt = (seedInt << 8) | int64(h[i])
	}

	rng := rand.New(rand.NewSource(seedInt))
	deck := []string{}

	for _, r := range ranks {
		for _, s := range suits {
			deck = append(deck, r+"_"+s)
		}
	}


	for i := len(deck) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}

	return deck
}


func GenerateDeckWithFirstCard(seed string, firstCard string) []string {

	h := sha256.Sum256([]byte(seed))
	seedInt := int64(0)
	for i := 0; i < 8; i++ {
		seedInt = (seedInt << 8) | int64(h[i])
	}

	rng := rand.New(rand.NewSource(seedInt))
	deck := []string{}


	for _, r := range ranks {
		for _, s := range suits {
			card := r + "_" + s
			if card != firstCard {
				deck = append(deck, card)
			}
		}
	}


	for i := len(deck) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}


	result := []string{firstCard}
	result = append(result, deck...)


	log.Printf("GenerateDeckWithFirstCard: seed=%s, firstCard=%s, result[0]=%s, deckLength=%d\n",
		seed, firstCard, result[0], len(result))


	if len(result) >= 5 {
		log.Printf("First 5 cards: %s, %s, %s, %s, %s", result[0], result[1], result[2], result[3], result[4])
	}

	return result
}


func ApplyRNGModifications(deck []string, modifications []RNGModification) []string {
	result := make([]string, len(deck))
	copy(result, deck)

	for _, mod := range modifications {
		if mod.Position < len(result) {
			result[mod.Position] = mod.ForcedCard
		}
	}

	return result
}


func HashDeck(deck []string) string {
	data := ""
	for _, c := range deck {
		data += c
	}
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}


func GetCardValue(card string) int {

	parts := strings.Split(card, "_")
	if len(parts) != 2 {
		return -1
	}

	rank := parts[0]

	for i, r := range ranks {
		if r == rank {
			return i + 1
		}
	}
	return -1
}


func ComputeHMAC(seed string, position int, accumulated float64, betAmount float64) string {
	data := fmt.Sprintf("%s|%d|%.6f|%.6f", seed, position, accumulated, betAmount)
	h := hmac.New(sha256.New, secretKey)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}


func VerifyHMAC(seed string, position int, accumulated float64, betAmount float64, signature string) bool {
	expected := ComputeHMAC(seed, position, accumulated, betAmount)
	return hmac.Equal([]byte(expected), []byte(signature))
}


func GenerateUniqueSeed() string {
	timestamp := time.Now().UnixNano()
	random := rand.Int63()
	return fmt.Sprintf("%d_%d", timestamp, random)
}

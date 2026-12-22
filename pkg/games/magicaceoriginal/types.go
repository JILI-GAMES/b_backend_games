package magicaceoriginal

import "fmt"


type Symbol string

const (
    SymbolACE       Symbol = "Ace"
    SymbolKING      Symbol = "King"
    SymbolQUEEN     Symbol = "Queen"
    SymbolJACK      Symbol = "Jack"
    SymbolHeart     Symbol = "Heart"
    SymbolSpade     Symbol = "Spade"
    SymbolClub      Symbol = "Club"
    SymbolDiamond   Symbol = "Diamond"
    SymbolTarget    Symbol = "target"
    SymbolWild      Symbol = "wild"
)


const (
    ModeSuperJoker = "super_joker"
    ModeBigJoker   = "big_joker"
    ModeSmallJoker = "small_joker"
)


type Position struct {
    Reel int `json:"reel"`
    Row  int `json:"row"`
}


type JokerCard struct {
    Position Position `json:"position"`
    Mode     string   `json:"mode"`
}


func (jc *JokerCard) ValidateMode() error {
    switch jc.Mode {
    case ModeSuperJoker, ModeBigJoker, ModeSmallJoker:
        return nil
    default:
        return fmt.Errorf("invalid joker card mode: %s", jc.Mode)
    }
}


type WinDetail struct {
    Symbols     []string   `json:"symbols"`
    Payline     []Position `json:"payline"`
    Payout      float64    `json:"payout"`
    GoldenCards []Position `json:"goldenCards"`
}


type SpecialSymbols struct {
    GoldenCards   []Position  `json:"goldenCards"`
    JokerCards    []JokerCard `json:"jokerCards"`
    TargetSymbols []Position  `json:"targetSymbols"`
}


type BaseGameCollector struct {
    CollectedCount  int  `json:"collectedCount"`
    IsActive        bool `json:"isActive"`
    RemainingRounds int  `json:"remainingRounds"`
}


type FreeSpinsCollector struct {
    UpgradeCount int `json:"upgradeCount"`
    MaxUpgrades  int `json:"maxUpgrades"`
}


type GameState struct {
    Bet struct {
        Amount          float64 `json:"amount"`
        Multiplier      int     `json:"multiplier"`
        ExtraBetEnabled bool    `json:"extraBetEnabled"`
    } `json:"bet"`
    GameMode         string    `json:"gameMode"`
    FreeSpins        struct {
        Remaining     int `json:"remaining"`
        TotalAwarded  int `json:"totalAwarded"`
        Retriggers    int `json:"retriggers"`
    } `json:"freeSpins"`
    Reels                [][]string         `json:"reels"`
    JokerCards           []JokerCard        `json:"jokerCards"`
    BoomingMultiplier    int                `json:"boomingMultiplier"`
    BaseGameCollector    BaseGameCollector  `json:"baseGameCollector"`
    FreeSpinsCollector   FreeSpinsCollector `json:"freeSpinsCollector"`
    TotalWin             float64            `json:"totalWin"`
    Cascading            bool               `json:"cascading"`
    TargetCount          int                `json:"targetCount"`
    LastWinDetails       []WinDetail        `json:"lastWinDetails"`
    SpecialSymbols       SpecialSymbols     `json:"specialSymbols"`
    CascadeCount         int                `json:"cascadeCount"`
}


type SpinRequest struct {
    GameState GameState `json:"gameState"`
    ClientID  string    `json:"client_id"`
    GameID    string    `json:"game_id"`
    PlayerID  string    `json:"player_id"`
    BetID     string    `json:"bet_id"`
}


type CascadeRequest struct {
    GameState GameState `json:"gameState"`
    ClientID  string    `json:"client_id"`
    GameID    string    `json:"game_id"`
    PlayerID  string    `json:"player_id"`
    BetID     string    `json:"bet_id"`
}


type FeatureBuyRequest struct {
    GameState GameState `json:"gameState"`
    ClientID  string    `json:"client_id"`
    GameID    string    `json:"game_id"`
    PlayerID  string    `json:"player_id"`
    BetID     string    `json:"bet_id"`
}


type SpinResponse struct {
    Status     string      `json:"status"`
    Message    string      `json:"message"`
    GameState  GameState   `json:"gameState"`
    WinDetails []WinDetail `json:"winDetails"`
    TotalCost  float64     `json:"totalCost"`
}


type CascadeResponse struct {
    Status     string      `json:"status"`
    Message    string      `json:"message"`
    GameState  GameState   `json:"gameState"`
    WinDetails []WinDetail `json:"winDetails"`
    TotalCost  float64     `json:"totalCost"`
}


type FeatureBuyResponse struct {
    Status     string      `json:"status"`
    Message    string      `json:"message"`
    GameState  GameState   `json:"gameState"`
    WinDetails []WinDetail `json:"winDetails"`
    TotalCost  float64     `json:"totalCost"`
}

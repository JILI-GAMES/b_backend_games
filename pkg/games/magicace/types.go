package magicace

import "fmt"


type Symbol string

const (
    SymbolACE       Symbol = "Ace"
    SymbolKING       Symbol = "King"
    SymbolQUEEN       Symbol = "Queen"
    SymbolJACK       Symbol = "Jack"
    SymbolHeart   Symbol = "Heart"
    SymbolSpade   Symbol = "Spade"
    SymbolClub    Symbol = "Club"
    SymbolDiamond Symbol = "Diamond"
    SymbolScatter Symbol = "scatter"
    SymbolWild    Symbol = "wild"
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
    Position        Position `json:"position"`
    Mode            string   `json:"mode"`
    RemainingRounds int      `json:"remainingRounds"`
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
    Symbols      []string   `json:"symbols"`
    Payline      []Position `json:"payline"`
    Payout       float64    `json:"payout"`
    GoldenCards  []Position `json:"goldenCards"`
}


type SpecialSymbols struct {
    GoldenCards   []Position  `json:"goldenCards"`
    JokerCards    []JokerCard `json:"jokerCards"`
    TargetSymbols   []Position `json:"targetSymbols"`
    NewTargetSymbols []Position `json:"newTargetSymbols"`
}


type GameState struct {
    Bet struct {
        Amount         float64 `json:"amount"`
        Multiplier     int     `json:"multiplier"`
        ExtraBetEnabled bool    `json:"extraBetEnabled"`
    } `json:"bet"`
    GameMode        string        `json:"gameMode"`
    FreeSpins       struct {
        Remaining        int `json:"remaining"`
        TotalAwarded     int `json:"totalAwarded"`
        ScattersTriggered int `json:"scattersTriggered"`
    } `json:"freeSpins"`
    Reels           [][]string    `json:"reels"`
    JokerCards      []JokerCard   `json:"jokerCards"`
    BoomingMultiplier int         `json:"boomingMultiplier"`
    TotalWin        float64       `json:"totalWin"`
    Cascading       bool          `json:"cascading"`
    ScatterCount    int           `json:"scatterCount"`
    LastWinDetails  []WinDetail   `json:"lastWinDetails"`
    SpecialSymbols  SpecialSymbols `json:"specialSymbols"`
    CascadeCount    int           `json:"cascadeCount"`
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
    Option    int       `json:"option"`
    ClientID  string    `json:"client_id"`
    GameID    string    `json:"game_id"`
    PlayerID  string    `json:"player_id"`
    BetID     string    `json:"bet_id"`
}


type SpinResponse struct {
    Status       string     `json:"status"`
    Message      string     `json:"message"`
    GameState    GameState  `json:"gameState"`
    WinDetails   []WinDetail `json:"winDetails"`
    TotalCost    float64    `json:"totalCost"`
    ReturnToSpin bool       `json:"returnToSpin,omitempty"`
}


type CascadeResponse struct {
    Status                   string     `json:"status"`
    Message                  string     `json:"message"`
    GameState                GameState  `json:"gameState"`
    WinDetails               []WinDetail `json:"winDetails"`
    TotalCost                float64    `json:"totalCost"`
    NeedsSuperJokerProcessing bool       `json:"needsSuperJokerProcessing,omitempty"`
}


type FeatureBuyResponse struct {
    Status     string     `json:"status"`
    Message    string     `json:"message"`
    GameState  GameState  `json:"gameState"`
    WinDetails []WinDetail `json:"winDetails"`
    TotalCost  float64    `json:"totalCost"`
}

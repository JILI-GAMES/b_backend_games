package superace_deluxe


type Card struct {
    Name       string `json:"name"`
    Substitute string `json:"substitute"`
    Golden     bool   `json:"golden"`
    Transformed bool  `json:"transformed"`
}


type GameState struct {
    FreeSpins       int        `json:"freeSpins"`
    AmountWon       float64    `json:"amountWon"`
    ComboMultiplier int        `json:"comboMultiplier"`
    Cards           [5][4]Card `json:"cards"`
    Mode            string     `json:"mode"`
    BetAmount       float64    `json:"betAmount"`
}


type SpinRequest struct {
    Game struct {
        ID     string `json:"id"`
        Name   string `json:"name"`
        Mode   string `json:"mode"`
    } `json:"game"`
    BetAmount       float64    `json:"betAmount"`
    ClientID        string     `json:"clientId"`
    PlayerID        string     `json:"playerId"`
    BetID           string     `json:"betId"`
    Action          string     `json:"action"`
    Cards           [5][4]Card `json:"cards,omitempty"`
    ComboMultiplier int        `json:"comboMultiplier,omitempty"`
    FreeSpins       int        `json:"freeSpins,omitempty"`
}


type SpinResponse struct {
    Status  int       `json:"status"`
    Message string    `json:"message"`
    Data    GameState `json:"data"`
}


type RNGRequest struct {
    ClientID        string  `json:"client_id"`
    GameID          string  `json:"game_id"`
    PlayerID        string  `json:"player_id"`
    BetID           string  `json:"bet_id"`
    RTP             float64 `json:"rtp"`
    PayoutMultiplier float64 `json:"payout_multiplier"`
    RequestSalt     string  `json:"request_salt"`
    BetAmount       float64 `json:"bet_amount"`
}


type RNGResponse struct {
    PrefOutcome string  `json:"pref_outcome"`
    WinAmount   float64 `json:"win_amount"`
    WinProb     float64 `json:"win_prob"`
}


type RowBasedCard struct {
    Name        string `json:"name"`
    Substitute  string `json:"substitute"`
    Golden      bool   `json:"golden"`
    Transformed bool   `json:"transformed"`
}


type RowBasedGameState struct {
    FreeSpins       int              `json:"freeSpins"`
    AmountWon       float64          `json:"amountWon"`
    ComboMultiplier int              `json:"comboMultiplier"`
    Cards           [4][5]RowBasedCard `json:"cards"`
    Mode            string           `json:"mode"`
    BetAmount       float64          `json:"betAmount"`
}


type RowBasedSpinResponse struct {
    Status  int            `json:"status"`
    Message string         `json:"message"`
    Data    RowBasedGameState `json:"data"`
}


type RowBasedSpinRequest struct {
    Game struct {
        ID     string `json:"id"`
        Name   string `json:"name"`
        Mode   string `json:"mode"`
    } `json:"game"`
    BetAmount       float64         `json:"betAmount"`
    ClientID        string          `json:"clientId"`
    PlayerID        string          `json:"playerId"`
    BetID           string          `json:"betId"`
    Action          string          `json:"action"`
    Cards           [4][5]RowBasedCard `json:"cards,omitempty"`
    ComboMultiplier int             `json:"comboMultiplier,omitempty"`
    FreeSpins       int             `json:"freeSpins,omitempty"`
}


func (gs *GameState) ConvertToRowBased() RowBasedGameState {
    rowBased := RowBasedGameState{
        FreeSpins:       gs.FreeSpins,
        AmountWon:       gs.AmountWon,
        ComboMultiplier: gs.ComboMultiplier,
        Mode:            gs.Mode,
        BetAmount:       gs.BetAmount,
    }


    for row := 0; row < 4; row++ {
        for reel := 0; reel < 5; reel++ {
            rowBased.Cards[row][reel] = RowBasedCard{
                Name:        gs.Cards[reel][row].Name,
                Substitute:  gs.Cards[reel][row].Substitute,
                Golden:      gs.Cards[reel][row].Golden,
                Transformed: gs.Cards[reel][row].Transformed,
            }
        }
    }

    return rowBased
}


func ConvertToReelBased(rowBasedCards [4][5]RowBasedCard) [5][4]Card {
    var reelBased [5][4]Card


    for row := 0; row < 4; row++ {
        for reel := 0; reel < 5; reel++ {
            reelBased[reel][row] = Card{
                Name:        rowBasedCards[row][reel].Name,
                Substitute:  rowBasedCards[row][reel].Substitute,
                Golden:      rowBasedCards[row][reel].Golden,
                Transformed: rowBasedCards[row][reel].Transformed,
            }
        }
    }

    return reelBased
}

package kong


type WinningPosition struct {
	Symbol   string `json:"symbol"`
	Reel     int    `json:"reel"`
	Row      int    `json:"row"`
	Count    int    `json:"count"`
	Ways     int    `json:"ways"`
	WinValue float64 `json:"win_value"`
}


type SpinRequest struct {
	ClientID          string  `json:"client_id"`
	GameID            string  `json:"game_id"`
	PlayerID          string  `json:"player_id"`
	BetID             string  `json:"bet_id"`
	BetAmount         float64 `json:"bet_amount"`
	IsFreeSpin        bool    `json:"is_free_spin"`
	FreeSpinCount     int     `json:"free_spin_count"`
	BonusMultiplier   int     `json:"bonus_multiplier"`
	OriginalBetAmount float64 `json:"original_bet_amount"`
}


type SpinResponse struct {
	Status            string     `json:"status"`
	Message           string     `json:"message"`
	Reels             [][]string `json:"reels"`
	WinAmount         float64    `json:"win_amount"`
	IsFreeSpin        bool       `json:"is_free_spin"`
	FreeSpinCount     int        `json:"free_spin_count"`
	BonusMultiplier   int        `json:"bonus_multiplier"`
	FreeSpinTriggered bool       `json:"free_spin_triggered"`
	WinningPositions  []WinningPosition `json:"winning_positions"`
}

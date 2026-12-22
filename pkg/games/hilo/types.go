package hilo


type RNGModification struct {
	Position     int    `json:"position"`
	OriginalCard string `json:"original_card"`
	ForcedCard   string `json:"forced_card"`
}


type GameState struct {
	Seed                      string            `json:"seed"`
	DeckHash                  string            `json:"deck_hash"`
	CurrentCard               string            `json:"current_card"`
	UnityCard                 string            `json:"unity_card,omitempty"`
	Position                  int               `json:"position"`
	BetAmount                 float64           `json:"bet_amount"`
	SkipsUsed                 int               `json:"skips_used"`
	SkipsRemaining            int               `json:"skips_remaining"`
	MaxSkips                  int               `json:"max_skips"`
	MultiplierModifier        float64           `json:"multiplier_modifier"`
	PreviousWinningMultiplier float64           `json:"previous_winning_multiplier"`
	GameHistory               []Card            `json:"game_history"`
	RNGModifications          []RNGModification `json:"rng_modifications,omitempty"`
	IsGameOver                bool              `json:"is_game_over"`
	FinalWin                  float64           `json:"final_win"`
}


type Card struct {
	Card     string `json:"card"`
	Value    int    `json:"value"`
	Position int    `json:"position"`
}


type BetOption struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Multiplier float64 `json:"multiplier"`
	IsEnabled  bool    `json:"is_enabled"`
}


type GuessResult struct {
	Success        bool    `json:"success"`
	NextCard       string  `json:"next_card"`
	NextValue      int     `json:"next_value"`
	PayoutMultiple float64 `json:"payout_multiple"`
	TotalWinAmount float64 `json:"total_win_amount"`
	WasCorrect     bool    `json:"was_correct"`
	Forced         bool    `json:"forced"`
}


type StartGameRequest struct {
	ClientID  string  `json:"client_id"`
	GameID    string  `json:"game_id"`
	PlayerID  string  `json:"player_id"`
	BetID     string  `json:"bet_id"`
	BetAmount float64 `json:"bet_amount"`
	Card      string  `json:"card,omitempty"`
}


type StartGameResponse struct {
	Status     string      `json:"status"`
	Message    string      `json:"message"`
	GameState  GameState   `json:"game_state"`
	BetOptions []BetOption `json:"bet_options"`
	Signature  string      `json:"signature"`
}


type GuessRequest struct {
	ClientID  string    `json:"client_id"`
	GameID    string    `json:"game_id"`
	PlayerID  string    `json:"player_id"`
	BetID     string    `json:"bet_id"`
	GameState GameState `json:"game_state"`
	BetChoice string    `json:"bet_choice"`
	Signature string    `json:"signature"`
}


type GuessResponse struct {
	Status      string      `json:"status"`
	Message     string      `json:"message"`
	GameState   GameState   `json:"game_state"`
	GuessResult GuessResult `json:"guess_result"`
	BetOptions  []BetOption `json:"bet_options"`
	Signature   string      `json:"signature"`
}


type SkipRequest struct {
	ClientID  string    `json:"client_id"`
	GameID    string    `json:"game_id"`
	PlayerID  string    `json:"player_id"`
	BetID     string    `json:"bet_id"`
	GameState GameState `json:"game_state"`
	Signature string    `json:"signature"`
}


type SkipResponse struct {
	Status     string      `json:"status"`
	Message    string      `json:"message"`
	GameState  GameState   `json:"game_state"`
	BetOptions []BetOption `json:"bet_options"`
	Signature  string      `json:"signature"`
}


type CashoutRequest struct {
	ClientID  string    `json:"client_id"`
	GameID    string    `json:"game_id"`
	PlayerID  string    `json:"player_id"`
	BetID     string    `json:"bet_id"`
	GameState GameState `json:"game_state"`
	Signature string    `json:"signature"`
}


type CashoutResponse struct {
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	FinalWin  float64   `json:"final_win"`
	GameState GameState `json:"game_state"`
}


type VerifyRequest struct {
	Seed string `json:"seed"`
}


type VerifyResponse struct {
	Status   string   `json:"status"`
	Seed     string   `json:"seed"`
	Deck     []string `json:"deck"`
	DeckHash string   `json:"deck_hash"`
}


type PreviewRequest struct {
	ClientID  string  `json:"client_id"`
	GameID    string  `json:"game_id"`
	PlayerID  string  `json:"player_id"`
	BetAmount float64 `json:"bet_amount"`
	Card      string  `json:"card,omitempty"`
}


type PreviewResponse struct {
	Status      string      `json:"status"`
	Message     string      `json:"message"`
	CurrentCard string      `json:"current_card"`
	BetOptions  []BetOption `json:"bet_options"`
}


type PreviewSkipRequest struct {
	ClientID    string `json:"client_id"`
	GameID      string `json:"game_id"`
	PlayerID    string `json:"player_id"`
	CurrentCard string `json:"current_card"`
}


type PreviewSkipResponse struct {
	Status      string      `json:"status"`
	Message     string      `json:"message"`
	CurrentCard string      `json:"current_card"`
	BetOptions  []BetOption `json:"bet_options"`
}

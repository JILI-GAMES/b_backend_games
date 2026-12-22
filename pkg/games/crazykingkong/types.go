package crazykingkong


type BoulderType string

const (
	BoulderGold  BoulderType = "gold"
	BoulderBlue  BoulderType = "blue"
	BoulderRed   BoulderType = "red"
	BoulderWhite BoulderType = "white"
)


type StoneType string

const (
	StoneGold   StoneType = "gold"
	StoneSilver StoneType = "silver"
	StoneBronze StoneType = "bronze"
)


type CrushRequest struct {
	ClientID     string      `json:"client_id"`
	GameID       string      `json:"game_id"`
	PlayerID     string      `json:"player_id"`
	BetID        string      `json:"bet_id"`
	BetAmount    float64     `json:"bet_amount"`
	BoulderType  BoulderType `json:"boulder_type"`
}


type BonusGameRequest struct {
	ClientID  string    `json:"client_id"`
	GameID    string    `json:"game_id"`
	PlayerID  string    `json:"player_id"`
	BetID     string    `json:"bet_id"`
	BetAmount float64   `json:"bet_amount"`
	StoneType StoneType `json:"stone_type"`
}


type CrushResponse struct {
	Status           string  `json:"status"`
	Message          string  `json:"message"`
	BoulderType      string  `json:"boulder_type"`
	BoulderBroken    bool    `json:"boulder_broken"`
	Multiplier       float64 `json:"multiplier"`
	WinAmount        float64 `json:"win_amount"`
	BonusTriggered   bool    `json:"bonus_triggered"`
	AvailableStones  []Stone `json:"available_stones,omitempty"`
}


type BonusGameResponse struct {
	Status     string  `json:"status"`
	Message    string  `json:"message"`
	StoneType  string  `json:"stone_type"`
	Multiplier float64 `json:"multiplier"`
	WinAmount  float64 `json:"win_amount"`
}


type Stone struct {
	Type        StoneType `json:"type"`
	DisplayName string    `json:"display_name"`
}

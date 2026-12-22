package winningmask


type Symbol string

const (
    SymbolPurpleMask   Symbol = "PurpleMask"
    SymbolOrangeMask   Symbol = "OrangeMask"
    SymbolGreenMask    Symbol = "GreenMask"
    SymbolYellowMask   Symbol = "YellowMask"
    SymbolBlueMask     Symbol = "BlueMask"
    SymbolA            Symbol = "A"
    SymbolK            Symbol = "K"
    SymbolQ            Symbol = "Q"
    SymbolJ            Symbol = "J"
    Symbol10           Symbol = "10"
    SymbolWild         Symbol = "Wild"
    SymbolBonus        Symbol = "Bonus"
    SymbolMaskReel     Symbol = "MaskReel"
)


type Position struct {
    Reel int `json:"reel"`
    Row  int `json:"row"`
}


type WinDetail struct {
    Symbol    string     `json:"symbol"`
    Count     int        `json:"count"`
    Payout    float64    `json:"payout"`
    Positions []Position `json:"positions"`
}


type Stage1Result struct {
    Reels      [][]string  `json:"reels"`
    WinAmount  float64     `json:"win_amount"`
    WinDetails []WinDetail `json:"win_details"`
}


type TransformationResult struct {
    MaskType     Symbol      `json:"mask_type"`
    Reels        [][]string  `json:"reels"`
    WinAmount    float64     `json:"win_amount"`
    WinDetails   []WinDetail `json:"win_details"`
}


type CombinedScenario struct {
    Stage1Win       float64              `json:"stage1_win"`
    Stage2Win       float64              `json:"stage2_win"`
    TotalWin        float64              `json:"total_win"`
    Stage1Reels     [][]string           `json:"stage1_reels"`
    Stage2Reels     [][]string           `json:"stage2_reels,omitempty"`
    Stage1Details   []WinDetail          `json:"stage1_details"`
    Stage2Details   []WinDetail          `json:"stage2_details,omitempty"`
    MaskType        string               `json:"mask_type,omitempty"`
    HasTransform    bool                 `json:"has_transform"`
}


type SpinRequest struct {
    BetAmount            float64 `json:"bet_amount"`
    IsFreeSpin           bool    `json:"is_free_spin"`
    CurrentFreeSpinIndex int     `json:"current_free_spin_index"`
    RemainingFreeSpins   int     `json:"remaining_free_spins"`
    TotalFreeSpinsAwarded int    `json:"total_free_spins_awarded"`
    ClientID             string  `json:"client_id"`
    GameID               string  `json:"game_id"`
    PlayerID             string  `json:"player_id"`
    BetID                string  `json:"bet_id"`
}


type SpinResponse struct {

    Stage1Reels           [][]string  `json:"stage1_reels"`
    Stage1WinAmount       float64     `json:"stage1_win_amount"`
    Stage1WinDetails      []WinDetail `json:"stage1_win_details"`


    Stage2Reels           [][]string  `json:"stage2_reels,omitempty"`
    Stage2WinAmount       float64     `json:"stage2_win_amount,omitempty"`
    Stage2WinDetails      []WinDetail `json:"stage2_win_details,omitempty"`


    TotalWinAmount        float64     `json:"total_win_amount"`
    MaskTransformationUsed bool       `json:"mask_transformation_used"`
    SelectedMaskType      string      `json:"selected_mask_type,omitempty"`


    BonusCount            int         `json:"bonus_count"`
    BonusWinAmount        float64     `json:"bonus_win_amount"`
    BonusPositions        []Position  `json:"bonus_positions"`
    MaskReelCount         int         `json:"mask_reel_count"`
    MaskReelPositions     []Position  `json:"mask_reel_positions"`
    FreeSpinTriggered     bool        `json:"free_spin_triggered"`
    FreeSpinRetriggered   bool        `json:"free_spin_retriggered"`
    MaskReelTriggered     bool        `json:"mask_reel_triggered"`


    IsFreeSpin            bool        `json:"is_free_spin"`
    RemainingFreeSpins    int         `json:"remaining_free_spins"`
    CurrentFreeSpinIndex  int         `json:"current_free_spin_index"`
    TotalFreeSpinsAwarded int         `json:"total_free_spins_awarded"`
    BetAmount             float64     `json:"bet_amount"`
    BetMultiplier         int         `json:"bet_multiplier"`
}


type MaskReelBonusRequest struct {
    ClientID    string `json:"client_id"`
    GameID      string `json:"game_id"`
    PlayerID    string `json:"player_id"`
    BetID       string `json:"bet_id"`
    BetAmount   float64 `json:"bet_amount"`
}


type MaskReelBonusResponse struct {
    Multiplier  int     `json:"multiplier"`
    WinAmount   float64 `json:"win_amount"`
}

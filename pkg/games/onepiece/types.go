package onepiece

// Symbol is one icon that can land on a reel.
type Symbol string

const (
	SymbolAirplane   Symbol = "Airplane"
	SymbolYacht      Symbol = "Yacht"
	SymbolCar        Symbol = "Car"
	SymbolMotorcycle Symbol = "Motorcycle"
	SymbolA          Symbol = "A"
	SymbolK          Symbol = "K"
	SymbolQ          Symbol = "Q"
	SymbolJ          Symbol = "J"
	SymbolScatter    Symbol = "Scatter"
	SymbolWild       Symbol = "Wild"
)

// SpinResponse returns only the generated reel grid.
type SpinResponse struct {
	Reels [][]string `json:"reels"`
}

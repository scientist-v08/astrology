package dto

// ---------------------------------------------------------------------------
// Public types
// ---------------------------------------------------------------------------

// Result is what the controller receives. New balas get added as fields.
type ShadbalaResult struct {
	Sthana SthanaBalaResult `json:"sthana"`
	Dig    DigBalaResult    `json:"dig"`
	Drik   DrikBalaResult   `json:"drik"`
	Kaala  KaalaBalaResult  `json:"kaala"`
	Chesta ChestaBalaResult `json:"chesta"`
}

type DigBalaResult struct {
	Values map[Raashyadhipati]float64 `json:"values"` // Virupas
}

type DrikBalaResult struct {
	Values map[Raashyadhipati]float64 `json:"values"` // can be negative
}

type ChestaBalaResult struct {
	Values map[Raashyadhipati]float64 `json:"values"`
}

type KaalaBalaResult struct {
	Nathonnata map[Raashyadhipati]float64 `json:"nathonnata"`
	Paksha     map[Raashyadhipati]float64 `json:"paksha"`
	Tribhaga   map[Raashyadhipati]float64 `json:"tribhaga"`
	Ayana      map[Raashyadhipati]float64 `json:"ayana"`
	Abda       map[Raashyadhipati]float64 `json:"abda"`
	Masa       map[Raashyadhipati]float64 `json:"masa"`
	Vara       map[Raashyadhipati]float64 `json:"vara"`
	Hora       map[Raashyadhipati]float64 `json:"hora"`
	// Yuddha     map[models.Raashyadhipati]float64 `json:"yuddha"`
	Total map[Raashyadhipati]float64 `json:"total"`
}

type Dignity string

// SaptavargaEntry explains how one varga contributed to Saptavarga Bala.
type SaptavargaEntry struct {
	Varga   string  `json:"varga"`
	Sign    int     `json:"sign"` // index in constants.RaashiOrder
	Dignity Dignity `json:"dignity"`
	Virupas float64 `json:"virupas"`
}

// SthanaBala is the full breakdown for one graha.
type SthanaBala struct {
	Uchcha     float64 `json:"uchcha"`
	Saptavarga float64 `json:"saptavarga"`
	OjaYugma   float64 `json:"ojaYugma"`
	Kendra     float64 `json:"kendra"`
	Drekkana   float64 `json:"drekkana"`

	Total      float64 `json:"total"`      // Virupas
	TotalRupas float64 `json:"totalRupas"` // Total / 60

	Required     float64 `json:"required"`     // minimum per Parashara
	Ratio        float64 `json:"ratio"`        // Total / Required (before Drik Bala)
	MeetsMinimum bool    `json:"meetsMinimum"` // Total >= Required (before Drik Bala)

	SaptavargaDetail []SaptavargaEntry `json:"saptavargaDetail"`
}

// SthanaBalaResult is keyed by graha.
type SthanaBalaResult map[Raashyadhipati]SthanaBala

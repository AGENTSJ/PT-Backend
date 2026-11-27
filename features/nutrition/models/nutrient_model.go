package models

// MacroUnit is the unit every MacroNutrients value is in.
const MacroUnit = "g"

// MacroNutrients is one macro value of a Food per 100 g (e.g. protein = 12 g).
type MacroNutrients struct {
	ID       int64         `json:"id"`
	Nutrient MacroNutrient `json:"nutrient"`
	Unit     string        `json:"unit"` // always MacroUnit
	Value    float64       `json:"value"`
}

// MicroNutrients is one micro value of a Food per 100 g (e.g. iron = 2.1 mg).
type MicroNutrients struct {
	ID       int64               `json:"id"`
	Nutrient MicroNutrient       `json:"nutrient"`
	Unit     MicroMeasurableUnit `json:"unit"`
	Value    float64             `json:"value"`
}

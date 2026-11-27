package models

// MealCode identifies which meal of the day a Meal is.
type MealCode string

const (
	MealCodeBreakFast     MealCode = "BreakFast"
	MealCodeMorningSnacks MealCode = "MorningSnacks"
	MealCodeLunch         MealCode = "Lunch"
	MealCodeEveningSnacks MealCode = "EveningSnacks"
	MealCodeDinner        MealCode = "Dinner"
)

// DayMealCodes are the meals every Day has, in display order.
var DayMealCodes = []MealCode{
	MealCodeBreakFast,
	MealCodeMorningSnacks,
	MealCodeLunch,
	MealCodeEveningSnacks,
	MealCodeDinner,
}

// MacroNutrient identifies which macro a MacroNutrients row holds.
type MacroNutrient string

const (
	MacroNutrientProtein      MacroNutrient = "protein"
	MacroNutrientFat          MacroNutrient = "fat"
	MacroNutrientCarbohydrate MacroNutrient = "carbohydrate"
	MacroNutrientFiber        MacroNutrient = "fiber"
)

// MicroNutrient identifies which micro a MicroNutrients row holds.
type MicroNutrient string

const (
	MicroNutrientVitaminA        MicroNutrient = "vitaminA"
	MicroNutrientVitaminC        MicroNutrient = "vitaminC"
	MicroNutrientVitaminD        MicroNutrient = "vitaminD"
	MicroNutrientVitaminE        MicroNutrient = "vitaminE"
	MicroNutrientVitaminK        MicroNutrient = "vitaminK"
	MicroNutrientThiamin         MicroNutrient = "thiamin"
	MicroNutrientRiboflavin      MicroNutrient = "riboflavin"
	MicroNutrientNiacin          MicroNutrient = "niacin"
	MicroNutrientVitaminB6       MicroNutrient = "vitaminB6"
	MicroNutrientFolate          MicroNutrient = "folate"
	MicroNutrientVitaminB12      MicroNutrient = "vitaminB12"
	MicroNutrientPantothenicAcid MicroNutrient = "pantothenicAcid"
	MicroNutrientBiotin          MicroNutrient = "biotin"
	MicroNutrientCalcium         MicroNutrient = "calcium"
	MicroNutrientIron            MicroNutrient = "iron"
	MicroNutrientMagnesium       MicroNutrient = "magnesium"
	MicroNutrientPhosphorus      MicroNutrient = "phosphorus"
	MicroNutrientPotassium       MicroNutrient = "potassium"
	MicroNutrientSodium          MicroNutrient = "sodium"
	MicroNutrientZinc            MicroNutrient = "zinc"
	MicroNutrientCopper          MicroNutrient = "copper"
	MicroNutrientManganese       MicroNutrient = "manganese"
	MicroNutrientSelenium        MicroNutrient = "selenium"
	MicroNutrientIodine          MicroNutrient = "iodine"
	MicroNutrientChromium        MicroNutrient = "chromium"
	MicroNutrientMolybdenum      MicroNutrient = "molybdenum"
	MicroNutrientFluoride        MicroNutrient = "fluoride"
	MicroNutrientChloride        MicroNutrient = "chloride"
)

// MicroMeasurableUnit is the unit a MicroNutrients value is measured in.
type MicroMeasurableUnit string

const (
	MicroUnitMcg MicroMeasurableUnit = "mcg"
	MicroUnitMg  MicroMeasurableUnit = "mg"
)

// MicroNutrientUnits is the unit each micro must be stored in. Day totals add
// values up, so every food has to use the same unit for a given micro.
// These are the units of the RDA table in the app.
var MicroNutrientUnits = map[MicroNutrient]MicroMeasurableUnit{
	MicroNutrientVitaminA:        MicroUnitMcg,
	MicroNutrientVitaminC:        MicroUnitMg,
	MicroNutrientVitaminD:        MicroUnitMcg,
	MicroNutrientVitaminE:        MicroUnitMg,
	MicroNutrientVitaminK:        MicroUnitMcg,
	MicroNutrientThiamin:         MicroUnitMg,
	MicroNutrientRiboflavin:      MicroUnitMg,
	MicroNutrientNiacin:          MicroUnitMg,
	MicroNutrientVitaminB6:       MicroUnitMg,
	MicroNutrientFolate:          MicroUnitMcg,
	MicroNutrientVitaminB12:      MicroUnitMcg,
	MicroNutrientPantothenicAcid: MicroUnitMg,
	MicroNutrientBiotin:          MicroUnitMcg,
	MicroNutrientCalcium:         MicroUnitMg,
	MicroNutrientIron:            MicroUnitMg,
	MicroNutrientMagnesium:       MicroUnitMg,
	MicroNutrientPhosphorus:      MicroUnitMg,
	MicroNutrientPotassium:       MicroUnitMg,
	MicroNutrientSodium:          MicroUnitMg,
	MicroNutrientZinc:            MicroUnitMg,
	MicroNutrientCopper:          MicroUnitMg,
	MicroNutrientManganese:       MicroUnitMg,
	MicroNutrientSelenium:        MicroUnitMcg,
	MicroNutrientIodine:          MicroUnitMcg,
	MicroNutrientChromium:        MicroUnitMcg,
	MicroNutrientMolybdenum:      MicroUnitMcg,
	MicroNutrientFluoride:        MicroUnitMcg,
	MicroNutrientChloride:        MicroUnitMg,
}

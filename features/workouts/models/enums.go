package models

// Muscle is a muscle a workout trains. The app's list, with Shoulders split
// into the three deltoid heads.
type Muscle string

const (
	MuscleChest         Muscle = "chest"
	MuscleBack          Muscle = "back"
	MuscleFrontDeltoid  Muscle = "frontDeltoid"
	MuscleMedialDeltoid Muscle = "medialDeltoid"
	MuscleRearDeltoid   Muscle = "rearDeltoid"
	MuscleBiceps        Muscle = "biceps"
	MuscleTriceps       Muscle = "triceps"
	MuscleForearms      Muscle = "forearms"
	MuscleAbdominals    Muscle = "abdominals"
	MuscleObliques      Muscle = "obliques"
	MuscleGlutes        Muscle = "glutes"
	MuscleQuadriceps    Muscle = "quadriceps"
	MuscleHamstrings    Muscle = "hamstrings"
	MuscleCalves        Muscle = "calves"
	MuscleTraps         Muscle = "traps"
	MuscleLats          Muscle = "lats"
	MuscleNeck          Muscle = "neck"
	MuscleLowerBack     Muscle = "lowerBack"
	MuscleHipFlexors    Muscle = "hipFlexors"
	MuscleAdductors     Muscle = "adductors"
	MuscleAbductors     Muscle = "abductors"
)

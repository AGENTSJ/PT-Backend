package models

// AdviceCategory is the area of life an advice is about.
type AdviceCategory string

const (
	AdviceCategoryNutrition        AdviceCategory = "NUTRITION"
	AdviceCategoryHydration        AdviceCategory = "HYDRATION"
	AdviceCategoryTraining         AdviceCategory = "TRAINING"
	AdviceCategoryRecoverySleep    AdviceCategory = "RECOVERY_SLEEP"
	AdviceCategoryWeightManagement AdviceCategory = "WEIGHT_MANAGEMENT"
	AdviceCategoryHealthWellness   AdviceCategory = "HEALTH_WELLNESS"
	AdviceCategoryActivity         AdviceCategory = "ACTIVITY"
	AdviceCategoryMentalWellness   AdviceCategory = "MENTAL_WELLNESS"
	AdviceCategoryHabits           AdviceCategory = "HABITS"
	AdviceCategorySupplements      AdviceCategory = "SUPPLEMENTS"
	AdviceCategoryPerformance      AdviceCategory = "PERFORMANCE"
)

// AdviceStatus is whether following an advice worked. Values are the app's
// enum names; the app shows them as "On Going", "Worked" and "Not Worked".
type AdviceStatus string

const (
	AdviceStatusOnGoing   AdviceStatus = "onGoing"
	AdviceStatusWorked    AdviceStatus = "worked"
	AdviceStatusNotWorked AdviceStatus = "notWorked"
)

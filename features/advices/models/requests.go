package models

type CreateAdviceRequest struct {
	Title       string         `json:"title"       validate:"notblank,max=200"`
	Description string         `json:"description" validate:"notblank,max=5000"`
	Conditions  string         `json:"conditions"  validate:"notblank,max=5000"`
	Category    AdviceCategory `json:"category"    validate:"oneof=NUTRITION HYDRATION TRAINING RECOVERY_SLEEP WEIGHT_MANAGEMENT HEALTH_WELLNESS ACTIVITY MENTAL_WELLNESS HABITS SUPPLEMENTS PERFORMANCE"`
	Status      AdviceStatus   `json:"status"      validate:"oneof=onGoing worked notWorked"`
}

type UpdateAdviceStatusRequest struct {
	Status AdviceStatus `json:"status" validate:"oneof=onGoing worked notWorked"`
}

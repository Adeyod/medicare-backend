package dto

type UpdateClinicWidgetStatusDto struct {
	IsActive *bool `json:"isActive" binding:"required"`
}

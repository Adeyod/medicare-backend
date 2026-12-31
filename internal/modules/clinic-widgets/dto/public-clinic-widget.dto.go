package dto

type PublicClinicWidgetResponse struct {
	PublicID         string   `json:"publicId"`
	Name             string   `json:"name"`
	WelcomeMessage   string   `json:"welcomeMessage"`
	FallbackMessage  string   `json:"fallbackMessage"`
	AppointmentTypes []string `json:"appointmentTypes"`
}

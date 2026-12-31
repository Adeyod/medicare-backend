package dto

import "go.mongodb.org/mongo-driver/v2/bson"

type PublicClinicDoctor struct {
	UserID                bson.ObjectID `json:"userId"`
	ProfessionalTitle     string        `json:"professionalTitle"`
	Specializations       []string      `json:"specializations"`
	PrimarySpecialization string        `json:"primarySpecialization"`
	Bio                   string        `json:"bio"`
}

type PublicClinicDoctorListResponse struct {
	Doctors     []PublicClinicDoctor `json:"doctors"`
	TotalCounts int64                `json:"totalCounts"`
	TotalPages  int64                `json:"totalPages"`
	Page        int                  `json:"page"`
	Limit       int                  `json:"limit"`
}

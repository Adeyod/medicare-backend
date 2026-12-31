// package dto

// type CreateDoctorApplicationDto struct {
// 	Qualification      string   `json:"qualification" binding:"required,min=2,max=150"`
// 	Institution        string   `json:"institution" binding:"required,min=2,max=200"`
// 	GraduationYear     int      `json:"graduationYear" binding:"required,min=1950"`
// 	RegulatoryBody     string   `json:"regulatoryBody" binding:"required,min=2,max=150"`
// 	RegistrationNumber string   `json:"registrationNumber" binding:"required,min=2,max=100"`
// 	AreasOfPractice    []string `json:"areasOfPractice" binding:"required,min=1,dive,required,max=100"`
// 	SupportingDocument []string `json:"supportingDocument" binding:"omitempty,max=10,dive,url"`
// }

package dto

type CreateDoctorApplicationDto struct {
	Qualification      string   `json:"qualification" binding:"required,min=2,max=150"`
	Institution        string   `json:"institution" binding:"required,min=2,max=200"`
	GraduationYear     int      `json:"graduationYear" binding:"required,min=1950"`
	RegulatoryBody     string   `json:"regulatoryBody" binding:"required,min=2,max=150"`
	RegistrationNumber string   `json:"registrationNumber" binding:"required,min=2,max=100"`
	AreasOfPractice    []string `json:"areasOfPractice" binding:"required,min=1,dive,required,max=100"`
	SupportingDocument []string `json:"supportingDocument" binding:"omitempty,max=10,dive,url"`
}

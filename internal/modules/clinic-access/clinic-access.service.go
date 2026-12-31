package clinicaccess

import (
	memberschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"
)

type ClinicPermission string

const (
	ClinicReadPermission   ClinicPermission = "clinic:read"
	ClinicUpdatePermission ClinicPermission = "clinic:update"
	ClinicDeletePermission ClinicPermission = "clinic:delete"

	AgentsReadPermission   ClinicPermission = "agents:read"
	AgentsManagePermission ClinicPermission = "agents:manage"

	MembersReadPermission   ClinicPermission = "members:read"
	MembersManagePermission ClinicPermission = "members:manage"

	DoctorsReadPermission   ClinicPermission = "doctors:read"
	DoctorsManagePermission ClinicPermission = "doctors:manage"

	AppointmentsReadPermission   ClinicPermission = "appointments:read"
	AppointmentsManagePermission ClinicPermission = "appointments:manage"

	PatientsReadPermission   ClinicPermission = "patients:read"
	PatientsManagePermission ClinicPermission = "patients:manage"

	WidgetsReadPermission   ClinicPermission = "widgets:read"
	WidgetsManagePermission ClinicPermission = "widgets:manage"

	KnowledgeReadPermission   ClinicPermission = "knowledge:read"
	KnowledgeManagePermission ClinicPermission = "knowledge:manage"

	ServicesReadPermission   ClinicPermission = "services:read"
	ServicesManagePermission ClinicPermission = "services:manage"
)

type ClinicAccessService struct{}

func NewClinicAccessService() *ClinicAccessService {
	return &ClinicAccessService{}
}

func (service *ClinicAccessService) HasPermission(
	role memberschema.ClinicMemberRole,
	permission ClinicPermission,
) bool {
	permissions := map[memberschema.ClinicMemberRole]map[ClinicPermission]bool{
		"OWNER": {
			ClinicReadPermission: true,
			ClinicUpdatePermission: true,
			ClinicDeletePermission: true,
			MembersReadPermission: true,
			MembersManagePermission: true,
			DoctorsReadPermission: true,
			DoctorsManagePermission: true,
			AppointmentsReadPermission: true,
			AppointmentsManagePermission: true,
			PatientsReadPermission: true,
			PatientsManagePermission: true,
			WidgetsReadPermission: true,
			WidgetsManagePermission: true,
			AgentsReadPermission: true,
			AgentsManagePermission: true,
			KnowledgeReadPermission: true,
			KnowledgeManagePermission: true,
			ServicesReadPermission: true,
			ServicesManagePermission: true,
		},
		memberschema.ClinicAdminRole: {
			ClinicReadPermission: true,
			ClinicUpdatePermission: true,
			MembersReadPermission: true,
			MembersManagePermission: true,
			DoctorsReadPermission: true,
			DoctorsManagePermission: true,
			AppointmentsReadPermission: true,
			AppointmentsManagePermission: true,
			PatientsReadPermission: true,
			PatientsManagePermission: true,
			WidgetsReadPermission: true,
			WidgetsManagePermission: true,
			AgentsReadPermission: true,
			AgentsManagePermission: true,
			KnowledgeReadPermission: true,
			KnowledgeManagePermission: true,
			ServicesReadPermission: true,
			ServicesManagePermission: true,
		},
		memberschema.DoctorRole: {
			ClinicReadPermission: true,
			DoctorsReadPermission: true,
			AppointmentsReadPermission: true,
			AppointmentsManagePermission: true,
			PatientsReadPermission: true,
			ServicesReadPermission: true,
		},
		memberschema.ReceptionistRole: {
			ClinicReadPermission: true,
			DoctorsReadPermission: true,
			AppointmentsReadPermission: true,
			AppointmentsManagePermission: true,
			PatientsReadPermission: true,
			PatientsManagePermission: true,
			ServicesReadPermission: true,
		},
		memberschema.StaffRole: {
			ClinicReadPermission: true,
			ServicesReadPermission: true,
		},
	}

	return permissions[role][permission]
}

package clinicconversations

import (
	"strings"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/schema"
	knowledgebaseSchema "github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/schema"
)

// func validateServiceAssessment(assessment dto.AIServiceAssessment, chunks []knowledgebaseSchema.RetrievedKnowledgeChunk) dto.ServiceAssessment {
// 	service := strings.TrimSpace(assessment.Service)
// 	if service == "" {
// 		return dto.ServiceAssessment{
// 			Status: schema.ServiceUnknown,
// 		}
// 	}

// 	evidence := strings.TrimSpace(assessment.Evidence)
// 	if evidence == "" {
// 		return dto.ServiceAssessment{
// 			Status: schema.ServiceUnknown,
// 		}
// 	}

// 	for _, chunk := range chunks {
// 		content := strings.TrimSpace(chunk.Content)
// 		if content == "" {
// 			continue
// 		}

// 		if strings.Contains(strings.ToLower(content), strings.ToLower(evidence)) {
// 			if assessment.Status == schema.ServiceSupported {
// 				return dto.ServiceAssessment{
// 					Status:  schema.ServiceSupported,
// 					Service: service,
// 				}
// 			}

// 			if assessment.Status == schema.ServiceNotSupported {
// 				return dto.ServiceAssessment{
// 					Status:  schema.ServiceNotSupported,
// 					Service: service,
// 				}
// 			}
// 		}
// 	}

// 	return dto.ServiceAssessment{
// 		Status: schema.ServiceUnknown,
// 	}
// }

func validateServiceAssessment(assessment dto.AIServiceAssessment, chunks []knowledgebaseSchema.RetrievedKnowledgeChunk) dto.ServiceAssessment {
	unknown := dto.ServiceAssessment{
		Status: schema.ServiceUnknown,
	}

	service := strings.TrimSpace(assessment.Service)
	evidence := strings.TrimSpace(assessment.Evidence)

	if service == "" || evidence == "" {
		return unknown
	}

	switch assessment.Status {
	case schema.ServiceSupported, schema.ServiceNotSupported:
	case schema.ServiceUnknown:
		return unknown
	default:
		return unknown
	}

	for _, chunk := range chunks {
		content := strings.TrimSpace(chunk.Content)
		if content == "" {
			continue
		}

		if !strings.Contains(strings.ToLower(content), strings.ToLower(evidence)) {
			continue
		}

		return dto.ServiceAssessment{
			Status:  assessment.Status,
			Service: service,
		}
	}

	return unknown
}

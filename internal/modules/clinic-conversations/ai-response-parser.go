

// package clinicconversations

// import (
// 	"encoding/json"
// 	"fmt"
// 	"strings"

// 	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/dto"
// 	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/schema"
// )

// func parseAIConversationResponse(
// 	content string,
// ) (*dto.AIConversationResponse, error) {
// 	content = strings.TrimSpace(content)

// 	var result dto.AIConversationResponse

// 	if err := json.Unmarshal([]byte(content), &result); err != nil {
// 		return nil, fmt.Errorf("parse AI conversation response: %w", err)
// 	}

// 	result.Message = strings.TrimSpace(result.Message)

// 	if result.Message == "" {
// 		return nil, fmt.Errorf("AI returned an empty message")
// 	}

// 	switch result.ServiceAssessment.Status {
// 	case schema.ServiceSupported,
// 		schema.ServiceNotSupported,
// 		schema.ServiceUnknown:
// 	default:
// 		return nil, fmt.Errorf("AI returned an invalid service assessment")
// 	}

// 	switch result.BookingIntent {
// 	case dto.AIBookingIntentNone,
// 		dto.AIBookingIntentRequestBooking,
// 		dto.AIBookingIntentProvideBookingPreference,
// 		dto.AIBookingIntentSelectAppointmentSlot:
// 	default:
// 		return nil, fmt.Errorf("AI returned an invalid booking intent")
// 	}

// 	result.ServiceAssessment.Service = strings.TrimSpace(
// 		result.ServiceAssessment.Service,
// 	)
// 	result.ServiceAssessment.Evidence = strings.TrimSpace(
// 		result.ServiceAssessment.Evidence,
// 	)

// 	result.BookingDetails.RequestedService = strings.TrimSpace(
// 		result.BookingDetails.RequestedService,
// 	)
// 	result.BookingDetails.DoctorPreference = strings.ToUpper(
// 		strings.TrimSpace(result.BookingDetails.DoctorPreference),
// 	)
// 	result.BookingDetails.DoctorName = strings.TrimSpace(
// 		result.BookingDetails.DoctorName,
// 	)
// 	result.BookingDetails.AppointmentType = strings.ToUpper(
// 		strings.TrimSpace(result.BookingDetails.AppointmentType),
// 	)
// 	result.BookingDetails.PreferredDate = strings.TrimSpace(
// 		result.BookingDetails.PreferredDate,
// 	)
// 	result.BookingDetails.SelectedSlotStartAt = strings.TrimSpace(
// 		result.BookingDetails.SelectedSlotStartAt,
// 	)

// 	if preference := result.BookingDetails.DoctorPreference; preference != "" {
// 		if preference != "ANY" && preference != "SPECIFIC" {
// 			return nil, fmt.Errorf("AI returned an invalid doctor preference")
// 		}
// 	}

// 	if appointmentType := result.BookingDetails.AppointmentType; appointmentType != "" {
// 		if appointmentType != "ONLINE" && appointmentType != "IN_PERSON" {
// 			return nil, fmt.Errorf("AI returned an invalid appointment type")
// 		}
// 	}

// 	return &result, nil
// }





package clinicconversations

import (
    "encoding/json"
    "fmt"
    "strings"

    "github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/dto"
    "github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/schema"
)

func parseAIConversationResponse(
    content string,
) (*dto.AIConversationResponse, error) {
    content = strings.TrimSpace(content)

    if content == "" {
        return nil, fmt.Errorf("AI returned an empty response")
    }

    // Support JSON wrapped in Markdown code fences.
    if strings.HasPrefix(content, "```") {
        content = strings.TrimPrefix(content, "```json")
        content = strings.TrimPrefix(content, "```JSON")
        content = strings.TrimPrefix(content, "```")
        content = strings.TrimSpace(content)
        content = strings.TrimSuffix(content, "```")
        content = strings.TrimSpace(content)
    }

    // Extract a JSON object if the provider added surrounding text.
    if !json.Valid([]byte(content)) {
        start := strings.Index(content, "{")
        end := strings.LastIndex(content, "}")

        if start >= 0 && end > start {
            candidate := strings.TrimSpace(content[start : end+1])

            if json.Valid([]byte(candidate)) {
                content = candidate
            }
        }
    }

    var result dto.AIConversationResponse

    if err := json.Unmarshal([]byte(content), &result); err != nil {
        return nil, fmt.Errorf(
            "parse AI conversation response: %w",
            err,
        )
    }

    result.Message = strings.TrimSpace(result.Message)

    if result.Message == "" {
        return nil, fmt.Errorf("AI returned an empty message")
    }

    switch result.ServiceAssessment.Status {
    case schema.ServiceSupported,
        schema.ServiceNotSupported,
        schema.ServiceUnknown:
    default:
        return nil, fmt.Errorf("AI returned an invalid service assessment")
    }

    switch result.BookingIntent {
    case dto.AIBookingIntentNone,
        dto.AIBookingIntentRequestBooking,
        dto.AIBookingIntentProvideBookingPreference,
        dto.AIBookingIntentSelectAppointmentSlot:
    default:
        return nil, fmt.Errorf("AI returned an invalid booking intent")
    }

    result.ServiceAssessment.Service = strings.TrimSpace(
        result.ServiceAssessment.Service,
    )

    result.ServiceAssessment.Evidence = strings.TrimSpace(
        result.ServiceAssessment.Evidence,
    )

    result.BookingDetails.RequestedService = strings.TrimSpace(
        result.BookingDetails.RequestedService,
    )

    result.BookingDetails.RequestedSpecialization = strings.TrimSpace(
        result.BookingDetails.RequestedSpecialization,
    )

    result.BookingDetails.DoctorPreference = strings.ToUpper(
        strings.TrimSpace(result.BookingDetails.DoctorPreference),
    )

    result.BookingDetails.DoctorName = strings.TrimSpace(
        result.BookingDetails.DoctorName,
    )

    result.BookingDetails.AppointmentType = strings.ToUpper(
        strings.TrimSpace(result.BookingDetails.AppointmentType),
    )

    result.BookingDetails.PreferredDate = strings.TrimSpace(
        result.BookingDetails.PreferredDate,
    )

    result.BookingDetails.SelectedSlotStartAt = strings.TrimSpace(
        result.BookingDetails.SelectedSlotStartAt,
    )

    result.BookingDetails.FirstName = strings.TrimSpace(
        result.BookingDetails.FirstName,
    )

    result.BookingDetails.LastName = strings.TrimSpace(
        result.BookingDetails.LastName,
    )

    result.BookingDetails.Phone = strings.TrimSpace(
        result.BookingDetails.Phone,
    )

    result.BookingDetails.Email = strings.TrimSpace(
        result.BookingDetails.Email,
    )

    if preference := result.BookingDetails.DoctorPreference; preference != "" {
        if preference != "ANY" && preference != "SPECIFIC" {
            return nil, fmt.Errorf("AI returned an invalid doctor preference")
        }
    }

    if appointmentType := result.BookingDetails.AppointmentType; appointmentType != "" {
        if appointmentType != "ONLINE" && appointmentType != "IN_PERSON" {
            return nil, fmt.Errorf("AI returned an invalid appointment type")
        }
    }

    return &result, nil
}
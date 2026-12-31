package mail

const SendEmailTaskType = "send_email"

type SendEmailJob struct {
	To           string         `json:"to"`
	Subject      string         `json:"subject"`
	TemplateName string         `json:"templateName"`
	TemplateData map[string]any `json:"templateData"`
}

type BulkRecipient struct {
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
}

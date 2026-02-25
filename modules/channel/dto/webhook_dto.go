package dto

type WebhookRequest struct {
	TenantID           uint    `json:"tenant_id" binding:"required"`
	CustomerExternalID string  `json:"customer_external_id" binding:"required"`
	CustomerName       string  `json:"customer_name" binding:"required"`
	Channel            string  `json:"channel" binding:"required"`
	MessageType        string  `json:"message_type" binding:"required"`
	Message            string  `json:"message"`
	MediaURL           *string `json:"media_url"`
}

type WebhookResponse struct {
	ConversationID uint   `json:"conversation_id"`
	MessageID      uint   `json:"message_id"`
	Status         string `json:"status"`
}

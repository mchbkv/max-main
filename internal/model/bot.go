package model

// MaxWebhookRequest represents an incoming webhook request from the MAX API.
type MaxWebhookRequest struct {
	Timestamp  int64       `json:"timestamp"`
	Message    *MaxMessage `json:"message"`
	UserLocale string      `json:"user_locale"`
	UpdateType string      `json:"update_type"`
}

type MaxMessage struct {
	Recipient *MaxRecipient `json:"recipient"`
	Timestamp int64         `json:"timestamp"`
	Body      *MaxBody      `json:"body"`
	Sender    *MaxSender    `json:"sender"`
}

type MaxRecipient struct {
	ChatID   int64  `json:"chat_id"`
	ChatType string `json:"chat_type"`
	UserID   int64  `json:"user_id"`
}

type MaxBody struct {
	Mid  string `json:"mid"`
	Seq  int64  `json:"seq"`
	Text string `json:"text"`
}

type MaxSender struct {
	UserID    int64  `json:"user_id"`
	FirstName string `json:"first_name"`
	IsBot     bool   `json:"is_bot"`
	Name      string `json:"name"`
}

// MaxSendMessageRequest represents an outgoing response to the MAX messenger.
type MaxSendMessageRequest struct {
	ChatID      *int64           `json:"chat_id,omitempty"`
	Text        string           `json:"text"`
	Attachments []*MaxAttachment `json:"attachments,omitempty"`
}

type MaxAttachment struct {
	Type    string                `json:"type"`
	Payload *MaxAttachmentPayload `json:"payload"`
}

type MaxAttachmentPayload struct {
	Buttons [][]*MaxButton `json:"buttons"`
}

type MaxButton struct {
	Type string `json:"type"`
	Text string `json:"text"`
	URL  string `json:"url,omitempty"`
}

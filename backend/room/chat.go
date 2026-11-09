package room

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

type ChatMessage struct {
	ID              string    `json:"id"`
	SenderAccountID string    `json:"sender_account_id"`
	SenderName      string    `json:"sender_name"`
	Text            string    `json:"text"`
	To              []string  `json:"to"`
	CreatedAt       time.Time `json:"created_at"`
}

type ChatStore interface {
	SaveChatMessage(ctx context.Context, campaignID string, message ChatMessage) (ChatMessage, error)
	LoadRecentChatMessages(ctx context.Context, campaignID, accountID string, limit int) ([]ChatMessage, error)
	LoadChatHistory(ctx context.Context, campaignID, accountID, before string, limit int) ([]ChatMessage, error)
}

func ValidateChat(text string, to []string, account string) (string, error) {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) < 1 || utf8.RuneCountInString(text) > 1000 {
		return "", errors.New("chat text must be 1 to 1000 characters")
	}
	if len(to) > 20 {
		return "", errors.New("chat allows up to 20 recipients")
	}
	seen := map[string]bool{}
	for _, recipient := range to {
		if recipient == "" || recipient == account || seen[recipient] {
			return "", errors.New("chat recipients must be distinct campaign members other than the sender")
		}
		seen[recipient] = true
	}
	return text, nil
}

func DecodeChatSend(msg Message, account string) (string, []string, error) {
	var payload struct {
		Text string   `json:"text"`
		To   []string `json:"to"`
	}
	if json.Unmarshal(msg.Payload, &payload) != nil {
		return "", nil, errors.New("invalid chat.send payload")
	}
	text, err := ValidateChat(payload.Text, payload.To, account)
	return text, payload.To, err
}

func canRead(message ChatMessage, account string) bool {
	if len(message.To) == 0 || message.SenderAccountID == account {
		return true
	}
	for _, recipient := range message.To {
		if recipient == account {
			return true
		}
	}
	return false
}

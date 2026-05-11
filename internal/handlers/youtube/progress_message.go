package youtube

import (
	"strings"

	"github.com/PaulSonOfLars/gotgbot/v2"
)

func (h *Handler) sendProgressMessage(b *gotgbot.Bot, chatID int64, text string) (int64, int64, error) {
	if h == nil || b == nil || chatID == 0 {
		return 0, 0, nil
	}

	message, err := b.SendMessageWithContext(h.ctx, chatID, text, nil)
	if err != nil || message == nil {
		return 0, 0, err
	}

	return message.Chat.Id, message.MessageId, nil
}

func (h *Handler) editProgressMessage(b *gotgbot.Bot, chatID int64, messageID int64, text string) {
	if h == nil || b == nil || chatID == 0 || messageID == 0 {
		return
	}

	_, _, _ = b.EditMessageTextWithContext(h.ctx, text, &gotgbot.EditMessageTextOpts{
		ChatId:    chatID,
		MessageId: messageID,
	})
}

func (h *Handler) deleteProgressMessage(b *gotgbot.Bot, chatID int64, messageID int64) {
	if h == nil || b == nil || chatID == 0 || messageID == 0 {
		return
	}

	_, _ = b.DeleteMessageWithContext(h.ctx, chatID, messageID, nil)
}

func buildTrackProgressText(title string, status string) string {
	title = strings.TrimSpace(title)
	status = strings.TrimSpace(status)
	if title == "" {
		return status
	}
	return status + "\n" + title
}

func buildSearchProgressText(query string) string {
	query = strings.TrimSpace(query)
	if query == "" {
		return "Searching..."
	}
	return "Searching...\n" + query
}

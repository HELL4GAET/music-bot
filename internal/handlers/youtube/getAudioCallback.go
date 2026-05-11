package youtube

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"github.com/PaulSonOfLars/gotgbot/v2/ext/handlers"
)

func (h *Handler) getAudioCallback() handlers.Response {
	return func(b *gotgbot.Bot, ctx *ext.Context) error {
		if h == nil || h.music == nil {
			return errors.New("music consumer is nil")
		}
		if ctx == nil || ctx.CallbackQuery == nil || ctx.EffectiveChat == nil {
			return errors.New("missing callback query context")
		}

		trackID, err := parseTrackID(ctx.CallbackQuery.Data)
		if err != nil {
			_ = answerCallback(h.ctx, b, ctx.CallbackQuery, "Invalid track.")
			return err
		}
		if err := answerCallback(h.ctx, b, ctx.CallbackQuery, "Loading track..."); err != nil {
			return err
		}
		audioOpts := &gotgbot.SendAudioOpts{
			Title: h.getTrackTitle(trackID),
		}

		fileID := h.getAudioFileID(trackID)
		if fileID != "" {
			_, err = b.SendAudioWithContext(h.ctx, ctx.EffectiveChat.Id, gotgbot.InputFileByID(fileID), audioOpts)
			if err == nil {
				return nil
			}
			var tgErr *gotgbot.TelegramError
			if errors.As(err, &tgErr) && tgErr.Code == 400 {
				go h.clearAudioFileID(trackID)
			}
		}

		progressChatID, progressMessageID, err := h.sendProgressMessage(
			b,
			ctx.EffectiveChat.Id,
			buildTrackProgressText(audioOpts.Title, "Preparing track..."),
		)
		if err != nil {
			return err
		}
		h.editProgressMessage(
			b, progressChatID, progressMessageID, buildTrackProgressText(audioOpts.Title, "Downloading audio..."),
		)

		result, err := h.music.DownloadMP3(h.ctx, trackID)
		if err != nil {
			h.editProgressMessage(
				b, progressChatID, progressMessageID, buildTrackProgressText(audioOpts.Title, "Failed to load track"),
			)
			return err
		}
		defer os.RemoveAll(result.TempDir)
		h.editProgressMessage(
			b, progressChatID, progressMessageID, buildTrackProgressText(audioOpts.Title, "Uploading to Telegram..."),
		)

		audioFile, err := os.Open(result.FilePath)
		if err != nil {
			h.editProgressMessage(
				b, progressChatID, progressMessageID, buildTrackProgressText(audioOpts.Title, "Failed to load track"),
			)
			return err
		}
		defer audioFile.Close()

		message, err := b.SendAudioWithContext(
			h.ctx,
			ctx.EffectiveChat.Id,
			gotgbot.InputFileByReader(filepath.Base(result.FilePath), audioFile),
			audioOpts,
		)
		if err != nil {
			h.editProgressMessage(
				b, progressChatID, progressMessageID, buildTrackProgressText(audioOpts.Title, "Failed to send track"),
			)
			return err
		}
		if message != nil && message.Audio != nil && message.Audio.FileId != "" {
			go h.setAudioFileID(trackID, message.Audio.FileId)
		}
		h.deleteProgressMessage(b, progressChatID, progressMessageID)

		return nil
	}
}

func parseTrackID(data string) (string, error) {
	parts := strings.SplitN(data, ":", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
		return "", errors.New("invalid track id")
	}
	return parts[1], nil
}

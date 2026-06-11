package email

import (
	"context"

	"github.com/rs/zerolog/log"
)

// LogSender is the local-dev sender: it logs the email instead of delivering it.
// Useful so flows like password reset are exercisable without an email provider.
type LogSender struct{}

func NewLogSender() *LogSender { return &LogSender{} }

func (s *LogSender) Send(_ context.Context, msg Message) error {
	log.Info().
		Str("to", msg.To).
		Str("subject", msg.Subject).
		Str("body", msg.PlainText).
		Msg("email (dev log sender — not delivered)")
	return nil
}

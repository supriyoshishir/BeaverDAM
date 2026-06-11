// Package email sends transactional email (password reset, user invites).
//
// The production sender targets Azure Communication Services (ACS) Email via its
// REST data-plane API with HMAC-signed requests, so there is no dependency on the
// (currently unreleased) ACS Go SDK. A LogSender is used for local development.
package email

import (
	"context"
	"strings"
)

// Message is a single transactional email.
type Message struct {
	To        string // recipient address
	ToName    string // optional recipient display name
	Subject   string
	HTMLBody  string
	PlainText string // fallback for clients that don't render HTML
}

// Sender delivers a Message. Implementations must be safe for concurrent use.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// Config controls which sender is constructed by New.
type Config struct {
	// ConnectionString is an ACS connection string:
	//   endpoint=https://<resource>.communication.azure.com/;accesskey=<base64>
	ConnectionString string
	// FromAddress is the verified ACS sender address, e.g. DoNotReply@<domain>.
	FromAddress string
	// UseLog forces the dev LogSender even if a connection string is present.
	UseLog bool
}

// New returns the ACS sender when configured, otherwise a LogSender. It never
// returns nil so callers can always send (the dev sender just logs).
func New(cfg Config) (Sender, error) {
	if cfg.UseLog || strings.TrimSpace(cfg.ConnectionString) == "" || strings.TrimSpace(cfg.FromAddress) == "" {
		return NewLogSender(), nil
	}
	return NewACSSender(cfg.ConnectionString, cfg.FromAddress)
}

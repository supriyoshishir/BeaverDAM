package email

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const acsAPIVersion = "2023-03-31"

// ACSSender delivers email through the Azure Communication Services Email REST
// API, authenticating each request with the HMAC-SHA256 scheme used by ACS
// data-plane endpoints. It depends only on the standard library.
type ACSSender struct {
	endpoint string // e.g. https://res.communication.azure.com
	key      []byte // decoded access key
	from     string // verified sender address
	client   *http.Client
}

// NewACSSender parses an ACS connection string of the form
// "endpoint=https://<res>.communication.azure.com/;accesskey=<base64>".
func NewACSSender(connectionString, from string) (*ACSSender, error) {
	var endpoint, accessKey string
	for _, part := range strings.Split(connectionString, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch strings.ToLower(kv[0]) {
		case "endpoint":
			endpoint = kv[1]
		case "accesskey":
			accessKey = kv[1]
		}
	}
	if endpoint == "" || accessKey == "" {
		return nil, fmt.Errorf("invalid ACS connection string: need endpoint and accesskey")
	}
	key, err := base64.StdEncoding.DecodeString(accessKey)
	if err != nil {
		return nil, fmt.Errorf("decode ACS access key: %w", err)
	}
	return &ACSSender{
		endpoint: strings.TrimRight(endpoint, "/"),
		key:      key,
		from:     from,
		client:   &http.Client{Timeout: 30 * time.Second},
	}, nil
}

type acsEmail struct {
	SenderAddress string        `json:"senderAddress"`
	Content       acsContent    `json:"content"`
	Recipients    acsRecipients `json:"recipients"`
}

type acsContent struct {
	Subject   string `json:"subject"`
	PlainText string `json:"plainText,omitempty"`
	HTML      string `json:"html,omitempty"`
}

type acsRecipients struct {
	To []acsAddress `json:"to"`
}

type acsAddress struct {
	Address     string `json:"address"`
	DisplayName string `json:"displayName,omitempty"`
}

func (s *ACSSender) Send(ctx context.Context, msg Message) error {
	body, err := json.Marshal(acsEmail{
		SenderAddress: s.from,
		Content:       acsContent{Subject: msg.Subject, PlainText: msg.PlainText, HTML: msg.HTMLBody},
		Recipients:    acsRecipients{To: []acsAddress{{Address: msg.To, DisplayName: msg.ToName}}},
	})
	if err != nil {
		return fmt.Errorf("marshal email: %w", err)
	}

	u := fmt.Sprintf("%s/emails:send?api-version=%s", s.endpoint, acsAPIVersion)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	s.sign(req, body)

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// ACS returns 202 Accepted once the message is queued for delivery.
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("ACS email returned %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

// sign applies the ACS HMAC-SHA256 request signature over the date, host, and
// content hash, per the Communication Services data-plane signing scheme.
func (s *ACSSender) sign(req *http.Request, body []byte) {
	parsed, _ := url.Parse(req.URL.String())
	host := parsed.Host
	pathAndQuery := parsed.RequestURI()

	contentHash := sha256.Sum256(body)
	contentHashB64 := base64.StdEncoding.EncodeToString(contentHash[:])
	date := time.Now().UTC().Format(http.TimeFormat)

	stringToSign := strings.Join([]string{
		req.Method,
		pathAndQuery,
		date + ";" + host + ";" + contentHashB64,
	}, "\n")

	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	req.Header.Set("x-ms-date", date)
	req.Header.Set("x-ms-content-sha256", contentHashB64)
	req.Header.Set("Authorization",
		"HMAC-SHA256 SignedHeaders=x-ms-date;host;x-ms-content-sha256&Signature="+signature)
}

// Package mentionme is a Mention Me referral API client for Laravel for Go:
// referrer offers, referrals, share links, rewards and referees.
package mentionme

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Object is a JSON object.
type Object = map[string]any

// Config holds the package settings, read from MENTIONME_* env vars.
type Config struct {
	APIKey  string // MENTIONME_API_KEY, sent as a bearer token
	BaseURL string // MENTIONME_BASE_URL, default https://api.mention-me.com/api/v2
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.mention-me.com/api/v2"}
}

// APIError is a non-2xx answer: the body's message, else the body, else a generic text.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("mention me API error (%d): %s", e.Status, e.Message)
}

// MentionMe is the package and the client.
type MentionMe struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *MentionMe {
	return &MentionMe{configure: configure}
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *MentionMe {
	return &MentionMe{config: cfg}
}

// Register reads MENTIONME_* and installs the client.
func (m *MentionMe) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("MENTIONME_API_KEY", "")
	cfg.BaseURL = env.String("MENTIONME_BASE_URL", cfg.BaseURL)
	for _, configure := range m.configure {
		configure(&cfg)
	}
	m.config = cfg
	app.Services(m)
	return nil
}

// From returns the MentionMe installed on ctx's application.
func From(ctx context.Context) *MentionMe {
	return laravel.ServicesOf[*MentionMe](ctx)
}

func (m *MentionMe) call(ctx context.Context, method, uri string, body any) (any, error) {
	client := httpclient.BaseURL(strings.TrimRight(m.config.BaseURL, "/")).
		Token(m.config.APIKey).
		AcceptJSON()
	if body != nil {
		client = client.JSON(body)
	}
	res, err := client.Send(ctx, method, uri)
	if err != nil {
		return nil, err
	}
	var decoded any
	_ = json.Unmarshal(res.Body, &decoded)
	if res.Failed() {
		message := fmt.Sprintf("Mention Me API request failed with status %d.", res.Status)
		if object, ok := decoded.(Object); ok && object["message"] != nil {
			if text, ok := object["message"].(string); ok {
				message = text
			}
		} else if len(res.Body) > 0 {
			message = string(res.Body)
		}
		return nil, &APIError{Status: res.Status, Message: message}
	}
	if decoded == nil {
		decoded = Object{}
	}
	return decoded, nil
}

func path(parts ...string) string {
	for i, part := range parts {
		if i%2 == 1 {
			parts[i] = url.PathEscape(part)
		}
	}
	return strings.Join(parts, "")
}

// CreateReferrerOffer posts /referrer-offer.
func (m *MentionMe) CreateReferrerOffer(ctx context.Context, data Object) (any, error) {
	return m.call(ctx, "POST", "/referrer-offer", data)
}

// GetReferral gets /referral/{id}.
func (m *MentionMe) GetReferral(ctx context.Context, id string) (any, error) {
	return m.call(ctx, "GET", path("/referral/", id), nil)
}

// ListReferrals gets /referrer/{customerID}/referrals.
func (m *MentionMe) ListReferrals(ctx context.Context, customerID string) (any, error) {
	return m.call(ctx, "GET", path("/referrer/", customerID, "/referrals"), nil)
}

// GetShareLinks gets /referrer/{customerID}/share-links.
func (m *MentionMe) GetShareLinks(ctx context.Context, customerID string) (any, error) {
	return m.call(ctx, "GET", path("/referrer/", customerID, "/share-links"), nil)
}

// GetRewards gets /referrer/{customerID}/rewards.
func (m *MentionMe) GetRewards(ctx context.Context, customerID string) (any, error) {
	return m.call(ctx, "GET", path("/referrer/", customerID, "/rewards"), nil)
}

// RedeemReward posts /referrer/{customerID}/rewards/redeem; empty rewardID and
// orderNumber are left out.
func (m *MentionMe) RedeemReward(ctx context.Context, customerID, rewardID, orderNumber string) (any, error) {
	body := Object{}
	if rewardID != "" {
		body["reward_id"] = rewardID
	}
	if orderNumber != "" {
		body["order_number"] = orderNumber
	}
	return m.call(ctx, "POST", path("/referrer/", customerID, "/rewards/redeem"), body)
}

// CreateReferee posts /referee.
func (m *MentionMe) CreateReferee(ctx context.Context, data Object) (any, error) {
	return m.call(ctx, "POST", "/referee", data)
}

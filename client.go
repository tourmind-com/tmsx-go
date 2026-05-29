package tmsx

import (
	"net/http"
	"time"

	"github.com/tourmind-com/tmsx-go/hotel"
)

// DefaultBaseURL is the public sandbox endpoint. Override with WithBaseURL for production.
const DefaultBaseURL = "http://developers.tourmind.cn"

// Client is the top-level TMSX SDK client. Build via NewClient(opts...).
type Client struct {
	Hotel *hotel.Service
}

// Option configures a Client. Use the With* functions.
type Option func(*config)

type config struct {
	agentCode string
	username  string
	password  string
	baseURL   string
	timeout   time.Duration
	transport http.RoundTripper
}

// WithAPIKey is a placeholder for future bearer-token auth. Today, TMSX uses agent+user+password.
//
// Required options: WithAgentCode, WithUsername, WithPassword.
func WithAgentCode(agentCode string) Option { return func(c *config) { c.agentCode = agentCode } }
func WithUsername(username string) Option    { return func(c *config) { c.username = username } }
func WithPassword(password string) Option    { return func(c *config) { c.password = password } }
func WithBaseURL(baseURL string) Option      { return func(c *config) { c.baseURL = baseURL } }
func WithTimeout(d time.Duration) Option     { return func(c *config) { c.timeout = d } }

// WithTransport plugs in a custom base http.RoundTripper (for retries, tracing, etc.).
func WithTransport(rt http.RoundTripper) Option { return func(c *config) { c.transport = rt } }

// NewClient constructs a Client with auth middleware that injects the TMSX
// dual-channel credentials (headers + body envelope) on every request.
func NewClient(opts ...Option) (*Client, error) {
	cfg := &config{
		baseURL: DefaultBaseURL,
		timeout: 30 * time.Second,
	}
	for _, opt := range opts {
		opt(cfg)
	}
	if cfg.agentCode == "" || cfg.username == "" || cfg.password == "" {
		return nil, &ClientError{Err: &Error{Message: "WithAgentCode, WithUsername, WithPassword are required"}}
	}
	httpClient := &http.Client{
		Timeout: cfg.timeout,
		Transport: &authTransport{
			agentCode: cfg.agentCode,
			username:  cfg.username,
			password:  cfg.password,
			base:      cfg.transport,
		},
	}
	return &Client{
		Hotel: hotel.NewService(httpClient, cfg.baseURL),
	}, nil
}

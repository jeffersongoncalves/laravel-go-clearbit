// Package clearbit is a Clearbit API client for Laravel for Go: person, company and combined
// enrichment, Reveal (IP to company), Name to Domain and Prospector.
package clearbit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ArgumentError is an empty argument; nothing was sent.
type ArgumentError struct{ Message string }

func (e *ArgumentError) Error() string { return "clearbit: " + e.Message }

// APIError is a refused call: error.message (or error.type, message), the HTTP status and the
// whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "clearbit: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	// APIKey is CLEARBIT_API_KEY, the secret key, sent as the basic-auth user.
	APIKey string
}

// ProspectorSearch filters Prospector; empty fields aren't sent.
type ProspectorSearch struct {
	Role, Seniority, Title string
	Page, PageSize         int
}

// Clearbit is the API client.
type Clearbit struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Clearbit {
	var cfg Config
	for _, c := range configure {
		c(&cfg)
	}
	return &Clearbit{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Clearbit { return &Clearbit{config: cfg} }

// Register reads CLEARBIT_API_KEY.
func (c *Clearbit) Register(app *laravel.Registrar) error {
	cfg := Config{APIKey: app.Env().String("CLEARBIT_API_KEY", "")}
	for _, fn := range c.configure {
		fn(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Clearbit { return laravel.ServicesOf[*Clearbit](ctx) }

// Get reads a full URL (Clearbit serves each API from its own host).
func (c *Clearbit) Get(ctx context.Context, rawURL string, query url.Values) (Result, error) {
	res, err := httpclient.BasicAuth(c.config.APIKey, "").AcceptJSON().Query(query).Get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Clearbit API error (HTTP %d).", res.Status), Body: body}
		inner, _ := body["error"].(map[string]any)
		if m, ok := inner["message"].(string); ok {
			e.Message = m
		} else if m, ok := inner["type"].(string); ok {
			e.Message = m
		} else if m, ok := body["message"].(string); ok {
			e.Message = m
		}
		return nil, e
	}
	return body, nil
}

func (c *Clearbit) find(ctx context.Context, rawURL, key, value string) (Result, error) {
	if value == "" {
		return nil, &ArgumentError{Message: fmt.Sprintf("The %q argument must not be empty.", key)}
	}
	return c.Get(ctx, rawURL, url.Values{key: {value}})
}

// Person enriches a person by email.
func (c *Clearbit) Person(ctx context.Context, email string) (Result, error) {
	return c.find(ctx, "https://person-stream.clearbit.com/v2/people/find", "email", email)
}

// Company enriches a company by domain.
func (c *Clearbit) Company(ctx context.Context, domain string) (Result, error) {
	return c.find(ctx, "https://company-stream.clearbit.com/v2/companies/find", "domain", domain)
}

// Combined enriches person and company in one call.
func (c *Clearbit) Combined(ctx context.Context, email string) (Result, error) {
	return c.find(ctx, "https://person-stream.clearbit.com/v2/combined/find", "email", email)
}

// Reveal returns the company behind an IP address.
func (c *Clearbit) Reveal(ctx context.Context, ip string) (Result, error) {
	return c.find(ctx, "https://reveal.clearbit.com/v1/companies/find", "ip", ip)
}

// NameToDomain returns a company's domain from its name.
func (c *Clearbit) NameToDomain(ctx context.Context, name string) (Result, error) {
	return c.find(ctx, "https://company.clearbit.com/v1/domains/find", "name", name)
}

// Prospector searches people at a domain.
func (c *Clearbit) Prospector(ctx context.Context, domain string, f ProspectorSearch) (Result, error) {
	if domain == "" {
		return nil, &ArgumentError{Message: `The "domain" argument must not be empty.`}
	}
	q := url.Values{"domain": {domain}}
	for k, v := range map[string]string{"role": f.Role, "seniority": f.Seniority, "title": f.Title} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if f.Page != 0 {
		q.Set("page", strconv.Itoa(f.Page))
	}
	if f.PageSize != 0 {
		q.Set("page_size", strconv.Itoa(f.PageSize))
	}
	return c.Get(ctx, "https://prospector.clearbit.com/v1/people/search", q)
}

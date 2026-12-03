package newsletter

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"go.laravel.com/httpclient"
)

type apiDriver struct {
	config Config
	api    *httpclient.Client
}

// NewDriver constructs a built-in driver without registering a Laravel package.
// Requests still use the Laravel application and HTTP fakes in their context.
func NewDriver(cfg Config) (Driver, error) {
	if cfg.Provider == "null" || cfg.Provider == "" || cfg.Provider == "log" {
		return NullDriver{LogCalls: cfg.Provider == "log"}, nil
	}
	endpoint := strings.TrimRight(cfg.Endpoint, "/")
	api := httpclient.AcceptJSON()
	switch cfg.Provider {
	case "mailcoach":
		if endpoint == "" {
			return nil, fmt.Errorf("newsletter: Mailcoach requires an endpoint")
		}
		api = api.Token(cfg.APIKey)
	case "mailchimp":
		if endpoint == "" {
			_, dc, ok := strings.Cut(cfg.APIKey, "-")
			if !ok || dc == "" || strings.ContainsAny(dc, "/?#@:") {
				return nil, fmt.Errorf("newsletter: Mailchimp requires an API key with a datacenter suffix or an endpoint")
			}
			endpoint = "https://" + dc + ".api.mailchimp.com/3.0"
		}
		api = api.BasicAuth("newsletter", cfg.APIKey)
	case "mailerlite":
		if endpoint == "" {
			endpoint = "https://connect.mailerlite.com/api"
		}
		api = api.Token(cfg.APIKey)
	case "brevo":
		if endpoint == "" {
			endpoint = "https://api.brevo.com/v3"
		}
		api = api.Header("api-key", cfg.APIKey)
	default:
		return nil, fmt.Errorf("newsletter: unknown driver %q", cfg.Provider)
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
		return nil, fmt.Errorf("newsletter: invalid endpoint")
	}
	api = api.BaseURL(endpoint)
	if cfg.API != nil {
		api = cfg.API(api)
	}
	if api == nil {
		return nil, fmt.Errorf("newsletter: API callback returned nil")
	}
	base := apiDriver{config: cfg, api: api}
	switch cfg.Provider {
	case "mailcoach":
		return &MailcoachDriver{base}, nil
	case "mailchimp":
		return &MailchimpDriver{base}, nil
	case "mailerlite":
		return &MailerLiteDriver{base}, nil
	default:
		return &BrevoDriver{base}, nil
	}
}

func (d apiDriver) GetAPI() *httpclient.Client { return d.api }

func (d apiDriver) request(ctx context.Context, method, path string, payload map[string]any, parameters ...any) (map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	api := d.api.URLParameters(parameters...)
	if payload != nil {
		api = api.JSON(payload)
	}
	response, err := api.Send(ctx, method, path)
	if err != nil {
		return nil, fmt.Errorf("newsletter: %w", err)
	}
	if err := response.EnsureSuccessful(); err != nil {
		return nil, fmt.Errorf("newsletter: %w", err)
	}
	if len(response.Body) == 0 {
		return nil, nil
	}
	return response.JSON[map[string]any]()
}

func unwrap(data map[string]any) map[string]any {
	value, _ := data["data"].(map[string]any)
	return value
}

func identifier(data map[string]any, key string) (string, error) {
	value := data[key]
	if value == nil || fmt.Sprint(value) == "" {
		return "", fmt.Errorf("newsletter: response is missing %s", key)
	}
	return fmt.Sprint(value), nil
}

func missing(err error) bool {
	var status *httpclient.StatusError
	return errors.As(err, &status) && status.Response.Status == 404
}

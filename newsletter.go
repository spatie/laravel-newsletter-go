// Package newsletter manages email list subscriptions in Laravel Go.
package newsletter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Member retains the provider's complete response alongside its subscription state.
type Member struct {
	Data       map[string]any
	Subscribed bool
}

// Subscription selects a list and supplies provider-specific fields and options.
type Subscription struct {
	List       string
	Properties map[string]any
	Options    map[string]any
}

// List preserves arbitrary list metadata for custom drivers.
type List struct {
	ID         string
	Properties map[string]any
}

// Driver is the extension point for newsletter providers. Implementations must be
// safe for concurrent use. A missing member is returned as nil, nil.
type Driver interface {
	Subscribe(context.Context, string, Subscription) (*Member, error)
	SubscribeOrUpdate(context.Context, string, Subscription) (*Member, error)
	Unsubscribe(context.Context, string, string) (*Member, error)
	Delete(context.Context, string, string) error
	GetMember(context.Context, string, string) (*Member, error)
}

// Config configures a provider or replaces it with a custom Driver or Factory.
// API transforms the authenticated HTTP client, for example to set a timeout.
type Config struct {
	Provider    string
	APIKey      string
	Endpoint    string
	DefaultList string
	Lists       map[string]List
	API         func(*httpclient.Client) *httpclient.Client
	Driver      Driver
	Factory     func(Config) (Driver, error)
}

// FindList resolves an empty name to the configured default list.
func (c Config) FindList(name string) (List, error) {
	if name == "" {
		name = c.DefaultList
	}
	list, ok := c.Lists[name]
	if !ok {
		return List{}, fmt.Errorf("newsletter: there is no list named %q", name)
	}
	if list.ID == "" {
		return List{}, fmt.Errorf("newsletter: list %q has no id", name)
	}
	return list, nil
}

// Package installs an application-scoped newsletter service.
type Package struct{ configure []func(*Config) }

func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		Provider:    env.String("NEWSLETTER_DRIVER", "mailcoach"),
		APIKey:      env.String("NEWSLETTER_API_KEY", ""),
		Endpoint:    env.String("NEWSLETTER_ENDPOINT", ""),
		DefaultList: env.String("NEWSLETTER_DEFAULT_LIST_NAME", "subscribers"),
		Lists:       map[string]List{"subscribers": {ID: env.String("NEWSLETTER_LIST_ID", "")}},
	}
	for _, configure := range p.configure {
		configure(&cfg)
	}
	driver := cfg.Driver
	var err error
	if driver == nil && cfg.Factory != nil {
		driver, err = cfg.Factory(cfg)
	}
	if err != nil {
		return fmt.Errorf("newsletter: create driver: %w", err)
	}
	if driver == nil {
		driver, err = NewDriver(cfg)
		if err != nil {
			return err
		}
	}
	app.Services(&Service{Driver: driver})
	return nil
}

// Service exposes the selected driver and shared membership checks.
type Service struct{ Driver }

func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

// Subscribe is the one-call shortcut for subscribing through the application.
func Subscribe(ctx context.Context, email string, subscription ...Subscription) (*Member, error) {
	input, err := subscriptionInput(subscription)
	if err != nil {
		return nil, err
	}
	return From(ctx).Subscribe(ctx, email, input)
}

// SubscribeOrUpdate subscribes or updates a member through the application.
func SubscribeOrUpdate(ctx context.Context, email string, subscription ...Subscription) (*Member, error) {
	input, err := subscriptionInput(subscription)
	if err != nil {
		return nil, err
	}
	return From(ctx).SubscribeOrUpdate(ctx, email, input)
}

// Unsubscribe unsubscribes a member, optionally from a named list.
func Unsubscribe(ctx context.Context, email string, list ...string) (*Member, error) {
	name, err := listName(list)
	if err != nil {
		return nil, err
	}
	return From(ctx).Unsubscribe(ctx, email, name)
}

// Delete deletes a member, optionally from a named list.
// Some providers delete the member across the account. See the usage guide.
func Delete(ctx context.Context, email string, list ...string) error {
	name, err := listName(list)
	if err != nil {
		return err
	}
	return From(ctx).Delete(ctx, email, name)
}

// GetMember looks up a member in the named or default list.
func GetMember(ctx context.Context, email string, list ...string) (*Member, error) {
	name, err := listName(list)
	if err != nil {
		return nil, err
	}
	return From(ctx).GetMember(ctx, email, name)
}

// HasMember reports whether a member exists, including unsubscribed members.
func HasMember(ctx context.Context, email string, list ...string) (bool, error) {
	name, err := listName(list)
	if err != nil {
		return false, err
	}
	return From(ctx).HasMember(ctx, email, name)
}

// IsSubscribed reports whether a member is subscribed to the named or default list.
func IsSubscribed(ctx context.Context, email string, list ...string) (bool, error) {
	name, err := listName(list)
	if err != nil {
		return false, err
	}
	return From(ctx).IsSubscribed(ctx, email, name)
}

// GetAPI returns the application's authenticated newsletter HTTP client.
func GetAPI(ctx context.Context) *httpclient.Client { return From(ctx).GetAPI() }

func subscriptionInput(subscription []Subscription) (Subscription, error) {
	if len(subscription) > 1 {
		return Subscription{}, errors.New("newsletter: provide at most one subscription")
	}
	if len(subscription) == 1 {
		return subscription[0], nil
	}
	return Subscription{}, nil
}

func listName(list []string) (string, error) {
	if len(list) > 1 {
		return "", errors.New("newsletter: provide at most one list name")
	}
	if len(list) == 1 {
		return list[0], nil
	}
	return "", nil
}

func (s *Service) HasMember(ctx context.Context, email string, list string) (bool, error) {
	member, err := s.GetMember(ctx, email, list)
	return member != nil, err
}

func (s *Service) IsSubscribed(ctx context.Context, email string, list string) (bool, error) {
	member, err := s.GetMember(ctx, email, list)
	return member != nil && member.Subscribed, err
}

// GetAPI returns the authenticated Laravel HTTP client when the driver exposes one.
// Custom drivers may implement GetAPI to expose their own client.
func (s *Service) GetAPI() *httpclient.Client {
	if driver, ok := s.Driver.(interface{ GetAPI() *httpclient.Client }); ok {
		return driver.GetAPI()
	}
	return nil
}

// NullDriver suppresses network calls. LogCalls records operations with slog.
// Empty results mean that no real subscription or member was created.
type NullDriver struct{ LogCalls bool }

func (d NullDriver) record(ctx context.Context, method, email, list string) {
	if d.LogCalls {
		slog.DebugContext(ctx, "Called Spatie Newsletter method", "method", method, "email", email, "list", list)
	}
}

func (d NullDriver) Subscribe(ctx context.Context, email string, input Subscription) (*Member, error) {
	d.record(ctx, "Subscribe", email, input.List)
	return nil, nil
}
func (d NullDriver) SubscribeOrUpdate(ctx context.Context, email string, input Subscription) (*Member, error) {
	d.record(ctx, "SubscribeOrUpdate", email, input.List)
	return nil, nil
}
func (d NullDriver) Unsubscribe(ctx context.Context, email, list string) (*Member, error) {
	d.record(ctx, "Unsubscribe", email, list)
	return nil, nil
}
func (d NullDriver) Delete(ctx context.Context, email, list string) error {
	d.record(ctx, "Delete", email, list)
	return nil
}
func (d NullDriver) GetMember(ctx context.Context, email, list string) (*Member, error) {
	d.record(ctx, "GetMember", email, list)
	return nil, nil
}

func merge(base, overrides map[string]any) map[string]any {
	result := make(map[string]any, len(base)+len(overrides))
	maps.Copy(result, base)
	maps.Copy(result, overrides)
	return result
}

var _ laravel.Package = (*Package)(nil)

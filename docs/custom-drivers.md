---
title: Custom drivers
weight: 4
---

Implement `newsletter.Driver` to integrate another provider. The interface receives a context on every operation:

```go
type Driver interface {
    Subscribe(context.Context, string, newsletter.Subscription) (*newsletter.Member, error)
    SubscribeOrUpdate(context.Context, string, newsletter.Subscription) (*newsletter.Member, error)
    Unsubscribe(context.Context, string, string) (*newsletter.Member, error)
    Delete(context.Context, string, string) error
    GetMember(context.Context, string, string) (*newsletter.Member, error)
}
```

Return `nil, nil` when a lookup finds no member. Return a `Member` with the original provider fields in `Data` and the correct `Subscribed` state. The service uses `GetMember` for `HasMember` and `IsSubscribed`.

Set the selected driver explicitly:

```go
newsletter.New(func(cfg *newsletter.Config) {
    cfg.Driver = myDriver
})
```

Or construct a fresh driver per application using the final configuration:

```go
newsletter.New(func(cfg *newsletter.Config) {
    cfg.Factory = func(config newsletter.Config) (newsletter.Driver, error) {
        return NewMyDriver(config)
    }
})
```

`NewMyDriver` is your constructor. The factory receives environment defaults followed by all configuration callbacks. `Config.FindList(name)` resolves a named or default list, including its ID and arbitrary `List.Properties`. `Subscription.Properties` and `Subscription.Options` retain arbitrary provider-specific fields. An explicitly supplied driver takes precedence over the factory.

Use these extension points rather than registering a duplicate Laravel service. Laravel Go v0.1.0 returns the first service of a given type.

You can wrap a built-in driver with your own implementation. Call `newsletter.NewDriver(config)` to construct one without registering it. Drivers and their configuration should be immutable after registration and safe for concurrent use.

## Customizing the HTTP client

All built-in drivers use Laravel's HTTP client. Customize the authenticated client with `Config.API`:

```go
newsletter.New(func(cfg *newsletter.Config) {
    cfg.API = func(client *httpclient.Client) *httpclient.Client {
        return client.Timeout(10 * time.Second).Header("X-Application", "my-app")
    }
})
```

You can configure transport, proxy, TLS, redirects, headers or request hooks. Build from the supplied client rather than `httpclient.New` so application settings and test fakes continue to apply. Every provider supports an explicit API base URL through `Config.Endpoint`.

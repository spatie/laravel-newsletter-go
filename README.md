<a href="https://spatie.be/open-source">
<picture>
<source media="(prefers-color-scheme: dark)" srcset="https://spatie.be/packages/header/laravel-newsletter-go/html/dark.webp">
<img alt="Logo for laravel-newsletter-go" src="https://spatie.be/packages/header/laravel-newsletter-go/html/light.webp">
</picture>
</a>

# Manage newsletters in Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-newsletter-go?style=flat-square)](https://github.com/spatie/laravel-newsletter-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-newsletter-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-newsletter-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-newsletter-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-newsletter-go)

This package provides an easy way to integrate subscriptions to email lists of various email services.

Currently this package supports:

- [Mailcoach](https://mailcoach.app) (built by us :-))
- [MailChimp](https://mailchimp.com)
- [MailerLite](https://mailerlite.com)
- [Brevo](https://brevo.com)

Null and logging drivers let you work without sending API requests. You can also provide your own driver.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-newsletter-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-newsletter-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

This package requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-newsletter-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-newsletter-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ newsletter.New() },
    }
}
```

Configure your provider in the application's environment:

```dotenv
NEWSLETTER_DRIVER=mailcoach
NEWSLETTER_API_KEY=your-api-key
NEWSLETTER_ENDPOINT=https://your-mailcoach-domain/api
NEWSLETTER_LIST_ID=your-email-list-uuid
```

Supported driver names are `mailcoach`, `mailchimp`, `mailerlite`, `brevo`, `null` and `log`. No additional SDK is needed. See [installation and setup](https://spatie.be/docs/laravel-newsletter-go/v1/installation-and-setup) for each provider and multiple lists.

## Usage

```go
member, err := newsletter.Subscribe(r, "rincewind@discworld.com")
if err != nil {
    return web.Fail(err)
}
return web.JSON(member)
```

`r` is the handler's `*web.Request`. From a job or listener, pass its `context.Context` instead.

### Subscribing, updating and unsubscribing

For Mailcoach, you can pass extra attributes. For MailChimp, use merge fields such as `FNAME`. For MailerLite, use subscriber fields such as `name`. For Brevo, use uppercase contact attributes such as `FIRSTNAME`.

```go
service := newsletter.From(ctx)
member, err := service.SubscribeOrUpdate(ctx, "rincewind@discworld.com", newsletter.Subscription{
    List: "subscribers",
    Properties: map[string]any{"first_name": "Rince", "last_name": "Wind"},
})
```

`Subscription.List` is the name of a configured list. Leave it empty to use the default. `Subscription.Options` passes additional provider options, such as MailChimp interests. Mailcoach ignores options, matching the PHP package.

```go
member, err := service.Unsubscribe(ctx, "the.luggage@discworld.com", "")
```

For MailerLite, an explicit list removes only that group. Without a list, it marks the subscriber as unsubscribed across the account. Brevo always removes only the selected or default list membership.

### Deleting subscribers

Deleting is not the same as unsubscribing. Deleting a member removes their history. In most cases, you want to use `Unsubscribe` instead of `Delete`.

```go
err := newsletter.From(ctx).Delete(ctx, "rincewind@discworld.com", "")
```

**Brevo deletes the contact across the entire account, regardless of the list name.**

### Getting subscriber info

```go
member, err := newsletter.From(ctx).GetMember(ctx, "lord.vetinari@discworld.com", "")
found, err := newsletter.From(ctx).HasMember(ctx, "nanny.ogg@discworld.com", "")
subscribed, err := newsletter.From(ctx).IsSubscribed(ctx, "lord.vetinari@discworld.com", "")
```

`Member.Data` contains the complete provider response. `Member.Subscribed` describes the provider's subscription state. A missing member returns `nil, nil`. API failures return errors. Use `errors.As` with `*httpclient.StatusError` to inspect the status instead of PHP's mutable last-error methods.

### Need something else?

`newsletter.From(ctx).GetAPI()` returns the authenticated Laravel HTTP client, so you can call other provider endpoints. MailChimp's `SubscribePending` and `GetMembers` are available on `service.Driver.(*newsletter.MailchimpDriver)`.

Use `Config.API` to configure timeouts, transport, headers or hooks. Explicit configuration callbacks run after environment defaults. `Config.Driver` injects a custom driver and `Config.Factory` constructs one from the final configuration. Custom list metadata is available through `List.Properties`. See [custom drivers](https://spatie.be/docs/laravel-newsletter-go/v1/custom-drivers).

Built-in clients are safe for concurrent use after configuration. Custom drivers must be too. There is no package-global service or last-error state. Mailcoach upserts only fall back to lookup and update after a 409 or 422 response, not after an authentication, transport or server error.

See the [documentation](https://spatie.be/docs/laravel-newsletter-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

Tests use Laravel's `httpclienttest` fake with stray requests prevented. See [testing](https://spatie.be/docs/laravel-newsletter-go/v1/testing) for an example in a consuming application.

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-newsletter-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.

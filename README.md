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

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-newsletter-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-newsletter-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

This package requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

You can install this package using Go modules:

```sh
go get github.com/spatie/laravel-newsletter-go@v0.1.1
```

Add the package to `bootstrap/app.go`. Installing the module alone does not activate it.

```go
import (
    "github.com/spatie/laravel-newsletter-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{newsletter.New()},
    }
}
```

The package reads its configuration from the application's environment. There is no config file to publish.

```dotenv
NEWSLETTER_DRIVER=mailcoach
NEWSLETTER_API_KEY=your-api-key
NEWSLETTER_ENDPOINT=https://your-mailcoach-domain/api
NEWSLETTER_LIST_ID=your-email-list-uuid
NEWSLETTER_DEFAULT_LIST_NAME=subscribers
```

The default driver is `mailcoach` and the default list name is `subscribers`. You may use `log` or `null` to prevent calling the API directly from your environment.

To configure multiple lists, pass a configuration callback to `newsletter.New` in `bootstrap/app.go`. Explicit configuration callbacks run after the environment defaults:

```go
newsletter.New(func(cfg *newsletter.Config) {
    cfg.DefaultList = "subscribers"
    cfg.Lists = map[string]newsletter.List{
        "subscribers": {ID: "your-list-id"},
        "customers": {ID: "another-list-id"},
    }
})
```

You can set list names to any string you want and add as many lists as you want. Each list also has a `Properties` map for custom metadata. The list name can be used in the various methods.

### Using Mailcoach

To let this package work with Mailcoach, set `NEWSLETTER_DRIVER=mailcoach`. No additional SDK is needed.

Next, you must provide values for the API key, endpoint and list ID. You'll find the API key and endpoint in the [Mailcoach](https://mailcoach.app) settings screen. The list ID must be the UUID of an email list on Mailcoach. You'll find this value on the settings screen of an email list.

The endpoint is the full API base URL, including `/api` when your installation uses it. Extra properties are sent as subscriber attributes. The options map is ignored, matching PHP.

### Using MailChimp

To use MailChimp, set `NEWSLETTER_DRIVER=mailchimp`. No additional SDK is needed.

Next, you must provide values for the API key and list ID. You'll find these values in the MailChimp UI.

Leave `NEWSLETTER_ENDPOINT` unset. The datacenter is derived from the API key's suffix, such as `us7` in `your-key-us7`. You can provide an explicit API base URL when needed.

Properties become merge fields. The options map can override the default `email_address`, `status`, `email_type` and `merge_fields`, and can supply interests or marketing permissions.

### Using MailerLite

To use MailerLite, set `NEWSLETTER_DRIVER=mailerlite`. No additional SDK is needed.

You need to provide the API key and the group ID using `NEWSLETTER_LIST_ID`. These can be found in your MailerLite Dashboard under Integrations > API.

The endpoint defaults to `https://connect.mailerlite.com/api`. Properties become subscriber fields. Options can override fields, groups and email, matching PHP.

`Subscribe` and `SubscribeOrUpdate` both use MailerLite's create-or-update endpoint. Member lookups are scoped to the selected group.

### Using Brevo

To use Brevo, set `NEWSLETTER_DRIVER=brevo`. No additional SDK is needed.

Set the API key using `NEWSLETTER_API_KEY`. The API key can be found in your Brevo dashboard under SMTP & API > API Keys. Set `NEWSLETTER_LIST_ID` to the positive integer ID of a contact list under Contacts > Lists. Numeric strings from your environment are supported.

The endpoint defaults to `https://api.brevo.com/v3`. Set `Config.API` to customize HTTP settings such as timeouts or transport.

Pass existing Brevo contact attributes, using their uppercase names:

```go
member, err := newsletter.SubscribeOrUpdate(ctx, "jane@example.com", newsletter.Subscription{
    Properties: map[string]any{"FIRSTNAME": "Jane"},
    List: "subscribers",
})
```

`Subscribe` creates a contact and fails if it already exists. `SubscribeOrUpdate` also updates existing contacts. `Subscription.Options` accepts additional Brevo create-contact fields, such as `smsBlacklisted`. It cannot override the email, attributes, selected list or create/update mode supplied by the method. Existing email blocklisting is not automatically cleared.

`GetMember`, `HasMember` and `IsSubscribed` use the selected list, or the default list when omitted. `IsSubscribed` also checks email blocklisting and list-specific unsubscriptions.

`Unsubscribe` removes the contact from only the selected or default list. It does not globally blocklist or delete the contact. **`Delete` permanently deletes the contact across the Brevo account, regardless of the list name.** Use `Unsubscribe` to remove only list membership.

Failed API requests return errors. Subscribe, update and unsubscribe return the refreshed contact. If that follow-up lookup fails, they return an error even though the preceding mutation may already have succeeded.

## Usage

After you've installed the package and filled in the configuration, working with this package will be a breeze. All the following examples use the package functions. Don't forget to import the package at the top of your file.

```go
import "github.com/spatie/laravel-newsletter-go"
```

Pass `ctx`, the context from your job, listener or command. In a handler, pass `r`, the `*web.Request`, instead. Examples keep the returned `err` without handling it each time. Handle errors before using the returned member.

### Subscribing, updating and unsubscribing

Subscribing an email address can be done like this:

```go
member, err := newsletter.Subscribe(ctx, "rincewind@discworld.com")
```

Let's unsubscribe someone:

```go
member, err := newsletter.Unsubscribe(ctx, "the.luggage@discworld.com")
```

For Mailcoach, you can pass extra attributes in `Properties`:

```go
member, err := newsletter.Subscribe(ctx, "rincewind@discworld.com", newsletter.Subscription{
    Properties: map[string]any{"first_name": "Rince", "last_name": "Wind"},
})
```

For MailChimp you can pass merge variables in `Properties`:

```go
member, err := newsletter.Subscribe(ctx, "rincewind@discworld.com", newsletter.Subscription{
    Properties: map[string]any{"FNAME": "Rince", "LNAME": "Wind"},
})
```

For MailerLite you can pass subscriber fields in `Properties`:

```go
member, err := newsletter.Subscribe(ctx, "rincewind@discworld.com", newsletter.Subscription{
    Properties: map[string]any{"name": "Rince", "last_name": "Wind"},
})
```

You can subscribe someone to a specific list by passing a list name:

```go
member, err := newsletter.Subscribe(ctx, "rincewind@discworld.com", newsletter.Subscription{
    List: "subscribers",
})
```

`List` is the name of a list you configured in `newsletter.Config`. Leave it empty to use the default list.

You can also subscribe and/or update someone. The person will be subscribed or updated if they are already subscribed:

```go
member, err := newsletter.SubscribeOrUpdate(ctx, "rincewind@discworld.com", newsletter.Subscription{
    Properties: map[string]any{"first_name": "Rince", "last_name": "Wind"},
})
```

For MailChimp, you can subscribe someone to one or more specific groups or interests by using `Options`:

```go
member, err := newsletter.SubscribeOrUpdate(ctx, "rincewind@discworld.com", newsletter.Subscription{
    Properties: map[string]any{"FNAME": "Rince", "LNAME": "Wind"},
    List: "subscribers",
    Options: map[string]any{
        "interests": map[string]bool{"first-interest-id": true, "second-interest-id": false},
    },
})
```

Simply add `false` if you want to remove someone from a group or interest.

Here's how to unsubscribe someone from a specific list:

```go
member, err := newsletter.Unsubscribe(ctx, "rincewind@discworld.com", "subscribers")
```

For MailerLite, passing a list name removes the subscriber from the matching group. Without a list name, the subscriber is marked as unsubscribed across the account. Brevo removes only the selected or default list membership.

### Deleting subscribers

Deleting is not the same as unsubscribing. Unlike unsubscribing, deleting a member will result in the loss of all history (add/opt-in/edits) as well as removing them from the list. In most cases, you want to use `Unsubscribe` instead of `Delete`.

Here's how to perform a delete:

```go
err := newsletter.Delete(ctx, "rincewind@discworld.com")
```

**Brevo and MailerLite delete the contact across the entire account.** MailerLite first finds the subscriber in the selected group. MailChimp archives the member through its DELETE endpoint. Mailcoach deletes the subscriber found in the selected email list.

### Getting subscriber info

You can get information on a subscriber by using the `GetMember` function:

```go
member, err := newsletter.GetMember(ctx, "lord.vetinari@discworld.com")
```

Every driver returns `*newsletter.Member` with the complete provider response in `Data`. `Subscribed` contains the provider's subscription state. If there's no one subscribed with that email address the function will return `nil, nil`.

There's also a convenient method to check if someone is already a member, including an unsubscribed member:

```go
found, err := newsletter.HasMember(ctx, "nanny.ogg@discworld.com")
```

In addition to this, you can also check if a user is subscribed to your list:

```go
subscribed, err := newsletter.IsSubscribed(ctx, "lord.vetinari@discworld.com")
```

Pass a list name as the last argument to `Delete`, `GetMember`, `HasMember` or `IsSubscribed` to use a specific list.

### Need something else?

If you need more functionality you get an instance of the authenticated Laravel HTTP client with:

```go
api := newsletter.GetAPI(ctx)
```

See [usage](https://spatie.be/docs/laravel-newsletter-go/v1/usage) for MailChimp's extra methods and error handling, or [custom drivers](https://spatie.be/docs/laravel-newsletter-go/v1/custom-drivers) to replace a driver or customize its HTTP client. The service returned by `newsletter.From(ctx)` also exposes every driver operation directly.

## Testing

Run the tests with:

```sh
go test -race ./...
```

### Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](https://github.com/spatie/.github/blob/main/CONTRIBUTING.md) for details.

## Security

If you discover any security-related issues, please email [security@spatie.be](mailto:security@spatie.be) instead of using the issue tracker.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-newsletter-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.

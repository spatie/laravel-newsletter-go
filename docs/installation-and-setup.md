---
title: Installation and setup
weight: 2
---

## Upgrading to v0.1.4

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

This package requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.7.0`.

You can install this package using Go modules:

```sh
go get github.com/spatie/laravel-newsletter-go@v0.1.4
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

## Using Mailcoach

To let this package work with Mailcoach, set `NEWSLETTER_DRIVER=mailcoach`. No additional SDK is needed.

Next, you must provide values for the API key, endpoint and list ID. You'll find the API key and endpoint in the [Mailcoach](https://mailcoach.app) settings screen. The list ID must be the UUID of an email list on Mailcoach. You'll find this value on the settings screen of an email list.

The endpoint is the full API base URL, including `/api` when your installation uses it. Extra properties are sent as subscriber attributes. The options map is ignored, matching PHP.

## Using MailChimp

To use MailChimp, set `NEWSLETTER_DRIVER=mailchimp`. No additional SDK is needed.

Next, you must provide values for the API key and list ID. You'll find these values in the MailChimp UI.

Leave `NEWSLETTER_ENDPOINT` unset. The datacenter is derived from the API key's suffix, such as `us7` in `your-key-us7`. You can provide an explicit API base URL when needed.

Properties become merge fields. The options map can override the default `email_address`, `status`, `email_type` and `merge_fields`, and can supply interests or marketing permissions.

## Using MailerLite

To use MailerLite, set `NEWSLETTER_DRIVER=mailerlite`. No additional SDK is needed.

You need to provide the API key and the group ID using `NEWSLETTER_LIST_ID`. These can be found in your MailerLite Dashboard under Integrations > API.

The endpoint defaults to `https://connect.mailerlite.com/api`. Properties become subscriber fields. Options can override fields, groups and email, matching PHP.

`Subscribe` and `SubscribeOrUpdate` both use MailerLite's create-or-update endpoint. Member lookups are scoped to the selected group.

## Using Brevo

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

## Null and logging drivers

Use `NEWSLETTER_DRIVER=null` to prevent API calls. Use `log` to also record method calls at debug level through `slog`. Both drivers return empty results and no errors. Membership checks return false because no real member was looked up. An explicitly empty driver name also selects the null driver.

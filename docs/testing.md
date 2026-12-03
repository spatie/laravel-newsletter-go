---
title: Testing
weight: 90
---

Run the tests with:

```sh
go test -race ./...
```

The package tests fake HTTP with Laravel's `httpclienttest` and prevent stray requests. They cover all providers, named lists, payload options, missing members, failure handling, cancellation, concurrent use and custom drivers through a host route.

In a consuming application, install the package and fake its provider:

```go
func TestSubscribes(t *testing.T) {
    client := laraveltest.New(t, laravel.Options{
        Packages: []laravel.Package{newsletter.New()},
    }, laraveltest.Env(map[string]string{
        "NEWSLETTER_DRIVER": "mailchimp",
        "NEWSLETTER_API_KEY": "test-us7",
        "NEWSLETTER_LIST_ID": "list-id",
    }))

    api := httpclienttest.New(client).
        Respond("us7.api.mailchimp.com/*", httpclienttest.JSON(map[string]any{
            "email_address": "rincewind@discworld.com",
            "status": "subscribed",
        })).
        PreventStrayRequests()

    member, err := newsletter.Subscribe(client.Context(), "rincewind@discworld.com")
    if err != nil || member == nil || !member.Subscribed {
        t.Fatalf("member=%v error=%v", member, err)
    }
    api.AssertSentCount(1)
}
```

Import `testing`, `github.com/spatie/laravel-newsletter-go`, `go.laravel.com`, `go.laravel.com/laraveltest` and `go.laravel.com/httpclienttest`.

Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

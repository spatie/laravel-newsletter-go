---
title: Usage
weight: 3
---

After you've installed the package and filled in the configuration, working with this package will be a breeze. All the following examples use the package functions. Don't forget to import the package at the top of your file.

```go
import "github.com/spatie/laravel-newsletter-go"
```

Pass `ctx`, the context from your job, listener or command. In a handler, pass `r`, the `*web.Request`, instead. Examples keep the returned `err` without handling it each time. Handle errors before using the returned member.

## Subscribing, updating and unsubscribing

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

## Deleting subscribers

Deleting is not the same as unsubscribing. Unlike unsubscribing, deleting a member will result in the loss of all history (add/opt-in/edits) as well as removing them from the list. In most cases, you want to use `Unsubscribe` instead of `Delete`.

Here's how to perform a delete:

```go
err := newsletter.Delete(ctx, "rincewind@discworld.com")
```

**Brevo and MailerLite delete the contact across the entire account.** MailerLite first finds the subscriber in the selected group. MailChimp archives the member through its DELETE endpoint. Mailcoach deletes the subscriber found in the selected email list.

## Getting subscriber info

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

## Need something else?

If you need more functionality you get an instance of the authenticated Laravel HTTP client with:

```go
api := newsletter.GetAPI(ctx)
```

It uses the selected provider's base URL and credentials. Laravel's application HTTP settings and fakes still apply. A custom driver may expose a client through `GetAPI() *httpclient.Client`. A driver without this method returns nil. See [custom drivers](custom-drivers.md) to replace a driver or customize its HTTP client.

MailChimp has two extra methods:

```go
driver := newsletter.From(ctx).Driver.(*newsletter.MailchimpDriver)
member, err := driver.SubscribePending(ctx, "rincewind@discworld.com", newsletter.Subscription{})
page, err := driver.GetMembers(ctx, "subscribers", url.Values{"count": {"50"}, "offset": {"0"}})
```

Import `net/url` for `url.Values`. Only use that type assertion when your application is configured for MailChimp. `GetMembers` returns the full paginated response. `SubscribePending` forces pending status, even if options specify another status. The service returned by `newsletter.From(ctx)` also exposes every driver operation directly.

## Handling errors

Operations return errors directly rather than storing PHP's mutable `getLastError` or `lastActionSucceeded` state. This keeps concurrent requests independent. A handler can return the error to Laravel:

```go
member, err := newsletter.Subscribe(r, "rincewind@discworld.com")
if err != nil {
    return web.Fail(err)
}
return web.JSON(member)
```

Import `go.laravel.com/web` for the handler response helpers. Lookups return `nil, nil` for a missing member, so check for nil before reading its fields. Use `errors.As` with `*httpclient.StatusError` to inspect failed API responses. Cancellation is preserved for `errors.Is(err, context.Canceled)`.

Mutations are not automatically retried. A failed follow-up read does not undo a successful mutation. Mailcoach upserts only fall back to lookup and update after a 409 or 422 response, not after an authentication, transport or server error.

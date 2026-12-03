# Changelog

## v0.1.1 - 2026-12-03

- Follow the PHP README's structure, headings and prose in the README and documentation, adapting installation and examples for Go.
- Add one-call `SubscribeOrUpdate`, `Unsubscribe`, `Delete`, `GetMember`, `HasMember`, `IsSubscribed` and `GetAPI` functions alongside `Subscribe`.
- Allow the list argument to be omitted from the new functions to use the default list. Existing service methods and custom drivers are unchanged.
- Keep error handling in its own section so the common examples stay short.

## v0.1.0 - 2026-12-03

- Initial Laravel Go port with Mailcoach, MailChimp, MailerLite, Brevo, null and logging drivers.
- Named and default lists, provider-specific properties and options, custom drivers and factories, and configurable Laravel HTTP clients.
- MailChimp pending subscriptions and paginated member listing.
- Application-scoped services and a one-call subscription shortcut.
- Explicit per-call errors replace PHP's last-error state. Missing members return nil without an error. Mailcoach upserts only fall back after 409 or 422 responses.

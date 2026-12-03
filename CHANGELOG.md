# Changelog

## v0.1.0 - 2026-12-03

- Initial Laravel Go port with Mailcoach, MailChimp, MailerLite, Brevo, null and logging drivers.
- Named and default lists, provider-specific properties and options, custom drivers and factories, and configurable Laravel HTTP clients.
- MailChimp pending subscriptions and paginated member listing.
- Application-scoped services and a one-call subscription shortcut.
- Explicit per-call errors replace PHP's last-error state. Missing members return nil without an error. Mailcoach upserts only fall back after 409 or 422 responses.

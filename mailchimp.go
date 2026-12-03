package newsletter

import (
	"context"
	"crypto/md5"
	"fmt"
	"net/url"
	"strings"
)

// MailchimpDriver manages Mailchimp list members, including pending subscriptions.
type MailchimpDriver struct{ apiDriver }

func (d *MailchimpDriver) Subscribe(ctx context.Context, email string, input Subscription) (*Member, error) {
	return d.subscribe(ctx, "POST", email, input)
}

func (d *MailchimpDriver) SubscribeOrUpdate(ctx context.Context, email string, input Subscription) (*Member, error) {
	return d.subscribe(ctx, "PUT", email, input)
}

func (d *MailchimpDriver) SubscribePending(ctx context.Context, email string, input Subscription) (*Member, error) {
	input.Options = merge(input.Options, map[string]any{"status": "pending"})
	return d.Subscribe(ctx, email, input)
}

func (d *MailchimpDriver) subscribe(ctx context.Context, method, email string, input Subscription) (*Member, error) {
	list, err := d.config.FindList(input.List)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"email_address": email, "status": "subscribed", "email_type": "html"}
	if len(input.Properties) > 0 {
		payload["merge_fields"] = input.Properties
	}
	path := "lists/{list}/members"
	if method == "PUT" {
		path += "/{hash}"
	}
	data, err := d.request(ctx, method, path, merge(payload, input.Options), "list", list.ID, "hash", subscriberHash(email))
	return mailchimpMember(data), err
}

func (d *MailchimpDriver) GetMember(ctx context.Context, email, listName string) (*Member, error) {
	list, err := d.config.FindList(listName)
	if err != nil {
		return nil, err
	}
	data, err := d.request(ctx, "GET", "lists/{list}/members/{hash}", nil, "list", list.ID, "hash", subscriberHash(email))
	if missing(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	address, _ := data["email_address"].(string)
	if !strings.EqualFold(address, email) {
		return nil, nil
	}
	return mailchimpMember(data), nil
}

// GetMembers returns the complete paginated API response. Parameters such as
// count, offset and fields are passed through to Mailchimp.
func (d *MailchimpDriver) GetMembers(ctx context.Context, listName string, parameters url.Values) (map[string]any, error) {
	list, err := d.config.FindList(listName)
	if err != nil {
		return nil, err
	}
	path := "lists/{list}/members"
	if len(parameters) > 0 {
		path += "?" + parameters.Encode()
	}
	return d.request(ctx, "GET", path, nil, "list", list.ID)
}

func (d *MailchimpDriver) Unsubscribe(ctx context.Context, email, listName string) (*Member, error) {
	list, err := d.config.FindList(listName)
	if err != nil {
		return nil, err
	}
	data, err := d.request(ctx, "PATCH", "lists/{list}/members/{hash}", map[string]any{"status": "unsubscribed"}, "list", list.ID, "hash", subscriberHash(email))
	return mailchimpMember(data), err
}

func (d *MailchimpDriver) Delete(ctx context.Context, email, listName string) error {
	list, err := d.config.FindList(listName)
	if err != nil {
		return err
	}
	_, err = d.request(ctx, "DELETE", "lists/{list}/members/{hash}", nil, "list", list.ID, "hash", subscriberHash(email))
	return err
}

func subscriberHash(email string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(strings.ToLower(email))))
}

func mailchimpMember(data map[string]any) *Member {
	if data == nil {
		return nil
	}
	return &Member{Data: data, Subscribed: data["status"] == "subscribed"}
}

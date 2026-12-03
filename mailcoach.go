package newsletter

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"go.laravel.com/httpclient"
)

// MailcoachDriver manages subscribers on a hosted or self-hosted Mailcoach API.
type MailcoachDriver struct{ apiDriver }

func (d *MailcoachDriver) Subscribe(ctx context.Context, email string, input Subscription) (*Member, error) {
	list, err := d.config.FindList(input.List)
	if err != nil {
		return nil, err
	}
	payload := merge(input.Properties, map[string]any{"email": email, "email_list_uuid": list.ID})
	data, err := d.request(ctx, "POST", "email-lists/{list}/subscribers", payload, "list", list.ID)
	return mailcoachMember(unwrap(data)), err
}

func (d *MailcoachDriver) SubscribeOrUpdate(ctx context.Context, email string, input Subscription) (*Member, error) {
	member, err := d.Subscribe(ctx, email, input)
	if err == nil {
		return member, nil
	}
	var status *httpclient.StatusError
	if !errors.As(err, &status) || (status.Response.Status != 422 && status.Response.Status != 409) {
		return nil, err
	}
	createErr := err
	member, err = d.GetMember(ctx, email, input.List)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, createErr
	}
	uuid, err := identifier(member.Data, "uuid")
	if err != nil {
		return nil, err
	}
	data, err := d.request(ctx, "PATCH", "subscribers/{uuid}", merge(member.Data, input.Properties), "uuid", uuid)
	return mailcoachMember(unwrap(data)), err
}

func (d *MailcoachDriver) GetMember(ctx context.Context, email, listName string) (*Member, error) {
	list, err := d.config.FindList(listName)
	if err != nil {
		return nil, err
	}
	data, err := d.request(ctx, "GET", "email-lists/{list}/subscribers?"+url.Values{"filter[email]": {email}}.Encode(), nil, "list", list.ID)
	if err != nil {
		return nil, err
	}
	items, ok := data["data"].([]any)
	if !ok {
		return nil, fmt.Errorf("newsletter: Mailcoach response is missing subscriber data")
	}
	if len(items) == 0 {
		return nil, nil
	}
	item, ok := items[0].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("newsletter: invalid Mailcoach subscriber")
	}
	return mailcoachMember(item), nil
}

func (d *MailcoachDriver) Unsubscribe(ctx context.Context, email, listName string) (*Member, error) {
	member, err := d.GetMember(ctx, email, listName)
	if err != nil || member == nil {
		return nil, err
	}
	uuid, err := identifier(member.Data, "uuid")
	if err != nil {
		return nil, err
	}
	_, err = d.request(ctx, "POST", "subscribers/{uuid}/unsubscribe", nil, "uuid", uuid)
	if err != nil {
		return nil, err
	}
	return d.GetMember(ctx, email, listName)
}

func (d *MailcoachDriver) Delete(ctx context.Context, email, listName string) error {
	member, err := d.GetMember(ctx, email, listName)
	if err != nil || member == nil {
		return err
	}
	uuid, err := identifier(member.Data, "uuid")
	if err != nil {
		return err
	}
	_, err = d.request(ctx, "DELETE", "subscribers/{uuid}", nil, "uuid", uuid)
	return err
}

func mailcoachMember(data map[string]any) *Member {
	if data == nil {
		return nil
	}
	subscribed, _ := data["subscribed_at"].(string)
	return &Member{Data: data, Subscribed: subscribed != ""}
}

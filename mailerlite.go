package newsletter

import (
	"context"
)

// MailerLiteDriver manages subscribers and group membership.
type MailerLiteDriver struct{ apiDriver }

func (d *MailerLiteDriver) Subscribe(ctx context.Context, email string, input Subscription) (*Member, error) {
	list, err := d.config.FindList(input.List)
	if err != nil {
		return nil, err
	}
	fields := merge(nil, input.Properties)
	payload := merge(map[string]any{"email": email, "groups": []string{list.ID}, "fields": fields}, input.Options)
	data, err := d.request(ctx, "POST", "subscribers", payload)
	return mailerliteMember(unwrap(data)), err
}

func (d *MailerLiteDriver) SubscribeOrUpdate(ctx context.Context, email string, input Subscription) (*Member, error) {
	return d.Subscribe(ctx, email, input)
}

func (d *MailerLiteDriver) GetMember(ctx context.Context, email, listName string) (*Member, error) {
	list, err := d.config.FindList(listName)
	if err != nil {
		return nil, err
	}
	data, err := d.request(ctx, "GET", "subscribers/{email}", nil, "email", email)
	if missing(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	member := unwrap(data)
	groups, _ := member["groups"].([]any)
	for _, group := range groups {
		item, ok := group.(map[string]any)
		if ok && item["id"] == list.ID {
			return mailerliteMember(member), nil
		}
	}
	return nil, nil
}

// Unsubscribe without a list changes the account-wide subscription status.
// An explicit list only removes membership of that group.
func (d *MailerLiteDriver) Unsubscribe(ctx context.Context, email, listName string) (*Member, error) {
	member, err := d.GetMember(ctx, email, listName)
	if err != nil || member == nil {
		return nil, err
	}
	if listName == "" {
		return d.Subscribe(ctx, email, Subscription{Options: map[string]any{"status": "unsubscribed"}})
	}
	list, err := d.config.FindList(listName)
	if err != nil {
		return nil, err
	}
	id, err := identifier(member.Data, "id")
	if err != nil {
		return nil, err
	}
	_, err = d.request(ctx, "DELETE", "groups/{group}/subscribers/{subscriber}", nil, "group", list.ID, "subscriber", id)
	if err != nil {
		return nil, err
	}
	return d.GetMember(ctx, email, "")
}

func (d *MailerLiteDriver) Delete(ctx context.Context, email, listName string) error {
	member, err := d.GetMember(ctx, email, listName)
	if err != nil || member == nil {
		return err
	}
	id, err := identifier(member.Data, "id")
	if err != nil {
		return err
	}
	_, err = d.request(ctx, "DELETE", "subscribers/{id}", nil, "id", id)
	return err
}

func mailerliteMember(data map[string]any) *Member {
	if data == nil {
		return nil
	}
	return &Member{Data: data, Subscribed: data["status"] == "active"}
}

package newsletter

import (
	"context"
	"fmt"
	"strconv"
)

// BrevoDriver manages contacts. Deleting a contact affects the entire account.
type BrevoDriver struct{ apiDriver }

func (d *BrevoDriver) Subscribe(ctx context.Context, email string, input Subscription) (*Member, error) {
	return d.create(ctx, email, input, false)
}

func (d *BrevoDriver) SubscribeOrUpdate(ctx context.Context, email string, input Subscription) (*Member, error) {
	return d.create(ctx, email, input, true)
}

func (d *BrevoDriver) create(ctx context.Context, email string, input Subscription, update bool) (*Member, error) {
	id, err := d.listID(input.List)
	if err != nil {
		return nil, err
	}
	payload := merge(input.Options, map[string]any{
		"email": email, "attributes": merge(nil, input.Properties), "listIds": []int64{id}, "updateEnabled": update,
	})
	if _, err := d.request(ctx, "POST", "contacts", payload); err != nil {
		return nil, err
	}
	return d.contact(ctx, email, id)
}

func (d *BrevoDriver) GetMember(ctx context.Context, email, listName string) (*Member, error) {
	id, err := d.listID(listName)
	if err != nil {
		return nil, err
	}
	member, err := d.contact(ctx, email, id)
	if missing(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !containsID(member.Data["listIds"], id) {
		return nil, nil
	}
	return member, nil
}

func (d *BrevoDriver) contact(ctx context.Context, email string, listID int64) (*Member, error) {
	data, err := d.request(ctx, "GET", "contacts/{email}", nil, "email", email)
	if err != nil {
		return nil, err
	}
	blocked, _ := data["emailBlacklisted"].(bool)
	return &Member{Data: data, Subscribed: containsID(data["listIds"], listID) && !blocked && !containsID(data["listUnsubscribed"], listID)}, nil
}

func (d *BrevoDriver) Unsubscribe(ctx context.Context, email, listName string) (*Member, error) {
	id, err := d.listID(listName)
	if err != nil {
		return nil, err
	}
	data, err := d.request(ctx, "POST", "contacts/lists/{list}/contacts/remove", map[string]any{"emails": []string{email}}, "list", strconv.FormatInt(id, 10))
	if err != nil {
		return nil, err
	}
	contacts, _ := data["contacts"].(map[string]any)
	failed, _ := contacts["failure"].([]any)
	if len(failed) > 0 {
		return nil, fmt.Errorf("newsletter: could not remove contact from Brevo list %d", id)
	}
	return d.contact(ctx, email, id)
}

func (d *BrevoDriver) Delete(ctx context.Context, email, _ string) error {
	_, err := d.request(ctx, "DELETE", "contacts/{email}", nil, "email", email)
	return err
}

func (d *BrevoDriver) listID(name string) (int64, error) {
	list, err := d.config.FindList(name)
	if err != nil {
		return 0, err
	}
	id, err := strconv.ParseInt(list.ID, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("newsletter: Brevo list id must be a positive integer")
	}
	return id, nil
}

func containsID(value any, id int64) bool {
	items, _ := value.([]any)
	for _, item := range items {
		if number, ok := item.(float64); ok && number == float64(id) {
			return true
		}
	}
	return false
}

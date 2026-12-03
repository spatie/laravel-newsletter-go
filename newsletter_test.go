package newsletter_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/spatie/laravel-newsletter-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

const email = "User+tag/#?%@example.com"

func newApp(t testing.TB, pkg laravel.Package, options ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{Bare: func(router *routing.Router, _ *config.Config) {
			router.Post("/subscribe", func(r *web.Request) *web.Response {
				member, err := newsletter.Subscribe(r, email)
				if err != nil {
					return web.Fail(err)
				}
				return web.JSON(member)
			})
		}},
	}, options...)
}

func providerApp(t testing.TB, provider string) *laraveltest.Client {
	t.Helper()
	return newApp(t, newsletter.New(func(c *newsletter.Config) {
		c.Provider = provider
		c.APIKey = "secret-us7"
		c.Endpoint = "https://newsletter.test/api"
		c.DefaultList = "subscribers"
		c.Lists = map[string]newsletter.List{"subscribers": {ID: "42"}, "customers": {ID: "73"}}
	}))
}

func TestSubscriptionsMapProviderPayloadsAndAuthentication(t *testing.T) {
	for _, provider := range []string{"mailcoach", "mailchimp", "mailerlite", "brevo"} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			app := providerApp(t, provider)
			response := map[string]any{"email_address": email, "status": "subscribed", "listIds": []int{73}}
			if provider == "mailcoach" {
				response = map[string]any{"data": map[string]any{"email": email, "subscribed_at": "2026-01-01", "uuid": "subscriber-uuid"}}
			}
			if provider == "mailerlite" {
				response = map[string]any{"data": map[string]any{"email": email, "status": "active"}}
			}
			fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.JSON(response)).PreventStrayRequests()
			properties := map[string]any{"name": "Jane", "vip": false}
			options := map[string]any{"extra": "value", "email": "override@example.com", "status": "subscribed"}
			member, err := newsletter.SubscribeOrUpdate(app.Context(), email, newsletter.Subscription{List: "customers", Properties: properties, Options: options})
			if err != nil || member == nil || !member.Subscribed {
				t.Fatalf("member=%+v, error=%v", member, err)
			}
			requests := fake.Sent()
			first := requests[0]
			body := first.Data()
			switch provider {
			case "mailcoach":
				if first.Method != "POST" || !strings.HasSuffix(first.URL, "/email-lists/73/subscribers") || body["email"] != email || body["email_list_uuid"] != "73" || body["vip"] != false {
					t.Fatalf("request=%+v body=%v", first, body)
				}
				if _, ok := body["extra"]; ok {
					t.Fatal("Mailcoach should ignore options")
				}
			case "mailchimp":
				if first.Method != "PUT" || body["email_address"] != email || !reflect.DeepEqual(body["merge_fields"], properties) || body["extra"] != "value" {
					t.Fatalf("body=%v", body)
				}
				if !first.HasHeader("Authorization", "Basic bmV3c2xldHRlcjpzZWNyZXQtdXM3") {
					t.Fatalf("wrong Basic authorization")
				}
			case "mailerlite":
				if first.Method != "POST" || body["email"] != "override@example.com" || !reflect.DeepEqual(body["fields"], properties) || !reflect.DeepEqual(body["groups"], []any{"73"}) {
					t.Fatalf("body=%v", body)
				}
			case "brevo":
				if body["email"] != email || body["updateEnabled"] != true || !reflect.DeepEqual(body["attributes"], properties) || !reflect.DeepEqual(body["listIds"], []any{float64(73)}) {
					t.Fatalf("body=%v", body)
				}
				if !first.HasHeader("api-key", "secret-us7") {
					t.Fatal("missing API key")
				}
				fake.AssertSentCount(2)
			}
			if provider == "mailcoach" || provider == "mailerlite" {
				if !first.HasHeader("Authorization", "Bearer secret-us7") {
					t.Fatal("missing bearer token")
				}
			}
			if properties["email"] != nil || options["email"] != "override@example.com" {
				t.Fatal("caller inputs mutated")
			}
		})
	}
}

func TestMailchimpHashPendingPaginationAndMutations(t *testing.T) {
	app := providerApp(t, "mailchimp")
	fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.JSON(map[string]any{"email_address": "Foo@Example.COM", "status": "pending", "members": []any{}, "total_items": 0})).PreventStrayRequests()
	driver := newsletter.From(app.Context()).Driver.(*newsletter.MailchimpDriver)
	member, err := driver.SubscribePending(app.Context(), "Foo@Example.COM", newsletter.Subscription{Options: map[string]any{"status": "subscribed"}})
	if err != nil || member == nil || member.Subscribed {
		t.Fatalf("pending member=%v error=%v", member, err)
	}
	if fake.Sent()[0].Data()["status"] != "pending" {
		t.Fatal("pending option not authoritative")
	}
	if _, err := driver.GetMember(app.Context(), "Foo@Example.COM", "customers"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(fake.Sent()[1].URL, "/lists/73/members/b48def645758b95537d4424c84d1a9ff") {
		t.Fatalf("wrong lowercase email hash: %s", fake.Sent()[1].URL)
	}
	result, err := driver.GetMembers(app.Context(), "customers", url.Values{"count": {"17"}, "offset": {"5"}})
	if err != nil || result["total_items"] != float64(0) {
		t.Fatalf("result=%v error=%v", result, err)
	}
	parsed, _ := url.Parse(fake.Sent()[2].URL)
	if parsed.Query().Get("count") != "17" || parsed.Query().Get("offset") != "5" {
		t.Fatal(parsed)
	}
	if _, err := driver.Unsubscribe(app.Context(), email, ""); err != nil {
		t.Fatal(err)
	}
	if err := driver.Delete(app.Context(), email, ""); err != nil {
		t.Fatal(err)
	}
	if fake.Sent()[3].Method != "PATCH" || fake.Sent()[3].Data()["status"] != "unsubscribed" || fake.Sent()[4].Method != "DELETE" {
		t.Fatal("wrong mutation")
	}
}

func TestMailcoachUpdatesExistingMemberAndDoesNotHideServerErrors(t *testing.T) {
	for _, status := range []int{422, 409, 401, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			app := providerApp(t, "mailcoach")
			original := map[string]any{"uuid": "uuid/+", "email": email, "first_name": "Old", "last_name": "Kept"}
			updated := map[string]any{"uuid": "uuid/+", "email": email, "first_name": "New", "last_name": "Kept"}
			fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.NewSequence(
				httpclienttest.Status(status),
				httpclienttest.JSON(map[string]any{"data": []any{original}}),
				httpclienttest.JSON(map[string]any{"data": updated}),
			)).PreventStrayRequests()
			member, err := newsletter.SubscribeOrUpdate(app.Context(), email, newsletter.Subscription{Properties: map[string]any{"first_name": "New"}})
			if status == 401 || status == 500 {
				if err == nil {
					t.Fatal("expected error")
				}
				fake.AssertSentCount(1)
				return
			}
			if err != nil || member.Data["first_name"] != "New" || member.Data["last_name"] != "Kept" {
				t.Fatalf("member=%v error=%v", member, err)
			}
			requests := fake.Sent()
			lookup, _ := url.Parse(requests[1].URL)
			if lookup.Query().Get("filter[email]") != email {
				t.Fatal(lookup)
			}
			if requests[2].Method != "PATCH" || !strings.HasSuffix(requests[2].URL, "/subscribers/uuid%2F%2B") || requests[2].Data()["first_name"] != "New" {
				t.Fatalf("request=%+v", requests[2])
			}
		})
	}
}

func TestMailerLiteUnsubscribeScopeAndDelete(t *testing.T) {
	for _, list := range []string{"", "customers", "delete"} {
		t.Run(list, func(t *testing.T) {
			app := providerApp(t, "mailerlite")
			member := map[string]any{"data": map[string]any{"id": "subscriber/7", "status": "active", "groups": []any{map[string]any{"id": "42"}, map[string]any{"id": "73"}}}}
			fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.JSON(member)).PreventStrayRequests()
			service := newsletter.From(app.Context())
			if list == "delete" {
				if err := service.Delete(app.Context(), email, "customers"); err != nil {
					t.Fatal(err)
				}
			} else if _, err := service.Unsubscribe(app.Context(), email, list); err != nil {
				t.Fatal(err)
			}
			request := fake.Sent()[1]
			if list == "" {
				if request.Method != "POST" || request.Data()["status"] != "unsubscribed" {
					t.Fatalf("request=%+v", request)
				}
				return
			}
			path := "/groups/73/subscribers/subscriber%2F7"
			if list == "delete" {
				path = "/subscribers/subscriber%2F7"
			}
			if request.Method != "DELETE" || !strings.HasSuffix(request.URL, path) {
				t.Fatalf("request=%+v", request)
			}
		})
	}
}

func TestBrevoMembershipPermissionsAndUnsubscribe(t *testing.T) {
	for _, test := range []struct {
		name                       string
		lists, unsubscribed        []int
		blocked, found, subscribed bool
	}{
		{"selected", []int{42, 73}, []int{42}, false, true, true},
		{"other list", []int{42}, nil, false, false, false},
		{"list unsubscribed", []int{73}, []int{73}, false, true, false},
		{"blocklisted", []int{73}, nil, true, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := providerApp(t, "brevo")
			data := map[string]any{"email": email, "listIds": test.lists, "listUnsubscribed": test.unsubscribed, "emailBlacklisted": test.blocked}
			fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.JSON(data)).PreventStrayRequests()
			service := newsletter.From(app.Context())
			found, err := service.HasMember(app.Context(), email, "customers")
			if err != nil || found != test.found {
				t.Fatalf("found=%v error=%v", found, err)
			}
			subscribed, err := service.IsSubscribed(app.Context(), email, "customers")
			if err != nil || subscribed != test.subscribed {
				t.Fatalf("subscribed=%v error=%v", subscribed, err)
			}
			if !strings.HasSuffix(fake.Sent()[0].URL, "/contacts/User%2Btag%2F%23%3F%25%40example.com") {
				t.Fatal(fake.Sent()[0].URL)
			}
		})
	}
	for _, failure := range []bool{false, true} {
		app := providerApp(t, "brevo")
		failed := []string{}
		if failure {
			failed = []string{email}
		}
		fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.NewSequence(
			httpclienttest.JSON(map[string]any{"contacts": map[string]any{"failure": failed}}),
			httpclienttest.JSON(map[string]any{"email": email, "listIds": []int{42}}),
		)).PreventStrayRequests()
		member, err := newsletter.From(app.Context()).Unsubscribe(app.Context(), email, "customers")
		if failure {
			if err == nil {
				t.Fatal("per-contact failure ignored")
			}
			fake.AssertSentCount(1)
		} else if err != nil || member.Subscribed {
			t.Fatalf("member=%v error=%v", member, err)
		}
		request := fake.Sent()[0]
		if request.Method != "POST" || !strings.HasSuffix(request.URL, "/contacts/lists/73/contacts/remove") || !reflect.DeepEqual(request.Data(), map[string]any{"emails": []any{email}}) {
			t.Fatalf("request=%+v", request)
		}
	}
}

func TestFailuresMissingMembersAndCancellation(t *testing.T) {
	for _, provider := range []string{"mailcoach", "mailchimp", "mailerlite", "brevo"} {
		t.Run(provider, func(t *testing.T) {
			app := providerApp(t, provider)
			fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.NewSequence(
				httpclienttest.Status(429), httpclienttest.Text("not JSON"), httpclienttest.FailedConnection(),
				httpclienttest.Status(404),
			)).PreventStrayRequests()
			service := newsletter.From(app.Context())
			_, err := service.Subscribe(app.Context(), email, newsletter.Subscription{})
			var status *httpclient.StatusError
			if !errors.As(err, &status) || status.Response.Status != 429 {
				t.Fatalf("error=%v", err)
			}
			if _, err := service.Subscribe(app.Context(), email, newsletter.Subscription{}); err == nil {
				t.Fatal("expected JSON error")
			}
			if _, err := service.Subscribe(app.Context(), email, newsletter.Subscription{}); err == nil {
				t.Fatal("expected connection error")
			}
			member, err := service.GetMember(app.Context(), email, "")
			if provider != "mailcoach" && (member != nil || err != nil) {
				t.Fatalf("missing member=%v error=%v", member, err)
			}
			fake.AssertSentCount(4)
			ctx, cancel := context.WithCancel(app.Context())
			cancel()
			_, err = service.Subscribe(ctx, email, newsletter.Subscription{})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation=%v", err)
			}
		})
	}
}

func TestInvalidListsDoNotSendRequests(t *testing.T) {
	for _, provider := range []string{"mailcoach", "mailchimp", "mailerlite", "brevo"} {
		app := providerApp(t, provider)
		fake := httpclienttest.New(app).PreventStrayRequests()
		if _, err := newsletter.From(app.Context()).Subscribe(app.Context(), email, newsletter.Subscription{List: "missing"}); err == nil {
			t.Fatal("unknown list accepted")
		}
		fake.AssertNothingSent()
	}
	for _, id := range []string{"", "0", "-3", "42abc"} {
		app := newApp(t, newsletter.New(func(c *newsletter.Config) { c.Provider = "brevo"; c.Lists["subscribers"] = newsletter.List{ID: id} }))
		fake := httpclienttest.New(app).PreventStrayRequests()
		if _, err := newsletter.Subscribe(app.Context(), email); err == nil {
			t.Fatalf("invalid id %q accepted", id)
		}
		fake.AssertNothingSent()
	}
}

type customDriver struct {
	newsletter.NullDriver
	label string
}

func (d customDriver) Subscribe(_ context.Context, address string, input newsletter.Subscription) (*newsletter.Member, error) {
	return &newsletter.Member{Data: map[string]any{"email": address, "label": d.label}}, nil
}

func TestCustomFactoryReceivesFinalConfigurationThroughHostRoute(t *testing.T) {
	pkg := newsletter.New(func(c *newsletter.Config) {
		c.APIKey = "application"
		c.Lists["subscribers"] = newsletter.List{ID: "42", Properties: map[string]any{"custom": true}}
		c.Factory = func(cfg newsletter.Config) (newsletter.Driver, error) {
			list, err := cfg.FindList("")
			if err != nil {
				return nil, err
			}
			return customDriver{label: cfg.APIKey + list.ID + fmt.Sprint(list.Properties["custom"])}, nil
		}
	})
	for range 2 {
		app := newApp(t, pkg, laraveltest.Env(map[string]string{"NEWSLETTER_API_KEY": "environment"}))
		fake := httpclienttest.New(app).PreventStrayRequests()
		app.Post("/subscribe", nil).AssertOK().AssertSee("application42true")
		fake.AssertNothingSent()
	}
	app := newApp(t, newsletter.New(func(c *newsletter.Config) { c.Driver = customDriver{label: "injected"} }))
	app.Post("/subscribe", nil).AssertOK().AssertSee("injected")
}

func TestEnvironmentDefaultsAPIConfigurationAndParallelCalls(t *testing.T) {
	app := newApp(t, newsletter.New(func(c *newsletter.Config) {
		c.API = func(api *httpclient.Client) *httpclient.Client { return api.Header("X-Custom", "configured") }
	}), laraveltest.Env(map[string]string{"NEWSLETTER_DRIVER": "mailchimp", "NEWSLETTER_API_KEY": "key-us9", "NEWSLETTER_LIST_ID": "env-list"}))
	fake := httpclienttest.New(app).Respond("us9.api.mailchimp.com/3.0/lists/env-list/members", httpclienttest.JSON(map[string]any{"email_address": email, "status": "subscribed"})).PreventStrayRequests()
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			member, err := newsletter.Subscribe(app.Context(), email)
			if err != nil || member == nil || !member.Subscribed {
				t.Errorf("member=%v error=%v", member, err)
			}
		})
	}
	workers.Wait()
	fake.AssertSentCount(8)
	fake.AssertSent(func(request *httpclienttest.Request) bool {
		return request.Method == http.MethodPost && request.HasHeader("X-Custom", "configured")
	})
	if newsletter.GetAPI(app.Context()) == nil {
		t.Fatal("missing underlying API")
	}
}

func TestOneCallOperationsUseTheDefaultOrNamedList(t *testing.T) {
	for _, list := range [][]string{nil, {"customers"}} {
		app := providerApp(t, "mailchimp")
		ctx := app.Context()
		fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.NewSequence(
			httpclienttest.JSON(map[string]any{"email_address": email, "status": "subscribed"}),
			httpclienttest.JSON(map[string]any{"email_address": email, "status": "unsubscribed"}),
			httpclienttest.JSON(map[string]any{"email_address": email, "status": "unsubscribed"}),
			httpclienttest.JSON(map[string]any{"email_address": email, "status": "unsubscribed"}),
			httpclienttest.JSON(map[string]any{"email_address": email, "status": "unsubscribed"}),
			httpclienttest.Status(204),
		)).PreventStrayRequests()
		var subscription []newsletter.Subscription
		listID := "42"
		if len(list) != 0 {
			subscription = []newsletter.Subscription{{List: list[0]}}
			listID = "73"
		}
		member, err := newsletter.SubscribeOrUpdate(ctx, email, subscription...)
		if err != nil || member == nil || !member.Subscribed || member.Data["email_address"] != email {
			t.Fatalf("subscribe member=%v error=%v", member, err)
		}
		member, err = newsletter.Unsubscribe(ctx, email, list...)
		if err != nil || member == nil || member.Subscribed {
			t.Fatalf("unsubscribe member=%v error=%v", member, err)
		}
		member, err = newsletter.GetMember(ctx, email, list...)
		if err != nil || member == nil || member.Data["email_address"] != email {
			t.Fatalf("get member=%v error=%v", member, err)
		}
		found, err := newsletter.HasMember(ctx, email, list...)
		if err != nil || !found {
			t.Fatalf("found=%v error=%v", found, err)
		}
		subscribed, err := newsletter.IsSubscribed(ctx, email, list...)
		if err != nil || subscribed {
			t.Fatalf("subscribed=%v error=%v", subscribed, err)
		}
		if err := newsletter.Delete(ctx, email, list...); err != nil {
			t.Fatal(err)
		}
		fake.AssertSentCount(6)
		for index, method := range []string{"PUT", "PATCH", "GET", "GET", "GET", "DELETE"} {
			request := fake.Sent()[index]
			if request.Method != method || !strings.Contains(request.URL, "/lists/"+listID+"/members/") {
				t.Fatalf("request=%+v", request)
			}
		}
	}
}

func TestOneCallOperationsRejectExtraArgumentsAndReturnAPIErrors(t *testing.T) {
	app := providerApp(t, "mailchimp")
	ctx := app.Context()
	fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.Status(503)).PreventStrayRequests()
	for _, list := range [][]string{{"subscribers", "customers"}, nil} {
		var subscription []newsletter.Subscription
		if len(list) != 0 {
			subscription = []newsletter.Subscription{{}, {}}
		}
		_, subscribeErr := newsletter.Subscribe(ctx, email, subscription...)
		_, updateErr := newsletter.SubscribeOrUpdate(ctx, email, subscription...)
		_, unsubscribeErr := newsletter.Unsubscribe(ctx, email, list...)
		_, memberErr := newsletter.GetMember(ctx, email, list...)
		_, hasErr := newsletter.HasMember(ctx, email, list...)
		_, subscribedErr := newsletter.IsSubscribed(ctx, email, list...)
		deleteErr := newsletter.Delete(ctx, email, list...)
		for _, err := range []error{subscribeErr, updateErr, unsubscribeErr, memberErr, hasErr, subscribedErr, deleteErr} {
			if err == nil {
				t.Fatal("expected error")
			}
			if len(list) == 0 {
				var status *httpclient.StatusError
				if !errors.As(err, &status) || status.Response.Status != 503 {
					t.Fatalf("API error lost: %v", err)
				}
			}
		}
		if len(list) != 0 {
			fake.AssertNothingSent()
		}
	}
	fake.AssertSentCount(7)
}

func TestNullAndLogDriversSendNothing(t *testing.T) {
	for _, provider := range []string{"null", "log", ""} {
		app := providerApp(t, provider)
		fake := httpclienttest.New(app).PreventStrayRequests()
		service := newsletter.From(app.Context())
		if _, err := newsletter.Subscribe(app.Context(), email); err != nil {
			t.Fatal(err)
		}
		if _, err := service.SubscribeOrUpdate(app.Context(), email, newsletter.Subscription{}); err != nil {
			t.Fatal(err)
		}
		if _, err := service.Unsubscribe(app.Context(), email, ""); err != nil {
			t.Fatal(err)
		}
		if err := service.Delete(app.Context(), email, ""); err != nil {
			t.Fatal(err)
		}
		if found, err := service.HasMember(app.Context(), email, ""); found || err != nil {
			t.Fatal(found, err)
		}
		fake.AssertNothingSent()
	}
}

func TestMailcoachUnsubscribeDeleteAndMissingMember(t *testing.T) {
	for _, action := range []string{"unsubscribe", "delete", "missing"} {
		t.Run(action, func(t *testing.T) {
			app := providerApp(t, "mailcoach")
			data := []any{map[string]any{"uuid": "subscriber-uuid", "subscribed_at": "2026-01-01"}}
			if action == "missing" {
				data = []any{}
			}
			fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.NewSequence(
				httpclienttest.JSON(map[string]any{"data": data}),
				httpclienttest.Status(204),
				httpclienttest.JSON(map[string]any{"data": []any{map[string]any{"uuid": "subscriber-uuid", "subscribed_at": nil}}}),
			)).PreventStrayRequests()
			service := newsletter.From(app.Context())
			if action == "delete" {
				if err := service.Delete(app.Context(), email, "customers"); err != nil {
					t.Fatal(err)
				}
				if fake.Sent()[1].Method != "DELETE" || !strings.HasSuffix(fake.Sent()[1].URL, "/subscribers/subscriber-uuid") {
					t.Fatal(fake.Sent()[1])
				}
				return
			}
			member, err := service.Unsubscribe(app.Context(), email, "customers")
			if err != nil {
				t.Fatal(err)
			}
			if action == "missing" {
				if member != nil {
					t.Fatal(member)
				}
				fake.AssertSentCount(1)
				return
			}
			if member == nil || member.Subscribed || !strings.HasSuffix(fake.Sent()[1].URL, "/subscribers/subscriber-uuid/unsubscribe") {
				t.Fatal(member)
			}
			fake.AssertSentCount(3)
		})
	}
}

func TestBrevoOptionsCannotOverrideExplicitArgumentsAndFollowUpErrorsSurface(t *testing.T) {
	for _, followUp := range []int{200, 404, 500} {
		app := providerApp(t, "brevo")
		fake := httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.NewSequence(
			httpclienttest.Status(204),
			httpclienttest.JSON(map[string]any{"email": email, "listIds": []int{42}}).WithStatus(followUp),
			httpclienttest.Status(204),
		)).PreventStrayRequests()
		service := newsletter.From(app.Context())
		member, err := service.Subscribe(app.Context(), email, newsletter.Subscription{Options: map[string]any{
			"email": "wrong", "attributes": "wrong", "listIds": []int{99}, "updateEnabled": true, "smsBlacklisted": true,
		}})
		if followUp == 200 {
			if err != nil || member == nil {
				t.Fatalf("member=%v error=%v", member, err)
			}
		} else if err == nil {
			t.Fatalf("follow-up %d did not fail", followUp)
		}
		body := fake.Sent()[0].Data()
		if body["email"] != email || body["updateEnabled"] != false || body["smsBlacklisted"] != true || !reflect.DeepEqual(body["attributes"], map[string]any{}) || !reflect.DeepEqual(body["listIds"], []any{float64(42)}) {
			t.Fatal(body)
		}
		if err := service.Delete(app.Context(), email, "unknown list ignored by Brevo"); err != nil {
			t.Fatal(err)
		}
		if fake.Sent()[2].Method != "DELETE" || !strings.Contains(fake.Sent()[2].URL, "/contacts/User%2Btag%2F") {
			t.Fatal(fake.Sent()[2])
		}
	}
}

func TestMembershipDistinguishesInactiveWrongListAndMissingMembers(t *testing.T) {
	for _, provider := range []string{"mailchimp", "mailerlite", "mailcoach"} {
		app := providerApp(t, provider)
		var data map[string]any
		switch provider {
		case "mailchimp":
			data = map[string]any{"email_address": email, "status": "unsubscribed"}
		case "mailerlite":
			data = map[string]any{"data": map[string]any{"groups": []any{map[string]any{"id": "73"}}, "status": "unsubscribed"}}
		case "mailcoach":
			data = map[string]any{"data": []any{map[string]any{"email": email, "subscribed_at": nil}}}
		}
		httpclienttest.New(app).Respond("newsletter.test/*", httpclienttest.JSON(data)).PreventStrayRequests()
		service := newsletter.From(app.Context())
		found, err := service.HasMember(app.Context(), email, "customers")
		if err != nil || !found {
			t.Fatalf("%s found=%v error=%v", provider, found, err)
		}
		subscribed, err := service.IsSubscribed(app.Context(), email, "customers")
		if err != nil || subscribed {
			t.Fatalf("%s subscribed=%v error=%v", provider, subscribed, err)
		}
		if provider == "mailerlite" {
			member, err := service.GetMember(app.Context(), email, "")
			if err != nil || member != nil {
				t.Fatalf("wrong group member=%v error=%v", member, err)
			}
		}
	}
}

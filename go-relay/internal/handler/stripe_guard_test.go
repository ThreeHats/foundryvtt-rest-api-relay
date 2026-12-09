package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/stripe/stripe-go/v78"
)

// stripeAPIError is an error as stripe-go gives it for an HTTP status.
func stripeAPIError(status int) error {
	return &stripe.Error{HTTPStatusCode: status, Msg: fmt.Sprintf("status %d", status)}
}

// stripeFaultAlerts returns the configuration fault alerts since a time.
func stripeFaultAlerts(since time.Time) []alerts.Event {
	var events []alerts.Event
	for _, e := range alerts.RecentEvents() {
		if e.Type == alerts.TypeStripeConfigFault && !e.Timestamp.Before(since) {
			events = append(events, e)
		}
	}
	return events
}

// withLivemode sets the livemode field of an event.
func withLivemode(event []byte, live bool) []byte {
	return bytes.Replace(event, []byte(`"object":"event",`), []byte(fmt.Sprintf(`"object":"event","livemode":%t,`, live)), 1)
}

func (f *stripeFixture) useKey(key string) {
	f.router = newWebhookRouter(f.db, &config.Config{StripeSecretKey: key, StripeWebhookSecret: stripeTestSecret}, f.stripe.fetch, f.stripe.list)
}

// Review 2, H1. A key of the other mode gets 404 for each subscription. The
// relay must not read that as "cancelled".
func TestStripeEventOfTheOtherModeChangesNothing(t *testing.T) {
	cases := []struct {
		key       string
		eventLive bool
	}{
		{"sk_test_abc", true},
		{"rk_test_abc", true},
		{"sk_live_abc", false},
		{"rk_live_abc", false},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s_live_%t", tc.key, tc.eventLive), func(t *testing.T) {
			forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
				sub := stripeTestName("sub")
				f.useKey(tc.key)

				// The account is active by an event of the correct mode.
				f.stripeHas(sub, "active")
				f.mustDeliver(withLivemode(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"), !tc.eventLive))
				f.wantSubscription("active", sub)

				// With the wrong key, Stripe has no such subscription.
				delete(f.stripe.subs, sub)
				calls := f.stripe.calls
				since := time.Now()
				events := [][]byte{
					subscriptionEvent("customer.subscription.updated", 2000, f.cus, sub, "active"),
					subscriptionEvent("customer.subscription.deleted", 2000, f.cus, sub, "canceled"),
					invoiceEvent("invoice.paid", 2000, f.cus, sub),
					invoiceEvent("invoice.payment_failed", 2000, f.cus, sub),
				}
				for _, event := range events {
					if code := f.deliver(withLivemode(event, tc.eventLive)); code != http.StatusInternalServerError {
						t.Errorf("event of the other mode: status = %d, want 500", code)
					}
				}
				f.wantSubscription("active", sub)
				if f.stripe.calls != calls {
					t.Errorf("calls to Stripe = %d, want 0", f.stripe.calls-calls)
				}
				if n := len(stripeFaultAlerts(since)); n != len(events) {
					t.Errorf("fault alerts = %d, want %d", n, len(events))
				}
			})
		})
	}
}

// The relay cannot tell the mode of a key with a prefix that it does not
// know, thus it does not refuse the event.
func TestStripeKeyWithUnknownPrefixSkipsTheModeCheck(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.useKey("key_of_a_new_kind")
		f.stripeHas(sub, "active")
		f.mustDeliver(withLivemode(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"), true))
		f.wantSubscription("active", sub)
	})
}

func TestStripeKeyMode(t *testing.T) {
	cases := []struct {
		key         string
		live, known bool
	}{
		{"sk_live_x", true, true},
		{"rk_live_x", true, true},
		{"sk_test_x", false, true},
		{"rk_test_x", false, true},
		{"pk_live_x", false, false},
		{"", false, false},
	}
	for _, tc := range cases {
		live, known := stripeKeyMode(tc.key)
		if live != tc.live || known != tc.known {
			t.Errorf("stripeKeyMode(%q) = %t, %t, want %t, %t", tc.key, live, known, tc.live, tc.known)
		}
	}
}

// Review 2, H1. Stripe keeps a cancelled subscription. A 404 for an event
// that is not "deleted" is a fault of the key, and the account must keep its
// state. Stripe sends the event again after the 500.
func TestStripeMissingSubscriptionCancelsOnlyOnTheDeletedEvent(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))
		f.wantSubscription("active", sub)

		delete(f.stripe.subs, sub)
		since := time.Now()
		events := map[string][]byte{
			"customer.subscription.updated": subscriptionEvent("customer.subscription.updated", 2000, f.cus, sub, "active"),
			"customer.subscription.paused":  subscriptionEvent("customer.subscription.paused", 2000, f.cus, sub, "paused"),
			"invoice.paid":                  invoiceEvent("invoice.paid", 2000, f.cus, sub),
			"invoice.payment_succeeded":     invoiceEvent("invoice.payment_succeeded", 2000, f.cus, sub),
			"invoice.payment_failed":        invoiceEvent("invoice.payment_failed", 2000, f.cus, sub),
		}
		for name, event := range events {
			if code := f.deliver(event); code != http.StatusInternalServerError {
				t.Errorf("%s for a subscription that Stripe does not have: status = %d, want 500", name, code)
			}
		}
		f.wantSubscription("active", sub)
		if n := len(stripeFaultAlerts(since)); n != len(events) {
			t.Errorf("fault alerts = %d, want %d", n, len(events))
		}
		if n := f.alertCount(alerts.TypeSubscriptionCancelled); n != 0 {
			t.Errorf("cancel alerts = %d, want 0", n)
		}

		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 3000, f.cus, sub, "canceled"))
		f.wantSubscription("canceled", sub)
	})
}

// Review 2, M1. Handler 1 gets the state of the subscription and then
// stalls. Stripe changes the subscription, and handler 2 gets and writes the
// new state. Handler 1 then writes its old state. The row must end with the
// state that Stripe has.
func TestStripeOldFetchResultDoesNotStayInTheRow(t *testing.T) {
	cases := []struct {
		name, old, current, want string
	}{
		// A customer who paid must not stay incomplete.
		{"incomplete then active", "incomplete", "active", "active"},
		// "canceled" is final: no later event repairs an account that stays
		// active.
		{"active then canceled", "active", "canceled", "canceled"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
				sub := stripeTestName("sub")
				f.stripeHas(sub, tc.old)
				f.stripe.afterFetch = func(call int) {
					if call != 1 {
						return
					}
					f.stripeHas(sub, tc.current)
					f.mustDeliver(subscriptionEvent("customer.subscription.updated", 2000, f.cus, sub, tc.current))
					f.wantSubscription(tc.want, sub)
				}
				f.mustDeliver(subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, tc.old))
				f.wantSubscription(tc.want, sub)
			})
		})
	}
}

// Review 2, L1. The same race with one status and two period ends: the row
// must have the end that Stripe has.
func TestStripeOldPeriodEndDoesNotStayInTheRow(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		const oldEnd, newEnd = 1900000000, 1902592000
		f.stripe.subs[sub] = subscriptionSnapshot{ID: sub, Customer: f.cus, Status: "active", PeriodEnd: oldEnd}
		f.stripe.afterFetch = func(call int) {
			if call != 1 {
				return
			}
			f.stripe.subs[sub] = subscriptionSnapshot{ID: sub, Customer: f.cus, Status: "active", PeriodEnd: newEnd}
			f.mustDeliver(invoiceEvent("invoice.paid", 2000, f.cus, sub))
		}
		f.mustDeliver(invoiceEvent("invoice.paid", 1000, f.cus, sub))

		got := f.row()
		if got.SubscriptionEndsAt == nil || got.SubscriptionEndsAt.Time.Unix() != newEnd {
			t.Errorf("subscription end = %v, want %d", got.SubscriptionEndsAt, newEnd)
		}
	})
}

// A subscription that changes after each write gives 500 after three
// rounds, and Stripe sends the event again.
func TestStripeStateThatChangesAfterEachWriteGets500(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		f.stripe.afterFetch = func(call int) {
			if call%2 == 1 {
				f.stripeHas(sub, "past_due")
			} else {
				f.stripeHas(sub, "active")
			}
		}
		if code := f.deliver(subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active")); code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", code)
		}
		if f.stripe.calls != subscriptionSyncRounds {
			t.Errorf("calls to Stripe = %d, want %d", f.stripe.calls, subscriptionSyncRounds)
		}

		f.stripe.afterFetch = nil
		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active"))
		f.wantSubscription("active", sub)
	})
}

// Review 2, M2. The customer pays for two subscriptions. When the tracked
// one ends, the account must take the other one and keep its paid access.
func TestStripeEndOfTrackedSubscriptionTakesTheOtherPaidOne(t *testing.T) {
	cases := []struct {
		name string
		// otherStatus is the Stripe status of the second subscription.
		otherStatus string
		// end makes the tracked subscription end at Stripe.
		end       func(f *stripeFixture, tracked string)
		eventType string
		// wantOther tells if the account must take the second subscription.
		wantOther  bool
		wantStatus string
	}{
		{"canceled, other active", "active", func(f *stripeFixture, id string) { f.stripeHas(id, "canceled") }, "customer.subscription.deleted", true, "active"},
		{"canceled, other in trial", "trialing", func(f *stripeFixture, id string) { f.stripeHas(id, "canceled") }, "customer.subscription.deleted", true, "active"},
		{"missing at Stripe, other active", "active", func(f *stripeFixture, id string) { delete(f.stripe.subs, id) }, "customer.subscription.deleted", true, "active"},
		{"incomplete_expired, other active", "active", func(f *stripeFixture, id string) { f.stripeHas(id, "incomplete_expired") }, "customer.subscription.updated", true, "active"},
		{"canceled, other not paid", "past_due", func(f *stripeFixture, id string) { f.stripeHas(id, "canceled") }, "customer.subscription.deleted", false, "canceled"},
		{"canceled, other incomplete", "incomplete", func(f *stripeFixture, id string) { f.stripeHas(id, "canceled") }, "customer.subscription.deleted", false, "canceled"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
				tracked, other := stripeTestName("sub_a"), stripeTestName("sub_b")
				f.stripeHas(tracked, "active")
				f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, tracked, "active"))
				f.stripeHas(other, tc.otherStatus)
				f.mustDeliver(subscriptionEvent("customer.subscription.created", 2000, f.cus, other, tc.otherStatus))
				f.wantSubscription("active", tracked)

				tc.end(f, tracked)
				f.mustDeliver(subscriptionEvent(tc.eventType, 3000, f.cus, tracked, "canceled"))
				want := tracked
				if tc.wantOther {
					want = other
				}
				f.wantSubscription(tc.wantStatus, want)
				if tc.wantOther {
					if n := f.alertCount(alerts.TypeSubscriptionCancelled); n != 0 {
						t.Errorf("cancel alerts = %d, want 0", n)
					}
					if n := f.alertCount(alerts.TypeNewSubscription); n != 1 {
						t.Errorf("new subscription alerts = %d, want 1", n)
					}
				}
			})
		})
	}
}

// The subscription of a different customer must never come to the account.
func TestStripeEndOfTrackedSubscriptionIgnoresOtherCustomers(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		tracked, foreign := stripeTestName("sub_a"), stripeTestName("sub_foreign")
		f.stripeHas(tracked, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, tracked, "active"))
		f.stripe.subs[foreign] = subscriptionSnapshot{ID: foreign, Customer: stripeTestName("cus_other"), Status: "active"}

		f.stripeHas(tracked, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 2000, f.cus, tracked, "canceled"))
		f.wantSubscription("canceled", tracked)
	})
}

// When the list call fails, the relay does not know if the customer pays for
// a second subscription. It must not write "canceled".
func TestStripeListFailureAtEndOfTrackedSubscriptionGets500(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		tracked, other := stripeTestName("sub_a"), stripeTestName("sub_b")
		f.stripeHas(tracked, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, tracked, "active"))
		f.stripeHas(other, "active")
		f.stripeHas(tracked, "canceled")
		deleted := subscriptionEvent("customer.subscription.deleted", 2000, f.cus, tracked, "canceled")

		f.stripe.listErr = errors.New("stripe: timeout")
		if code := f.deliver(deleted); code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", code)
		}
		f.wantSubscription("active", tracked)

		f.stripe.listErr = nil
		f.mustDeliver(deleted)
		f.wantSubscription("active", other)
	})
}

func TestPickPaidSubscription(t *testing.T) {
	subs := []subscriptionSnapshot{
		{ID: "sub_ended", Status: "active"},
		{ID: "sub_due", Status: "past_due"},
		{ID: "sub_trial", Status: "trialing"},
		{ID: "sub_paid", Status: "active"},
	}
	if got := pickPaidSubscription(subs, "sub_ended"); got == nil || got.ID != "sub_paid" {
		t.Errorf("pick = %v, want sub_paid", got)
	}
	if got := pickPaidSubscription(subs[:3], "sub_ended"); got == nil || got.ID != "sub_trial" {
		t.Errorf("pick = %v, want sub_trial", got)
	}
	if got := pickPaidSubscription(subs[:2], "sub_ended"); got != nil {
		t.Errorf("pick = %v, want none", got)
	}
}

// fakeCheckout is the Stripe API of the checkout route. A customer that it
// does not hold does not exist at Stripe.
type fakeCheckout struct {
	// customers maps a customer ID to "deleted is true".
	customers map[string]bool
	getErr    error
	created   []string
	removed   []string
	sessions  []string
	// subs maps a customer ID to its subscriptions at Stripe.
	subs    map[string][]subscriptionSnapshot
	listErr error
	// duringNew runs in the call that makes customer number n, before the
	// call returns.
	duringNew func(n int)
}

func (c *fakeCheckout) api() checkoutAPI {
	return checkoutAPI{
		customerDeleted: func(_ context.Context, id string) (bool, error) {
			if c.getErr != nil {
				return false, c.getErr
			}
			deleted, ok := c.customers[id]
			if !ok {
				return false, &stripe.Error{HTTPStatusCode: http.StatusNotFound, Code: stripe.ErrorCodeResourceMissing}
			}
			return deleted, nil
		},
		newCustomer: func(_ context.Context, _ *model.User) (string, error) {
			n := len(c.created) + 1
			id := fmt.Sprintf("cus_new_%d_%s", n, stripeTestName("x"))
			c.created = append(c.created, id)
			c.customers[id] = false
			if c.duringNew != nil {
				c.duringNew(n)
			}
			return id, nil
		},
		deleteCustomer: func(_ context.Context, id string) error {
			c.removed = append(c.removed, id)
			delete(c.customers, id)
			return nil
		},
		newSession: func(_ context.Context, customerID string, _ int64) (string, error) {
			c.sessions = append(c.sessions, customerID)
			return "https://checkout.example/" + customerID, nil
		},
		listSubscriptions: func(_ context.Context, customerID string) ([]subscriptionSnapshot, error) {
			if c.listErr != nil {
				return nil, c.listErr
			}
			return c.subs[customerID], nil
		},
	}
}

type checkoutFixture struct {
	*stripeFixture
	checkout *fakeCheckout
	routes   chi.Router
}

func newCheckoutFixture(f *stripeFixture) *checkoutFixture {
	c := &checkoutFixture{stripeFixture: f, checkout: &fakeCheckout{customers: map[string]bool{}}}
	c.routes = newStripeRouter(f.db, &config.Config{StripeSecretKey: "sk_test_unused", StripeWebhookSecret: stripeTestSecret}, c.checkout.api())
	return c
}

// post sends a checkout request as the user that the auth step gave. That
// user can be an old read of the row.
func (c *checkoutFixture) post(cached *model.User) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/create-checkout-session", nil)
	ctx := context.WithValue(req.Context(), helpers.RequestContextKey, &helpers.RequestContext{User: cached, SubscriptionStatus: cached.GetSubscriptionStatus()})
	rec := httptest.NewRecorder()
	c.routes.ServeHTTP(rec, req.WithContext(ctx))
	return rec
}

func (c *checkoutFixture) setCustomer(id string) {
	c.t.Helper()
	c.setCustomerColumn(id)
}

// Review 2, M2. A checkout for an account that is active would make a second
// subscription. The status comes from the row, not from the auth cache.
func TestStripeCheckoutForActiveAccountGets409(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		c := newCheckoutFixture(f)
		c.checkout.customers[f.cus] = false
		cached := f.row()

		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))

		rec := c.post(cached)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "billing portal") {
			t.Errorf("body = %s, want the billing portal", rec.Body.String())
		}
		if len(c.checkout.sessions) != 0 || len(c.checkout.created) != 0 {
			t.Errorf("sessions = %d, new customers = %d, want 0 and 0", len(c.checkout.sessions), len(c.checkout.created))
		}

		// An account that is not active can start a checkout.
		f.stripeHas(sub, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 2000, f.cus, sub, "canceled"))
		if rec := c.post(cached); rec.Code != http.StatusOK {
			t.Errorf("status after the cancel = %d, want 200", rec.Code)
		}
	})
}

// The stored status can be different from Stripe: an admin set it to free, or
// the subscription is past_due. A checkout then would make a second
// subscription for the same customer.
func TestStripeCheckoutAsksStripeForASubscription(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		c := newCheckoutFixture(f)
		c.checkout.customers[f.cus] = false
		cached := f.row()
		if cached.GetSubscriptionStatus() == "active" {
			t.Fatalf("the test needs a row that is not active")
		}

		for _, status := range []string{"active", "trialing", "past_due"} {
			c.checkout.subs = map[string][]subscriptionSnapshot{f.cus: {{ID: "sub_live", Customer: f.cus, Status: status}}}
			rec := c.post(cached)
			if rec.Code != http.StatusConflict {
				t.Fatalf("Stripe status %s: status = %d, want 409", status, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), "billing portal") {
				t.Errorf("Stripe status %s: body = %s, want the billing portal", status, rec.Body.String())
			}
		}
		if len(c.checkout.sessions) != 0 {
			t.Fatalf("sessions = %d, want 0", len(c.checkout.sessions))
		}

		// No answer from Stripe is not "no subscription".
		c.checkout.listErr = errors.New("stripe: connection refused")
		if rec := c.post(cached); rec.Code != http.StatusBadGateway {
			t.Errorf("status when the list fails = %d, want 502", rec.Code)
		}
		if len(c.checkout.sessions) != 0 {
			t.Fatalf("sessions after the list fault = %d, want 0", len(c.checkout.sessions))
		}
		c.checkout.listErr = nil

		// A first payment that failed must not stop the next attempt.
		c.checkout.subs[f.cus] = []subscriptionSnapshot{{ID: "sub_try", Customer: f.cus, Status: "incomplete"}}
		if rec := c.post(cached); rec.Code != http.StatusOK {
			t.Errorf("status with an incomplete subscription = %d, want 200", rec.Code)
		}
	})
}

// Review 2, M3. An error that is not "no such customer" says nothing about
// the customer. A new customer would take the account away from one that can
// have a paid subscription.
func TestStripeCheckoutMakesNoCustomerWhenStripeDoesNotAnswer(t *testing.T) {
	faults := map[string]error{
		"timeout": context.DeadlineExceeded,
		"network": errors.New("stripe: connection refused"),
		"429":     stripeAPIError(http.StatusTooManyRequests),
		"500":     stripeAPIError(http.StatusInternalServerError),
		"503":     stripeAPIError(http.StatusServiceUnavailable),
		"403":     stripeAPIError(http.StatusForbidden),
	}
	for name, fault := range faults {
		t.Run(name, func(t *testing.T) {
			forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
				c := newCheckoutFixture(f)
				c.checkout.customers[f.cus] = false
				c.checkout.getErr = fault

				rec := c.post(f.row())
				if rec.Code != http.StatusBadGateway {
					t.Errorf("status = %d, want 502", rec.Code)
				}
				if len(c.checkout.created) != 0 || len(c.checkout.sessions) != 0 {
					t.Errorf("new customers = %d, sessions = %d, want 0 and 0", len(c.checkout.created), len(c.checkout.sessions))
				}
				if got := f.row().StripeCustomerID.String; got != f.cus {
					t.Errorf("customer = %q, want %q", got, f.cus)
				}
			})
		})
	}
}

func TestStripeCheckoutMakesCustomerOnlyWhenStripeHasNone(t *testing.T) {
	cases := []struct {
		name string
		// prepare sets the customer of the row and of Stripe.
		prepare func(c *checkoutFixture)
		wantNew bool
	}{
		{"customer exists", func(c *checkoutFixture) { c.checkout.customers[c.cus] = false }, false},
		{"Stripe has no such customer", func(c *checkoutFixture) {}, true},
		{"customer is deleted", func(c *checkoutFixture) { c.checkout.customers[c.cus] = true }, true},
		{"account has no customer", func(c *checkoutFixture) { c.setCustomer("") }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
				c := newCheckoutFixture(f)
				tc.prepare(c)

				rec := c.post(f.row())
				if rec.Code != http.StatusOK {
					t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
				}
				want := f.cus
				if tc.wantNew {
					if len(c.checkout.created) != 1 {
						t.Fatalf("new customers = %d, want 1", len(c.checkout.created))
					}
					want = c.checkout.created[0]
				} else if len(c.checkout.created) != 0 {
					t.Errorf("new customers = %d, want 0", len(c.checkout.created))
				}
				if got := f.row().StripeCustomerID.String; got != want {
					t.Errorf("customer of the row = %q, want %q", got, want)
				}
				if len(c.checkout.sessions) != 1 || c.checkout.sessions[0] != want {
					t.Errorf("sessions = %v, want one for %q", c.checkout.sessions, want)
				}
			})
		})
	}
}

// Review 2, M3. Two checkout requests at the same time, for an account with
// no customer. Both must use one customer, or a payment goes to a customer
// that no account has.
func TestStripeTwoCheckoutsAtOneTimeUseOneCustomer(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		c := newCheckoutFixture(f)
		c.setCustomer("")
		cached := f.row()

		var second *httptest.ResponseRecorder
		c.checkout.duringNew = func(n int) {
			if n == 1 {
				second = c.post(cached)
			}
		}
		first := c.post(cached)
		if first.Code != http.StatusOK || second == nil || second.Code != http.StatusOK {
			t.Fatalf("status = %d and %v, want 200 and 200", first.Code, second)
		}
		if len(c.checkout.created) != 2 {
			t.Fatalf("new customers = %d, want 2", len(c.checkout.created))
		}
		loser, winner := c.checkout.created[0], c.checkout.created[1]
		if got := f.row().StripeCustomerID.String; got != winner {
			t.Errorf("customer of the row = %q, want %q", got, winner)
		}
		if len(c.checkout.sessions) != 2 || c.checkout.sessions[0] != winner || c.checkout.sessions[1] != winner {
			t.Errorf("sessions = %v, want two for %q", c.checkout.sessions, winner)
		}
		if len(c.checkout.removed) != 1 || c.checkout.removed[0] != loser {
			t.Errorf("deleted customers = %v, want %q", c.checkout.removed, loser)
		}
	})
}

// The customer write applies only to the row that the caller read.
func TestStripeCustomerWriteNeedsTheOldCustomer(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		ctx := context.Background()
		store := f.db.UserStore()

		applied, err := store.SetStripeCustomerID(ctx, f.user.ID, "", "cus_wrong")
		if err != nil || applied {
			t.Fatalf("write with an old read: applied = %v, err = %v, want false", applied, err)
		}
		if got := f.row().StripeCustomerID.String; got != f.cus {
			t.Errorf("customer = %q, want %q", got, f.cus)
		}

		applied, err = store.SetStripeCustomerID(ctx, f.user.ID, f.cus, "cus_next")
		if err != nil || !applied {
			t.Fatalf("write with the current read: applied = %v, err = %v, want true", applied, err)
		}

		// A row with no customer has NULL, and the caller gives "".
		f.setCustomerColumn("")
		applied, err = store.SetStripeCustomerID(ctx, f.user.ID, "", "cus_first")
		if err != nil || !applied {
			t.Fatalf("write to a row with no customer: applied = %v, err = %v, want true", applied, err)
		}
		if got := f.row().StripeCustomerID.String; got != "cus_first" {
			t.Errorf("customer = %q, want cus_first", got)
		}
	})
}

// Review 2, M4. A key that cannot read subscriptions stops each billing
// update. The check at the start must tell the operator how to repair it.
func TestCheckStripeKey(t *testing.T) {
	cooldown := stripeFaultAlertCooldown
	stripeFaultAlertCooldown = 0
	t.Cleanup(func() { stripeFaultAlertCooldown = cooldown })

	cases := []struct {
		name       string
		err        error
		want       string
		wantAlerts int
	}{
		{"key can read", nil, stripeKeyOK, 0},
		{"no permission", stripeAPIError(http.StatusForbidden), stripeKeyFault, 1},
		{"key refused", stripeAPIError(http.StatusUnauthorized), stripeKeyFault, 1},
		{"network", errors.New("dial tcp: no route to host"), stripeKeyUnknown, 0},
		{"timeout", context.DeadlineExceeded, stripeKeyUnknown, 0},
		{"Stripe fault", stripeAPIError(http.StatusServiceUnavailable), stripeKeyUnknown, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			since := time.Now()
			got := checkStripeKey(context.Background(), func(context.Context) error { return tc.err })
			if got != tc.want {
				t.Errorf("result = %q, want %q", got, tc.want)
			}
			fired := stripeFaultAlerts(since)
			if len(fired) != tc.wantAlerts {
				t.Fatalf("fault alerts = %d, want %d", len(fired), tc.wantAlerts)
			}
			for _, e := range fired {
				if e.Severity != "critical" || !strings.Contains(e.Message, "Subscriptions: Read") {
					t.Errorf("alert = %q %q, want critical with the permission name", e.Severity, e.Message)
				}
			}
		})
	}
}

// The same key fault on a webhook event gives 500, changes nothing and fires
// the alert.
func TestStripeKeyFaultOnEventGets500AndAlert(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		f.stripe.err = stripeAPIError(http.StatusForbidden)
		since := time.Now()
		if code := f.deliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active")); code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", code)
		}
		f.wantStatus("free")
		if n := len(stripeFaultAlerts(since)); n != 1 {
			t.Errorf("fault alerts = %d, want 1", n)
		}
	})
}

// One kind of fault fires one alert in the cooldown, and logs each time.
func TestStripeFaultAlertHasACooldown(t *testing.T) {
	cooldown := stripeFaultAlertCooldown
	stripeFaultAlertCooldown = time.Hour
	t.Cleanup(func() { stripeFaultAlertCooldown = cooldown })

	kind := stripeTestName("kind")
	since := time.Now()
	for i := 0; i < 3; i++ {
		reportStripeFault(kind, "test fault", map[string]any{"n": i})
	}
	if n := len(stripeFaultAlerts(since)); n != 1 {
		t.Errorf("fault alerts = %d, want 1", n)
	}
}

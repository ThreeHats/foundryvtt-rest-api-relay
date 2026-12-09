package handler

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/stripe/stripe-go/v78"
)

// Review 2, L3. A handler reads the row, then a Stripe event writes the
// subscription, then the handler writes the full row from its old read, for
// example after a password hash. The subscription and the customer must stay.
func TestUpdateDoesNotWriteBackOldSubscriptionState(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		ctx := context.Background()
		store := f.db.UserStore()
		sub := stripeTestName("sub")

		stale := f.row()

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))
		newCustomer := stripeTestName("cus_new")
		if applied, err := store.SetStripeCustomerID(ctx, stale.ID, f.cus, newCustomer); err != nil || !applied {
			t.Fatalf("SetStripeCustomerID: applied = %v, err = %v", applied, err)
		}

		stale.Password = "new-hash"
		if err := store.Update(ctx, stale); err != nil {
			t.Fatalf("update from the old read: %v", err)
		}

		got := f.row()
		if got.Password != "new-hash" {
			t.Errorf("password = %q, want new-hash: the update did not write its own column", got.Password)
		}
		f.wantSubscription("active", sub)
		if got.SubscriptionEndsAt == nil || got.SubscriptionEndsAt.Time.Unix() != 1900000000 {
			t.Errorf("subscription end = %v, want 1900000000", got.SubscriptionEndsAt)
		}
		if got.StripeCustomerID.String != newCustomer {
			t.Errorf("customer = %q, want %q", got.StripeCustomerID.String, newCustomer)
		}
	})
}

// patchUser sends a PATCH to the admin user route.
func patchUser(t *testing.T, f *stripeFixture, body string) {
	t.Helper()
	router := AdminUsersRouter(f.db, &config.Config{}, nil)
	req := httptest.NewRequest(http.MethodPatch, "/"+strconv.FormatInt(f.user.ID, 10), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH %s: status = %d, body %s", body, rec.Code, rec.Body.String())
	}
}

// The admin panel writes the status with its own statement. The subscription
// ID, the period end and the customer of the row stay.
func TestAdminStatusChangeKeepsTheOtherSubscriptionColumns(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "past_due")
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "past_due"))

		patchUser(t, f, `{"subscriptionStatus":"active"}`)
		f.wantSubscription("active", sub)
		got := f.row()
		if got.StripeCustomerID.String != f.cus {
			t.Errorf("customer = %q, want %q", got.StripeCustomerID.String, f.cus)
		}
		if got.SubscriptionEndsAt == nil || got.SubscriptionEndsAt.Time.Unix() != 1900000000 {
			t.Errorf("subscription end = %v, want 1900000000", got.SubscriptionEndsAt)
		}

		// A change of a different field does not write the status.
		patchUser(t, f, `{"maxHeadlessSessions":2}`)
		f.wantSubscription("active", sub)
		if got := f.row(); !got.MaxHeadlessSessions.Valid || got.MaxHeadlessSessions.Int64 != 2 {
			t.Errorf("maxHeadlessSessions = %v, want 2", got.MaxHeadlessSessions)
		}
	})
}

// Review 2, L2. An operator set the account to active, and the account has
// no subscription. A checkout that the user does not complete, a failed
// first payment and the end of that subscription must not take the access
// away. A subscription that becomes active is the subscription of the
// account from then on.
func TestStripeAccountThatAnOperatorSetActiveKeepsActive(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		c := newCheckoutFixture(f)
		c.checkout.customers[f.cus] = false
		patchUser(t, f, `{"subscriptionStatus":"active"}`)
		f.wantSubscription("active", "")

		if rec := c.post(f.row()); rec.Code != http.StatusConflict {
			t.Errorf("checkout for the account: status = %d, want 409", rec.Code)
		}
		if len(c.checkout.sessions) != 0 {
			t.Errorf("checkout sessions = %d, want 0", len(c.checkout.sessions))
		}

		sub := stripeTestName("sub")
		steps := []struct {
			status string
			event  []byte
		}{
			{"incomplete", subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "incomplete")},
			{"incomplete", invoiceEvent("invoice.payment_failed", 1100, f.cus, sub)},
			{"past_due", subscriptionEvent("customer.subscription.updated", 1200, f.cus, sub, "past_due")},
			{"paused", subscriptionEvent("customer.subscription.paused", 1300, f.cus, sub, "paused")},
			{"incomplete_expired", subscriptionEvent("customer.subscription.updated", 1400, f.cus, sub, "incomplete_expired")},
			{"canceled", subscriptionEvent("customer.subscription.deleted", 1500, f.cus, sub, "canceled")},
		}
		for _, step := range steps {
			f.stripeHas(sub, step.status)
			f.mustDeliver(step.event)
			got := f.row()
			if got.SubscriptionStatus.String != "active" || got.SubscriptionID.Valid {
				t.Errorf("after a subscription with the status %s: subscription = %q %q, want active with no subscription ID",
					step.status, got.SubscriptionStatus.String, got.SubscriptionID.String)
			}
		}
		if n := f.alertCount(alerts.TypeSubscriptionCancelled) + f.alertCount(alerts.TypeStripePaymentFailed); n != 0 {
			t.Errorf("cancel and payment alerts = %d, want 0", n)
		}

		paid := stripeTestName("sub_paid")
		f.stripeHas(paid, "trialing")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 2000, f.cus, paid, "trialing"))
		f.wantSubscription("active", paid)

		// From here the account follows the subscription.
		f.stripeHas(paid, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 3000, f.cus, paid, "canceled"))
		f.wantSubscription("canceled", paid)
	})
}

// A "deleted" event names a subscription that Stripe does not have and that
// the account never tracked. The event says nothing about the account, thus
// the account keeps its state.
func TestStripeDeletedEventOfUnknownSubscriptionKeepsTheAccount(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		missing := stripeTestName("sub_missing")
		deleted := subscriptionEvent("customer.subscription.deleted", 1000, f.cus, missing, "canceled")

		f.mustDeliver(deleted)
		got := f.row()
		if got.SubscriptionStatus.String != "free" || got.SubscriptionID.Valid {
			t.Errorf("free account: subscription = %q %q, want free with no subscription ID",
				got.SubscriptionStatus.String, got.SubscriptionID.String)
		}

		// An account that tracks an ended subscription keeps that one.
		old := stripeTestName("sub_old")
		f.stripeHas(old, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 2000, f.cus, old, "canceled"))
		f.wantSubscription("canceled", old)
		cancelAlerts := f.alertCount(alerts.TypeSubscriptionCancelled)
		f.mustDeliver(deleted)
		f.wantSubscription("canceled", old)
		if n := f.alertCount(alerts.TypeSubscriptionCancelled); n != cancelAlerts {
			t.Errorf("cancel alerts = %d, want %d", n, cancelAlerts)
		}
	})
}

// Review 2, nit. A subscription that becomes active again after past_due is
// not a new subscription. The first payment of an incomplete subscription is.
func TestStripeNewSubscriptionAlertDoesNotFireOnRecovery(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "incomplete")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "incomplete"))
		if n := f.alertCount(alerts.TypeNewSubscription); n != 0 {
			t.Errorf("new subscription alerts for an incomplete subscription = %d, want 0", n)
		}
		f.stripeHas(sub, "active")
		f.mustDeliver(invoiceEvent("invoice.paid", 1100, f.cus, sub))
		if n := f.alertCount(alerts.TypeNewSubscription); n != 1 {
			t.Errorf("new subscription alerts after the first payment = %d, want 1", n)
		}

		for i, status := range []string{"past_due", "unpaid", "paused"} {
			at := int64(2000 + 100*i)
			f.stripeHas(sub, status)
			f.mustDeliver(subscriptionEvent("customer.subscription.updated", at, f.cus, sub, status))
			f.wantStatus(status)
			f.stripeHas(sub, "active")
			f.mustDeliver(invoiceEvent("invoice.paid", at+50, f.cus, sub))
			f.wantStatus("active")
			if n := f.alertCount(alerts.TypeNewSubscription); n != 1 {
				t.Errorf("new subscription alerts after the recovery from %s = %d, want 1", status, n)
			}
		}
	})
}

// Review 2, L5. Two handlers read the same row and write at the same time.
// One write applies and one does not, on each backend.
func TestStripeTwoWritesAtOneTimeApplyOneTime(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		ctx := context.Background()
		store := f.db.UserStore()
		sub := stripeTestName("sub")
		state := func(status string) model.SubscriptionState {
			return model.SubscriptionState{
				Status:         sql.NullString{String: status, Valid: true},
				SubscriptionID: sql.NullString{String: sub, Valid: true},
			}
		}
		// Each round has two statuses that the row does not have.
		rounds := [][2]string{{"active", "incomplete"}, {"past_due", "paused"}, {"active", "unpaid"}, {"canceled", "past_due"}}
		for round := 0; round < 20; round++ {
			pair := rounds[round%len(rounds)]
			read := f.row()
			var wg sync.WaitGroup
			start := make(chan struct{})
			applied := make([]bool, 2)
			errs := make([]error, 2)
			for i := range pair {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					<-start
					applied[i], errs[i] = store.ApplySubscriptionState(ctx, read, state(pair[i]))
				}(i)
			}
			close(start)
			wg.Wait()
			if errs[0] != nil || errs[1] != nil {
				t.Fatalf("round %d: errors = %v, %v", round, errs[0], errs[1])
			}
			if applied[0] == applied[1] {
				t.Fatalf("round %d: applied = %v and %v, want one write only", round, applied[0], applied[1])
			}
			want := pair[0]
			if applied[1] {
				want = pair[1]
			}
			f.wantSubscription(want, sub)
		}
	})
}

// Review 2, L5. A different event changes the row between the read and the
// write, three times. The answer is 500, the relay does not write its
// decision, and Stripe sends the event again.
func TestStripeThreeLostWritesGets500(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		ctx := context.Background()
		store := f.db.UserStore()
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))

		// The tracked subscription ended, thus the handler lists the
		// subscriptions of the customer after its read of the row.
		f.stripeHas(sub, "canceled")
		f.stripe.beforeList = func(call int) {
			status := "past_due"
			if call%2 == 0 {
				status = "active"
			}
			applied, err := store.ApplySubscriptionState(ctx, f.row(), model.SubscriptionState{
				Status:         sql.NullString{String: status, Valid: true},
				SubscriptionID: sql.NullString{String: sub, Valid: true},
			})
			if err != nil || !applied {
				t.Errorf("write of the other event: applied = %v, err = %v", applied, err)
			}
		}
		deleted := subscriptionEvent("customer.subscription.deleted", 2000, f.cus, sub, "canceled")
		if code := f.deliver(deleted); code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", code)
		}
		if f.stripe.listCalls != subscriptionWriteAttempts {
			t.Errorf("write attempts = %d, want %d", f.stripe.listCalls, subscriptionWriteAttempts)
		}
		f.wantSubscription("past_due", sub)
		if n := f.alertCount(alerts.TypeSubscriptionCancelled); n != 0 {
			t.Errorf("cancel alerts = %d, want 0", n)
		}

		f.stripe.beforeList = nil
		f.mustDeliver(deleted)
		f.wantSubscription("canceled", sub)
	})
}

// useStripeServer points stripe-go at a local server, thus the real Stripe
// calls of the relay run with no network.
func useStripeServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	key := stripe.Key
	stripe.Key = "sk_test_unused"
	stripe.SetBackend(stripe.APIBackend, stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
		URL:               stripe.String(server.URL),
		MaxNetworkRetries: stripe.Int64(0),
		LeveledLogger:     &stripe.LeveledLogger{Level: stripe.LevelNull},
	}))
	t.Cleanup(func() {
		// With nil, stripe-go makes its default backend at the next call.
		stripe.SetBackend(stripe.APIBackend, nil)
		stripe.Key = key
		server.Close()
	})
}

func stripeErrorBody(errType, code string) string {
	return fmt.Sprintf(`{"error":{"type":%q,"code":%q,"message":"test"}}`, errType, code)
}

// Review 2, L5. fetchStripeSubscription maps the answers of the Stripe API.
// Only "no such subscription" is errStripeSubscriptionGone, and only 401 and
// 403 are key faults.
func TestFetchStripeSubscriptionMapsTheAnswerOfStripe(t *testing.T) {
	cases := []struct {
		name         string
		status       int
		body         string
		wantGone     bool
		wantKeyFault bool
	}{
		{"404", http.StatusNotFound, stripeErrorBody("invalid_request_error", "resource_missing"), true, false},
		{"404 with no code", http.StatusNotFound, stripeErrorBody("invalid_request_error", ""), true, false},
		{"401", http.StatusUnauthorized, stripeErrorBody("invalid_request_error", ""), false, true},
		{"403", http.StatusForbidden, stripeErrorBody("invalid_request_error", ""), false, true},
		{"429", http.StatusTooManyRequests, stripeErrorBody("invalid_request_error", "rate_limit"), false, false},
		{"500", http.StatusInternalServerError, stripeErrorBody("api_error", ""), false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			useStripeServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			snapshot, err := fetchStripeSubscription(context.Background(), "sub_test")
			if err == nil || snapshot != nil {
				t.Fatalf("snapshot = %v, err = %v, want an error and no snapshot", snapshot, err)
			}
			if got := errors.Is(err, errStripeSubscriptionGone); got != tc.wantGone {
				t.Errorf("errStripeSubscriptionGone = %v, want %v (err: %v)", got, tc.wantGone, err)
			}
			if got := isStripeKeyFault(err); got != tc.wantKeyFault {
				t.Errorf("key fault = %v, want %v (err: %v)", got, tc.wantKeyFault, err)
			}
		})
	}

	t.Run("no answer in the time limit", func(t *testing.T) {
		release := make(chan struct{})
		useStripeServer(t, func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-release:
			case <-r.Context().Done():
			}
		})
		// Registered after the server, thus it runs before the server closes.
		t.Cleanup(func() { close(release) })
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		snapshot, err := fetchStripeSubscription(ctx, "sub_test")
		if err == nil || snapshot != nil {
			t.Fatalf("snapshot = %v, err = %v, want an error and no snapshot", snapshot, err)
		}
		if errors.Is(err, errStripeSubscriptionGone) || isStripeKeyFault(err) {
			t.Errorf("a timeout must not be \"no such subscription\" or a key fault: %v", err)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want the deadline of the context", err)
		}
	})

	t.Run("200", func(t *testing.T) {
		var path string
		useStripeServer(t, func(w http.ResponseWriter, r *http.Request) {
			path = r.URL.Path
			fmt.Fprint(w, `{"id":"sub_test","object":"subscription","customer":"cus_test","status":"trialing","current_period_end":1900000000,"ended_at":null}`)
		})
		snapshot, err := fetchStripeSubscription(context.Background(), "sub_test")
		if err != nil {
			t.Fatalf("fetchStripeSubscription: %v", err)
		}
		want := subscriptionSnapshot{ID: "sub_test", Customer: "cus_test", Status: "trialing", PeriodEnd: 1900000000}
		if *snapshot != want {
			t.Errorf("snapshot = %+v, want %+v", *snapshot, want)
		}
		if path != "/v1/subscriptions/sub_test" {
			t.Errorf("request path = %q, want /v1/subscriptions/sub_test", path)
		}
	})
}

// The list call asks for the subscriptions of one customer, and a key fault
// of the list is a key fault.
func TestListStripeSubscriptionsAsksForOneCustomer(t *testing.T) {
	var customer string
	useStripeServer(t, func(w http.ResponseWriter, r *http.Request) {
		customer = r.URL.Query().Get("customer")
		fmt.Fprint(w, `{"object":"list","has_more":false,"data":[`+
			`{"id":"sub_a","object":"subscription","customer":"cus_test","status":"past_due","current_period_end":1},`+
			`{"id":"sub_b","object":"subscription","customer":"cus_test","status":"active","current_period_end":2}]}`)
	})
	subs, err := listStripeSubscriptions(context.Background(), "cus_test")
	if err != nil {
		t.Fatalf("listStripeSubscriptions: %v", err)
	}
	if customer != "cus_test" {
		t.Errorf("customer parameter = %q, want cus_test", customer)
	}
	if len(subs) != 2 || subs[0].ID != "sub_a" || subs[1].Status != "active" || subs[1].Customer != "cus_test" {
		t.Errorf("subscriptions = %+v, want sub_a and the active sub_b of cus_test", subs)
	}

	useStripeServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, stripeErrorBody("invalid_request_error", ""))
	})
	if _, err := listStripeSubscriptions(context.Background(), "cus_test"); !isStripeKeyFault(err) {
		t.Errorf("err = %v, want a key fault", err)
	}
}

package handler

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/stripe/stripe-go/v78/webhook"
)

const stripeTestSecret = "whsec_test_secret"

// The alert list is package state, thus each test needs its own event,
// customer and subscription names.
var stripeTestSeq atomic.Int64

func stripeTestName(prefix string) string {
	return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixNano(), stripeTestSeq.Add(1))
}

// fakeStripe holds the state that the Stripe API gives for each subscription.
// A subscription that it does not hold does not exist at Stripe.
type fakeStripe struct {
	subs  map[string]subscriptionSnapshot
	err   error
	calls int
	// listErr is the error of the list call, and listCalls counts the calls.
	listErr   error
	listCalls int
	// beforeList runs at the start of a list call. The handler makes that
	// call between its read of the row and its write.
	beforeList func(call int)
	// afterFetch runs after a fetch took its answer and before the fetch
	// returns it. It is the time in which a real fetch is on the network.
	afterFetch func(call int)
}

// list gives the subscriptions of the customer that are not cancelled, as
// the Stripe API does with no status filter.
func (s *fakeStripe) list(_ context.Context, customer string) ([]subscriptionSnapshot, error) {
	s.listCalls++
	if s.beforeList != nil {
		s.beforeList(s.listCalls)
	}
	if s.listErr != nil {
		return nil, s.listErr
	}
	var subs []subscriptionSnapshot
	for _, sub := range s.subs {
		if sub.Customer == customer && sub.Status != "canceled" && sub.Status != "incomplete_expired" {
			subs = append(subs, sub)
		}
	}
	return subs, nil
}

func (s *fakeStripe) fetch(_ context.Context, id string) (*subscriptionSnapshot, error) {
	s.calls++
	call := s.calls
	if s.err != nil {
		return nil, s.err
	}
	sub, ok := s.subs[id]
	if s.afterFetch != nil {
		s.afterFetch(call)
	}
	if !ok {
		return nil, errStripeSubscriptionGone
	}
	return &sub, nil
}

type stripeFixture struct {
	t      *testing.T
	db     *database.DB
	router chi.Router
	stripe *fakeStripe
	user   *model.User
	cus    string
	start  time.Time
	// driver and dsn open a second connection to the test database.
	driver string
	dsn    string
}

// forEachStripeBackend runs the test on SQLite, and also on Postgres when
// TEST_DATABASE_URL names a server. Each run gets a new database.
func forEachStripeBackend(t *testing.T, test func(t *testing.T, f *stripeFixture)) {
	t.Helper()
	t.Run("sqlite", func(t *testing.T) {
		db := newRevocationTestDB(t)
		test(t, newStripeFixture(t, db, "sqlite", database.SQLiteDSN(os.Getenv("SQLITE_PATH"))))
	})
	t.Run("postgres", func(t *testing.T) {
		target := stripeScratchPostgresURL(t)
		db, err := database.New(&config.Config{DBType: "postgres", DBUrl: target})
		if err != nil {
			t.Fatalf("open test database: %v", err)
		}
		t.Cleanup(func() { db.Close() })
		if err := db.Migrate(); err != nil {
			t.Fatalf("migrate: %v", err)
		}
		test(t, newStripeFixture(t, db, "pgx", target))
	})
}

// stripeScratchPostgresURL creates a database on the TEST_DATABASE_URL server
// and returns its URL. The cleanup drops the database. The test never uses
// the database that TEST_DATABASE_URL names.
func stripeScratchPostgresURL(t *testing.T) string {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping the Postgres run")
	}
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	name := fmt.Sprintf("stripetest_%d_%04d", time.Now().UnixNano(), rand.Intn(10000))
	if _, err := admin.Exec(`CREATE DATABASE ` + name); err != nil {
		admin.Close()
		t.Fatalf("create scratch database: %v", err)
	}
	// The caller registers the cleanup of its connection after this one, thus
	// that connection closes before the drop.
	t.Cleanup(func() {
		if _, err := admin.Exec(`DROP DATABASE ` + name + ` WITH (FORCE)`); err != nil {
			t.Logf("drop scratch database %s: %v", name, err)
		}
		admin.Close()
	})
	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

// newStripeFixture gives a webhook router with billing on, a Stripe API that
// needs no network, and one account that has a Stripe customer.
func newStripeFixture(t *testing.T, db *database.DB, driver, dsn string) *stripeFixture {
	t.Helper()
	f := &stripeFixture{
		t:      t,
		db:     db,
		stripe: &fakeStripe{subs: map[string]subscriptionSnapshot{}},
		cus:    stripeTestName("cus"),
		start:  time.Now(),
		driver: driver,
		dsn:    dsn,
	}
	f.router = newWebhookRouter(db, &config.Config{StripeSecretKey: "sk_test_unused", StripeWebhookSecret: stripeTestSecret}, f.stripe.fetch, f.stripe.list)
	// Each fault must give its alert, thus the test can count them.
	cooldown := stripeFaultAlertCooldown
	stripeFaultAlertCooldown = 0
	t.Cleanup(func() { stripeFaultAlertCooldown = cooldown })
	f.user = seedUser(t, db)
	f.setCustomerColumn(f.cus)
	f.user.StripeCustomerID = sql.NullString{String: f.cus, Valid: true}
	return f
}

// setCustomerColumn writes the Stripe customer of the account with no
// condition. The empty string gives NULL, as a new account has. The full-row
// Update does not write this column.
func (f *stripeFixture) setCustomerColumn(id string) {
	f.t.Helper()
	raw, err := sql.Open(f.driver, f.dsn)
	if err != nil {
		f.t.Fatalf("open second connection: %v", err)
	}
	defer raw.Close()
	if _, err := raw.Exec(`UPDATE "Users" SET "stripeCustomerId" = $1 WHERE id = $2`,
		sql.NullString{String: id, Valid: id != ""}, f.user.ID); err != nil {
		f.t.Fatalf("set customer: %v", err)
	}
}

// stripeHas sets the state that the Stripe API gives for a subscription of
// the customer of the fixture.
func (f *stripeFixture) stripeHas(sub, status string) {
	f.stripe.subs[sub] = subscriptionSnapshot{ID: sub, Customer: f.cus, Status: status, PeriodEnd: 1900000000}
}

// deliver signs the payload as Stripe does and sends it to the real route.
func (f *stripeFixture) deliver(payload []byte) int {
	f.t.Helper()
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: payload, Secret: stripeTestSecret})
	req := httptest.NewRequest(http.MethodPost, "/stripe", bytes.NewReader(payload))
	req.Header.Set("Stripe-Signature", signed.Header)
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec.Code
}

func (f *stripeFixture) mustDeliver(payload []byte) {
	f.t.Helper()
	if code := f.deliver(payload); code != http.StatusOK {
		f.t.Fatalf("delivery status = %d, want 200", code)
	}
}

func (f *stripeFixture) row() *model.User {
	f.t.Helper()
	got, err := f.db.UserStore().FindByID(context.Background(), f.user.ID)
	if err != nil || got == nil {
		f.t.Fatalf("find user: %v", err)
	}
	return got
}

func (f *stripeFixture) wantStatus(want string) {
	f.t.Helper()
	if got := f.row().SubscriptionStatus.String; got != want {
		f.t.Errorf("subscription status = %q, want %q", got, want)
	}
}

func (f *stripeFixture) wantSubscription(wantStatus, wantSub string) {
	f.t.Helper()
	got := f.row()
	if got.SubscriptionStatus.String != wantStatus || got.SubscriptionID.String != wantSub {
		f.t.Errorf("subscription = %q %q, want %q %q",
			got.SubscriptionStatus.String, got.SubscriptionID.String, wantStatus, wantSub)
	}
}

// alertCount counts the alerts of one type since the start of the test. The
// alert list is package state, and each test database gives the same user ID.
func (f *stripeFixture) alertCount(alertType string) int {
	n := 0
	for _, e := range alerts.RecentEvents() {
		if e.Type == alertType && e.Details["userId"] == f.user.ID && !e.Timestamp.Before(f.start) {
			n++
		}
	}
	return n
}

// subscriptionEvent builds a customer.subscription.* event. created is the
// creation time of the event in Unix seconds. status is the status of the
// subscription when Stripe made the event, which can be an old one.
func subscriptionEvent(eventType string, created int64, cus, sub, status string) []byte {
	return []byte(fmt.Sprintf(`{"id":%q,"object":"event","type":%q,"created":%d,`+
		`"data":{"object":{"id":%q,"customer":%q,"status":%q,"current_period_end":1900000000,"canceled_at":%d}}}`,
		stripeTestName("evt"), eventType, created, sub, cus, status, created))
}

func invoiceEvent(eventType string, created int64, cus, sub string) []byte {
	return []byte(fmt.Sprintf(`{"id":%q,"object":"event","type":%q,"created":%d,`+
		`"data":{"object":{"id":"in_test","customer":%q,"subscription":%q}}}`,
		stripeTestName("evt"), eventType, created, cus, sub))
}

// Review probe H1. The first delivery of the "created" event of a new
// subscription failed, and Stripe sends it again after the "deleted" event of
// the old subscription. The customer pays, thus the account must be active.
func TestStripeLateEventOfNewSubscriptionAfterEndOfOldOneSetsActive(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		first, second := stripeTestName("sub_a"), stripeTestName("sub_b")

		f.stripeHas(first, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, first, "active"))
		f.wantSubscription("active", first)

		f.stripeHas(first, "canceled")
		f.stripeHas(second, "active")
		// The customer pays for the second subscription, thus the account takes
		// it at the end of the first one. It does not wait for the late event.
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 3000, f.cus, first, "canceled"))
		f.wantSubscription("active", second)

		f.mustDeliver(subscriptionEvent("customer.subscription.created", 2000, f.cus, second, "active"))
		f.wantSubscription("active", second)
	})
}

// A late or repeated "active" event must not start a cancelled subscription
// again, in the same second or in a different one.
func TestStripeOldActiveEventKeepsSubscriptionCancelled(t *testing.T) {
	for _, lateCreated := range []int64{2000, 3000, 4000} {
		t.Run(fmt.Sprintf("created_%d", lateCreated), func(t *testing.T) {
			forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
				sub := stripeTestName("sub")

				f.stripeHas(sub, "active")
				f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))
				f.wantStatus("active")
				f.stripeHas(sub, "canceled")
				f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 3000, f.cus, sub, "canceled"))
				f.wantStatus("canceled")

				f.mustDeliver(subscriptionEvent("customer.subscription.updated", lateCreated, f.cus, sub, "active"))
				f.wantStatus("canceled")
				if n := f.alertCount(alerts.TypeNewSubscription); n != 1 {
					t.Errorf("new subscription alerts = %d, want 1", n)
				}
			})
		})
	}
}

// A user who subscribes again gets a new subscription ID from Stripe.
func TestStripeNewSubscriptionAfterCancelSetsActive(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		first, second := stripeTestName("sub"), stripeTestName("sub")

		f.stripeHas(first, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, first, "active"))
		f.stripeHas(first, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 2000, f.cus, first, "canceled"))
		f.stripeHas(second, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 3000, f.cus, second, "active"))
		f.wantSubscription("active", second)
		if n := f.alertCount(alerts.TypeNewSubscription); n != 2 {
			t.Errorf("new subscription alerts = %d, want 2 (one for each subscription)", n)
		}
	})
}

// Review probe H2. A later event of the same subscription must be able to
// take the active state away.
func TestStripeUpdateOfSameSubscriptionWritesLowerStatus(t *testing.T) {
	for _, status := range []string{"past_due", "unpaid", "paused", "incomplete_expired", "canceled"} {
		t.Run(status, func(t *testing.T) {
			forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
				sub := stripeTestName("sub")

				f.stripeHas(sub, "active")
				f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))
				f.wantStatus("active")

				f.stripeHas(sub, status)
				f.mustDeliver(subscriptionEvent("customer.subscription.updated", 2000, f.cus, sub, status))
				f.wantSubscription(status, sub)
			})
		})
	}
}

// Review probe H2. A trial that ends with no payment method becomes paused.
func TestStripeTrialThatBecomesPausedLosesPaidAccess(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")

		f.stripeHas(sub, "trialing")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "trialing"))
		f.wantStatus("active")

		f.stripeHas(sub, "paused")
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 2000, f.cus, sub, "paused"))
		f.wantStatus("paused")

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.resumed", 3000, f.cus, sub, "active"))
		f.wantStatus("active")
	})
}

// The first event of a subscription can have each status. Only a trial maps
// to a different stored status.
func TestStripeFirstEventStoresTheStatusFromStripe(t *testing.T) {
	want := map[string]string{
		"trialing":           "active",
		"active":             "active",
		"incomplete":         "incomplete",
		"incomplete_expired": "incomplete_expired",
		"past_due":           "past_due",
		"unpaid":             "unpaid",
		"paused":             "paused",
		"canceled":           "canceled",
	}
	for status, stored := range want {
		t.Run(status, func(t *testing.T) {
			forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
				sub := stripeTestName("sub")
				f.stripeHas(sub, status)
				f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, status))
				f.wantSubscription(stored, sub)
			})
		})
	}
}

// Review probe H3. An event of an old subscription, and a failed invoice of a
// subscription that the account does not use, must not change a paid account.
func TestStripeEventOfOtherSubscriptionKeepsPaidSubscription(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		old, paid, third := stripeTestName("sub_a"), stripeTestName("sub_b"), stripeTestName("sub_c")

		f.stripeHas(old, "past_due")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, old, "past_due"))
		f.wantSubscription("past_due", old)

		f.stripeHas(paid, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 2000, f.cus, paid, "active"))
		f.wantSubscription("active", paid)

		f.stripeHas(old, "unpaid")
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 3000, f.cus, old, "unpaid"))
		f.wantSubscription("active", paid)

		f.stripeHas(third, "past_due")
		f.mustDeliver(invoiceEvent("invoice.payment_failed", 4000, f.cus, third))
		f.wantSubscription("active", paid)
		f.mustDeliver(invoiceEvent("invoice.payment_failed", 5000, f.cus, old))
		f.wantSubscription("active", paid)

		// One alert, for the first subscription when the account used it.
		if n := f.alertCount(alerts.TypeStripePaymentFailed); n != 1 {
			t.Errorf("payment failed alerts = %d, want 1", n)
		}
	})
}

// A second subscription that is not active does not replace one that the
// account uses and that has not ended.
func TestStripeSecondSubscriptionThatIsNotActiveDoesNotReplace(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		current, other := stripeTestName("sub"), stripeTestName("sub_other")

		f.stripeHas(current, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, current, "active"))
		for _, status := range []string{"incomplete", "past_due", "paused", "active", "trialing", "unpaid", "canceled"} {
			f.stripeHas(other, status)
			f.mustDeliver(subscriptionEvent("customer.subscription.updated", 2000, f.cus, other, status))
			f.wantSubscription("active", current)
		}
	})
}

// A customer can have two subscriptions. The end of the one that the account
// does not use must not cancel the account.
func TestStripeDeleteOfOtherSubscriptionKeepsAccountActive(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		current, other := stripeTestName("sub"), stripeTestName("sub_other")

		f.stripeHas(current, "active")
		f.stripeHas(other, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, current, "active"))
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 2000, f.cus, other, "canceled"))
		f.wantStatus("active")
		if n := f.alertCount(alerts.TypeSubscriptionCancelled); n != 0 {
			t.Errorf("cancel alerts = %d, want 0", n)
		}

		f.stripeHas(current, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 3000, f.cus, current, "canceled"))
		f.wantStatus("canceled")
		if n := f.alertCount(alerts.TypeSubscriptionCancelled); n != 1 {
			t.Errorf("cancel alerts = %d, want 1", n)
		}
	})
}

// Review probe M2. The payment failed and then recovered in the same second,
// and the two events come in the wrong order.
func TestStripePaymentFailedOfTheSameSecondKeepsRecoveredSubscriptionActive(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active"))
		f.mustDeliver(invoiceEvent("invoice.payment_failed", 1000, f.cus, sub))
		f.wantStatus("active")
		if n := f.alertCount(alerts.TypeStripePaymentFailed); n != 0 {
			t.Errorf("payment failed alerts = %d, want 0", n)
		}
	})
}

// Review probe M2. Checkout makes "created" (incomplete) and "updated"
// (active) in the same second, and they can come in each order.
func TestStripeCheckoutPairOfTheSameSecondInWrongOrderSetsActive(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active"))
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "incomplete"))
		f.wantStatus("active")
	})
}

// Review probe M3. A failed first invoice leaves the subscription incomplete.
// It is not a failed renewal, thus it fires no alert.
func TestStripePaymentFailedOfFirstInvoiceKeepsIncomplete(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")

		f.stripeHas(sub, "incomplete")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "incomplete"))
		f.mustDeliver(invoiceEvent("invoice.payment_failed", 1001, f.cus, sub))
		f.wantStatus("incomplete")
		if n := f.alertCount(alerts.TypeStripePaymentFailed); n != 0 {
			t.Errorf("payment failed alerts = %d, want 0", n)
		}
	})
}

// A failed renewal gives past_due and one alert, also when the invoice event
// and the subscription event tell the same change. A paid invoice repairs it.
func TestStripePaymentFailedOfRenewalSetsPastDueAndRecovers(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))

		f.stripeHas(sub, "past_due")
		failed := invoiceEvent("invoice.payment_failed", 2000, f.cus, sub)
		f.mustDeliver(failed)
		f.wantStatus("past_due")
		f.mustDeliver(failed)
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 2000, f.cus, sub, "past_due"))
		f.wantStatus("past_due")
		if n := f.alertCount(alerts.TypeStripePaymentFailed); n != 1 {
			t.Errorf("payment failed alerts = %d, want 1", n)
		}

		// An old "active" event changes nothing while Stripe says past_due.
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 1500, f.cus, sub, "active"))
		f.wantStatus("past_due")

		f.stripeHas(sub, "active")
		f.mustDeliver(invoiceEvent("invoice.paid", 3000, f.cus, sub))
		f.wantStatus("active")
	})
}

func TestStripePaymentFailedKeepsSubscriptionCancelled(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))
		f.stripeHas(sub, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 2000, f.cus, sub, "canceled"))
		f.mustDeliver(invoiceEvent("invoice.payment_failed", 3000, f.cus, sub))
		f.wantStatus("canceled")
		if n := f.alertCount(alerts.TypeStripePaymentFailed); n != 0 {
			t.Errorf("payment failed alerts = %d, want 0", n)
		}
	})
}

// An invoice event from a webhook endpoint with API version 2025-03-31 or
// later has the subscription in a different field.
func TestStripeInvoiceEventOfNewAPIVersionFindsTheSubscription(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))

		f.stripeHas(sub, "past_due")
		f.mustDeliver([]byte(fmt.Sprintf(`{"id":%q,"object":"event","type":"invoice.payment_failed","created":2000,`+
			`"api_version":"2025-03-31.basil","data":{"object":{"id":"in_test","customer":%q,`+
			`"parent":{"subscription_details":{"subscription":%q}}}}}`,
			stripeTestName("evt"), f.cus, sub)))
		f.wantStatus("past_due")
	})
}

// The same event two times, also on a second relay instance, changes the
// state one time and fires one alert.
func TestStripeSameEventTwoTimesChangesStateOneTime(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		activated := subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active")
		deleted := subscriptionEvent("customer.subscription.deleted", 2000, f.cus, sub, "canceled")

		f.stripeHas(sub, "active")
		f.mustDeliver(activated)
		f.mustDeliver(activated)
		f.wantStatus("active")
		if n := f.alertCount(alerts.TypeNewSubscription); n != 1 {
			t.Errorf("new subscription alerts = %d, want 1", n)
		}

		f.stripeHas(sub, "canceled")
		f.mustDeliver(deleted)
		f.mustDeliver(deleted)
		f.mustDeliver(activated)
		f.wantStatus("canceled")
		if n := f.alertCount(alerts.TypeSubscriptionCancelled); n != 1 {
			t.Errorf("cancel alerts = %d, want 1", n)
		}
		if n := f.alertCount(alerts.TypeNewSubscription); n != 1 {
			t.Errorf("new subscription alerts after the old event = %d, want 1", n)
		}
	})
}

// The "new subscription" alert is for the change to active, not for each
// renewal or card change of a subscription that is active.
func TestStripeNewSubscriptionAlertFiresOnlyOnTheChangeToActive(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))
		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 2000, f.cus, sub, "active"))
		f.mustDeliver(invoiceEvent("invoice.payment_succeeded", 3000, f.cus, sub))
		f.wantStatus("active")
		if n := f.alertCount(alerts.TypeNewSubscription); n != 1 {
			t.Errorf("new subscription alerts = %d, want 1", n)
		}
	})
}

// When the Stripe API does not answer, the relay knows no state. The answer
// is 500, thus Stripe sends the event again.
func TestStripeFetchFailureGets500AndEventRunsAgain(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		events := map[string][]byte{
			"customer.subscription.updated": subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active"),
			"customer.subscription.deleted": subscriptionEvent("customer.subscription.deleted", 1000, f.cus, sub, "canceled"),
			"invoice.payment_failed":        invoiceEvent("invoice.payment_failed", 1000, f.cus, sub),
			"invoice.paid":                  invoiceEvent("invoice.paid", 1000, f.cus, sub),
		}

		f.stripe.err = errors.New("stripe: connection refused")
		for name, event := range events {
			if code := f.deliver(event); code != http.StatusInternalServerError {
				t.Errorf("%s with no answer from Stripe: status = %d, want 500", name, code)
			}
		}
		f.wantStatus("free")

		f.stripe.err = nil
		f.mustDeliver(events["customer.subscription.updated"])
		f.wantStatus("active")
	})
}

// Stripe has no subscription with the ID of a "deleted" event. That
// subscription can give no access, but it must not change an account that
// uses a different one.
func TestStripeSubscriptionThatStripeDoesNotHaveIsCancelled(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub, other := stripeTestName("sub"), stripeTestName("sub_other")

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))

		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 2000, f.cus, other, "canceled"))
		f.wantSubscription("active", sub)

		delete(f.stripe.subs, sub)
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 3000, f.cus, sub, "canceled"))
		f.wantSubscription("canceled", sub)
		if n := f.alertCount(alerts.TypeSubscriptionCancelled); n != 1 {
			t.Errorf("cancel alerts = %d, want 1", n)
		}
	})
}

// An event for a customer that no account has is not a relay fault. A 5xx
// makes Stripe send it again for days.
func TestStripeEventForUnknownCustomerGets200(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		cus, sub := stripeTestName("cus_unknown"), stripeTestName("sub")
		f.stripe.subs[sub] = subscriptionSnapshot{ID: sub, Customer: cus, Status: "active"}
		events := map[string][]byte{
			"customer.subscription.created": subscriptionEvent("customer.subscription.created", 1000, cus, sub, "active"),
			"customer.subscription.updated": subscriptionEvent("customer.subscription.updated", 1000, cus, sub, "active"),
			"customer.subscription.deleted": subscriptionEvent("customer.subscription.deleted", 1000, cus, sub, "canceled"),
			"invoice.payment_succeeded":     invoiceEvent("invoice.payment_succeeded", 1000, cus, sub),
			"invoice.payment_failed":        invoiceEvent("invoice.payment_failed", 1000, cus, sub),
		}
		for name, event := range events {
			if code := f.deliver(event); code != http.StatusOK {
				t.Errorf("%s for an unknown customer: status = %d, want 200", name, code)
			}
		}
		f.wantStatus("free")
	})
}

// A signed event that the relay cannot parse gets 200: Stripe sends the same
// bytes again for each other status.
func TestStripeSignedEventThatDoesNotParseGets200(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		objects := map[string]string{
			"customer.subscription.updated": `{"id":5,"customer":"cus_x"}`,
			"customer.subscription.created": `{"customer":"cus_x"}`,
			"invoice.payment_failed":        `{"customer":"cus_x","subscription":5}`,
		}
		for eventType, object := range objects {
			payload := []byte(fmt.Sprintf(`{"id":%q,"object":"event","type":%q,"created":1000,"data":{"object":%s}}`,
				stripeTestName("evt"), eventType, object))
			if code := f.deliver(payload); code != http.StatusOK {
				t.Errorf("%s with object %s: status = %d, want 200", eventType, object, code)
			}
		}
		f.wantStatus("free")
		if f.stripe.calls != 0 {
			t.Errorf("calls to Stripe = %d, want 0", f.stripe.calls)
		}
	})
}

// An invoice with no subscription is not for this product.
func TestStripeInvoiceWithNoSubscriptionChangesNothing(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		f.mustDeliver(invoiceEvent("invoice.payment_failed", 1000, f.cus, ""))
		f.wantStatus("free")
		if f.stripe.calls != 0 {
			t.Errorf("calls to Stripe = %d, want 0", f.stripe.calls)
		}
	})
}

// A database fault is a fault that a retry can repair: the answer is 500, and
// the event runs when Stripe sends it again.
func TestStripeDatabaseFaultGets500AndEventRunsAgain(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		event := subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active")

		raw, err := sql.Open(f.driver, f.dsn)
		if err != nil {
			t.Fatalf("open second connection: %v", err)
		}
		defer raw.Close()
		if _, err := raw.Exec(`ALTER TABLE "Users" RENAME TO "Users_gone"`); err != nil {
			t.Fatalf("break the database: %v", err)
		}
		if code := f.deliver(event); code != http.StatusInternalServerError {
			t.Fatalf("delivery with a broken database: status = %d, want 500", code)
		}
		if _, err := raw.Exec(`ALTER TABLE "Users_gone" RENAME TO "Users"`); err != nil {
			t.Fatalf("repair the database: %v", err)
		}

		f.mustDeliver(event)
		f.wantStatus("active")
	})
}

func TestStripeBadSignatureGets400(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		payload := subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active")

		signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: payload, Secret: "whsec_not_the_secret"})
		req := httptest.NewRequest(http.MethodPost, "/stripe", bytes.NewReader(payload))
		req.Header.Set("Stripe-Signature", signed.Header)
		rec := httptest.NewRecorder()
		f.router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
		f.wantStatus("free")
		if f.stripe.calls != 0 {
			t.Errorf("calls to Stripe = %d, want 0", f.stripe.calls)
		}
	})
}

// With billing off the route answers 200, reads nothing and calls nothing.
func TestStripeWebhookWithBillingOffChangesNothing(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		f.stripeHas(sub, "active")
		f.router = newWebhookRouter(f.db, &config.Config{}, f.stripe.fetch, f.stripe.list)

		f.mustDeliver(subscriptionEvent("customer.subscription.updated", 1000, f.cus, sub, "active"))
		f.wantStatus("free")
		if f.stripe.calls != 0 {
			t.Errorf("calls to Stripe = %d, want 0", f.stripe.calls)
		}
	})
}

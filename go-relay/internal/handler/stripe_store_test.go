package handler

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// Two instances can read the same row and then write. The second write must
// not apply a decision that came from the old row.
func TestStripeWriteNeedsTheRowThatGaveTheDecision(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		ctx := context.Background()
		store := f.db.UserStore()

		f.stripeHas(sub, "active")
		f.mustDeliver(subscriptionEvent("customer.subscription.created", 1000, f.cus, sub, "active"))
		stale := f.row()
		f.stripeHas(sub, "canceled")
		f.mustDeliver(subscriptionEvent("customer.subscription.deleted", 2000, f.cus, sub, "canceled"))

		pastDue := model.SubscriptionState{
			Status:         sql.NullString{String: "past_due", Valid: true},
			SubscriptionID: sql.NullString{String: sub, Valid: true},
		}
		applied, err := store.ApplySubscriptionState(ctx, stale, pastDue)
		if err != nil {
			t.Fatalf("ApplySubscriptionState: %v", err)
		}
		if applied {
			t.Error("a write from an old read of the row applied")
		}
		f.wantSubscription("canceled", sub)

		// A row with a different subscription ID is also a different row.
		other := *f.row()
		other.SubscriptionID = sql.NullString{String: stripeTestName("sub_other"), Valid: true}
		applied, err = store.ApplySubscriptionState(ctx, &other, pastDue)
		if err != nil {
			t.Fatalf("ApplySubscriptionState: %v", err)
		}
		if applied {
			t.Error("a write from a row with a different subscription ID applied")
		}
		f.wantSubscription("canceled", sub)

		applied, err = store.ApplySubscriptionState(ctx, f.row(), pastDue)
		if err != nil || !applied {
			t.Fatalf("ApplySubscriptionState from the current row: applied = %v, err = %v", applied, err)
		}
		f.wantSubscription("past_due", sub)
	})
}

// The first write finds NULL in the subscription ID column.
func TestStripeWriteAppliesToRowWithNoSubscription(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		sub := stripeTestName("sub")
		ends := &model.SQLiteTime{Time: time.Unix(1900000000, 0), Valid: true}
		applied, err := f.db.UserStore().ApplySubscriptionState(context.Background(), f.row(), model.SubscriptionState{
			Status:         sql.NullString{String: "active", Valid: true},
			SubscriptionID: sql.NullString{String: sub, Valid: true},
			EndsAt:         ends,
		})
		if err != nil || !applied {
			t.Fatalf("ApplySubscriptionState: applied = %v, err = %v", applied, err)
		}
		f.wantSubscription("active", sub)
		got := f.row()
		if got.SubscriptionEndsAt == nil || !got.SubscriptionEndsAt.Time.Equal(ends.Time) {
			t.Errorf("subscription end = %v, want %v", got.SubscriptionEndsAt, ends.Time)
		}
	})
}

// The subscription write and the customer write change their own columns
// only. A full-row write from an old read would put an old password back.
func TestStripeWritesChangeOnlyTheirColumns(t *testing.T) {
	forEachStripeBackend(t, func(t *testing.T, f *stripeFixture) {
		ctx := context.Background()
		store := f.db.UserStore()

		stale := f.row()
		changed := *stale
		changed.Password = "new-hash"
		if err := store.Update(ctx, &changed); err != nil {
			t.Fatalf("change password: %v", err)
		}
		applied, err := store.ApplySubscriptionState(ctx, stale, model.SubscriptionState{
			Status: sql.NullString{String: "active", Valid: true},
		})
		if err != nil || !applied {
			t.Fatalf("ApplySubscriptionState: applied = %v, err = %v", applied, err)
		}
		if applied, err := store.SetStripeCustomerID(ctx, stale.ID, stale.StripeCustomerID.String, "cus_new"); err != nil || !applied {
			t.Fatalf("SetStripeCustomerID: applied = %v, err = %v", applied, err)
		}

		got := f.row()
		if got.Password != "new-hash" {
			t.Errorf("password = %q, want new-hash", got.Password)
		}
		if got.SubscriptionStatus.String != "active" || got.StripeCustomerID.String != "cus_new" {
			t.Errorf("status = %q, customer = %q, want active and cus_new", got.SubscriptionStatus.String, got.StripeCustomerID.String)
		}
	})
}

// The rule that chooses the one subscription of an account.
func TestDecideSubscriptionStateForADifferentSubscription(t *testing.T) {
	cases := []struct {
		trackedID, trackedStatus, incoming string
		replace                            bool
	}{
		{"", "free", "active", true},
		{"", "free", "incomplete", true},
		{"", "free", "canceled", true},
		// An operator gave "active" with no subscription. Only a subscription
		// that is active replaces that.
		{"", "active", "active", true},
		{"", "active", "trialing", true},
		{"", "active", "incomplete", false},
		{"", "active", "past_due", false},
		{"", "active", "canceled", false},
		{"", "past_due", "incomplete", true},
		{"sub_a", "canceled", "active", true},
		{"sub_a", "canceled", "trialing", true},
		{"sub_a", "canceled", "incomplete", true},
		{"sub_a", "incomplete_expired", "incomplete", true},
		{"sub_a", "unpaid", "past_due", true},
		{"sub_a", "canceled", "canceled", false},
		{"sub_a", "unpaid", "incomplete_expired", false},
		{"sub_a", "past_due", "active", true},
		{"sub_a", "paused", "trialing", true},
		{"sub_a", "incomplete", "active", true},
		{"sub_a", "past_due", "incomplete", false},
		{"sub_a", "past_due", "unpaid", false},
		{"sub_a", "active", "active", false},
		{"sub_a", "active", "trialing", false},
		{"sub_a", "active", "past_due", false},
		{"sub_a", "active", "canceled", false},
	}
	for _, c := range cases {
		user := &model.User{
			SubscriptionStatus: sql.NullString{String: c.trackedStatus, Valid: true},
			SubscriptionID:     sql.NullString{String: c.trackedID, Valid: c.trackedID != ""},
		}
		next, replace := decideSubscriptionState(user, &subscriptionSnapshot{ID: "sub_b", Status: c.incoming})
		if replace != c.replace {
			t.Errorf("tracked %q %q, incoming %q: replace = %v, want %v", c.trackedID, c.trackedStatus, c.incoming, replace, c.replace)
		}
		if replace && next.SubscriptionID.String != "sub_b" {
			t.Errorf("tracked %q %q, incoming %q: subscription ID = %q, want sub_b", c.trackedID, c.trackedStatus, c.incoming, next.SubscriptionID.String)
		}
	}
}

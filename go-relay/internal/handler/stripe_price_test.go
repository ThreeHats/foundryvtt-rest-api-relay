package handler

import (
	"errors"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/stripe/stripe-go/v78"
)

func TestStripePriceCache_NilWhenBillingOff(t *testing.T) {
	c := NewStripePriceCache(&config.Config{})
	if c != nil {
		t.Fatal("expected a nil cache when billing is off")
	}
	if c.Price() != nil {
		t.Fatal("expected a nil price from a nil cache")
	}
}

func TestStripePriceCache_RefreshAndFailure(t *testing.T) {
	calls := 0
	var fail bool
	amount := int64(500)
	c := newStripePriceCache("price_123", func(id string) (*stripe.Price, error) {
		calls++
		if id != "price_123" {
			t.Fatalf("unexpected price id %q", id)
		}
		if fail {
			return nil, errors.New("stripe down")
		}
		return &stripe.Price{
			UnitAmount: amount,
			Currency:   stripe.CurrencyUSD,
			Recurring:  &stripe.PriceRecurring{Interval: stripe.PriceRecurringIntervalMonth},
		}, nil
	})

	if c.Price() != nil {
		t.Fatal("expected no price before the first fetch")
	}

	c.refresh()
	got := c.Price()
	if got == nil || *got != (StripePrice{Amount: 500, Currency: "usd", Interval: "month"}) {
		t.Fatalf("unexpected price after the first fetch: %+v", got)
	}
	if c.Price() != got || calls != 1 {
		t.Fatalf("Price must read the cache, not Stripe (calls=%d)", calls)
	}

	amount = 700
	c.refresh()
	if got := c.Price(); got == nil || got.Amount != 700 {
		t.Fatalf("expected the refreshed amount, got %+v", got)
	}

	fail = true
	c.refresh()
	if got := c.Price(); got != nil {
		t.Fatalf("expected a nil price after a failed fetch, got %+v", got)
	}
}

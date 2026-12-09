package handler

import (
	"context"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/rs/zerolog/log"
	"github.com/stripe/stripe-go/v78"
	stripePrice "github.com/stripe/stripe-go/v78/price"
)

const stripePriceRefreshInterval = time.Hour

// StripePrice is the subscription price that /api/status sends to the dashboard.
type StripePrice struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Interval string `json:"interval"`
}

type stripePriceGetter func(id string) (*stripe.Price, error)

// StripePriceCache keeps the price of STRIPE_PRICE_ID. A nil cache and a
// failed fetch both give a nil price, thus the dashboard shows no price.
type StripePriceCache struct {
	priceID string
	get     stripePriceGetter

	mu    sync.RWMutex
	price *StripePrice
}

// NewStripePriceCache returns nil when billing is off.
func NewStripePriceCache(cfg *config.Config) *StripePriceCache {
	if cfg.StripeSecretKey == "" || cfg.StripePriceID == "" {
		return nil
	}
	client := stripePrice.Client{B: stripe.GetBackend(stripe.APIBackend), Key: cfg.StripeSecretKey}
	return newStripePriceCache(cfg.StripePriceID, func(id string) (*stripe.Price, error) {
		return client.Get(id, nil)
	})
}

func newStripePriceCache(priceID string, get stripePriceGetter) *StripePriceCache {
	return &StripePriceCache{priceID: priceID, get: get}
}

// Start fetches the price now and again each hour, until ctx ends.
func (c *StripePriceCache) Start(ctx context.Context) {
	if c == nil {
		return
	}
	go func() {
		c.refresh()
		ticker := time.NewTicker(stripePriceRefreshInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.refresh()
			}
		}
	}()
}

func (c *StripePriceCache) refresh() {
	var next *StripePrice
	p, err := c.get(c.priceID)
	if err != nil {
		log.Warn().Err(err).Str("priceId", c.priceID).Msg("Cannot get the subscription price from Stripe")
	} else if p != nil {
		next = &StripePrice{Amount: p.UnitAmount, Currency: string(p.Currency)}
		if p.Recurring != nil {
			next.Interval = string(p.Recurring.Interval)
		}
	}
	c.mu.Lock()
	c.price = next
	c.mu.Unlock()
}

// Price returns the cached price, or nil.
func (c *StripePriceCache) Price() *StripePrice {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.price
}

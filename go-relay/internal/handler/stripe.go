package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	"github.com/stripe/stripe-go/v78"
	checkoutSession "github.com/stripe/stripe-go/v78/checkout/session"
	stripeCustomer "github.com/stripe/stripe-go/v78/customer"
	stripeSubscription "github.com/stripe/stripe-go/v78/subscription"
	"github.com/stripe/stripe-go/v78/webhook"
)

// checkoutAPI holds the Stripe calls of the checkout route, thus a test needs
// no network.
type checkoutAPI struct {
	// customerDeleted tells if Stripe has the customer as a deleted object.
	customerDeleted func(ctx context.Context, id string) (bool, error)
	newCustomer     func(ctx context.Context, user *model.User) (string, error)
	deleteCustomer  func(ctx context.Context, id string) error
	newSession      func(ctx context.Context, customerID string, userID int64) (string, error)
	// listSubscriptions gets the subscriptions of the customer that are not
	// cancelled.
	listSubscriptions subscriptionLister
}

func stripeCheckoutAPI(cfg *config.Config) checkoutAPI {
	return checkoutAPI{
		customerDeleted: func(ctx context.Context, id string) (bool, error) {
			params := &stripe.CustomerParams{}
			params.Context = ctx
			customer, err := stripeCustomer.Get(id, params)
			if err != nil {
				return false, err
			}
			return customer.Deleted, nil
		},
		newCustomer: func(ctx context.Context, user *model.User) (string, error) {
			params := &stripe.CustomerParams{
				Email: stripe.String(user.Email),
				Params: stripe.Params{
					Context: ctx,
					Metadata: map[string]string{
						"userId": fmt.Sprintf("%d", user.ID),
					},
				},
			}
			customer, err := stripeCustomer.New(params)
			if err != nil {
				return "", err
			}
			return customer.ID, nil
		},
		deleteCustomer: func(ctx context.Context, id string) error {
			params := &stripe.CustomerParams{}
			params.Context = ctx
			_, err := stripeCustomer.Del(id, params)
			return err
		},
		newSession: func(ctx context.Context, customerID string, userID int64) (string, error) {
			params := &stripe.CheckoutSessionParams{
				Customer:           stripe.String(customerID),
				PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
				LineItems: []*stripe.CheckoutSessionLineItemParams{
					{
						Price:    stripe.String(cfg.StripePriceID),
						Quantity: stripe.Int64(1),
					},
				},
				Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
				SuccessURL: stripe.String(cfg.FrontendURL + "/subscription-success?session_id={CHECKOUT_SESSION_ID}"),
				CancelURL:  stripe.String(cfg.FrontendURL + "/subscription-cancel"),
				Params: stripe.Params{
					Context: ctx,
					Metadata: map[string]string{
						"userId": fmt.Sprintf("%d", userID),
					},
				},
			}
			session, err := checkoutSession.New(params)
			if err != nil {
				return "", err
			}
			return session.URL, nil
		},
		listSubscriptions: listStripeSubscriptions,
	}
}

// pickBilledSubscription returns a subscription that Stripe bills or tries to
// bill: active, trialing or past_due. The result is nil when the customer has
// none. An incomplete subscription does not count, because its first payment
// failed and the customer must be able to try again.
func pickBilledSubscription(subs []subscriptionSnapshot) *subscriptionSnapshot {
	for i := range subs {
		switch subs[i].Status {
		case "active", "trialing", "past_due":
			return &subs[i]
		}
	}
	return nil
}

// errStripeUnavailable marks a Stripe call that gave no usable answer. The
// relay then knows nothing about the customer and must create nothing.
var errStripeUnavailable = errors.New("stripe gave no usable answer")

// isStripeNotFound tells if Stripe answered that it has no such object.
func isStripeNotFound(err error) bool {
	var stripeErr *stripe.Error
	return errors.As(err, &stripeErr) &&
		(stripeErr.HTTPStatusCode == http.StatusNotFound || stripeErr.Code == stripe.ErrorCodeResourceMissing)
}

// ensureStripeCustomer returns the Stripe customer of the account, and makes
// one when the account has none. user must be a new read of the row.
//
// A new customer replaces the stored one only when Stripe says that the
// stored one does not exist or is deleted. A timeout or a 5xx says nothing
// about the customer. A new customer in that case would take the account
// away from a customer that can have a paid subscription.
func ensureStripeCustomer(ctx context.Context, store model.UserStore, api checkoutAPI, user *model.User) (string, error) {
	stored := user.StripeCustomerID.String
	if stored != "" {
		deleted, err := api.customerDeleted(ctx, stored)
		switch {
		case err == nil && !deleted:
			return stored, nil
		case err == nil:
			log.Warn().Str("customerId", stored).Int64("userId", user.ID).Msg("The Stripe customer is deleted. The relay makes a new one")
		case isStripeNotFound(err):
			log.Warn().Str("customerId", stored).Int64("userId", user.ID).Msg("Stripe has no such customer. The relay makes a new one")
		default:
			return "", fmt.Errorf("%w: get customer %s: %v", errStripeUnavailable, stored, err)
		}
	}

	created, err := api.newCustomer(ctx, user)
	if err != nil {
		return "", fmt.Errorf("%w: create a customer: %v", errStripeUnavailable, err)
	}
	applied, err := store.SetStripeCustomerID(ctx, user.ID, stored, created)
	if err != nil {
		return "", fmt.Errorf("save the Stripe customer: %w", err)
	}
	if applied {
		return created, nil
	}

	// A different checkout request of this account stored its customer first.
	// Both requests must use that one, or a payment goes to a customer that
	// no account has.
	if err := api.deleteCustomer(ctx, created); err != nil {
		log.Warn().Err(err).Str("customerId", created).Int64("userId", user.ID).Msg("Cannot delete the unused Stripe customer")
	}
	row, err := store.FindByID(ctx, user.ID)
	if err != nil {
		return "", fmt.Errorf("read the account: %w", err)
	}
	if row == nil || row.StripeCustomerID.String == "" {
		return "", errors.New("the account has no Stripe customer after a parallel checkout request")
	}
	return row.StripeCustomerID.String, nil
}

// Billing is off when STRIPE_SECRET_KEY is empty, on each database backend.
func StripeRouter(db *database.DB, cfg *config.Config) chi.Router {
	return newStripeRouter(db, cfg, stripeCheckoutAPI(cfg))
}

func newStripeRouter(db *database.DB, cfg *config.Config, api checkoutAPI) chi.Router {
	r := chi.NewRouter()

	isDisabled := cfg.StripeSecretKey == ""

	if !isDisabled {
		stripe.Key = cfg.StripeSecretKey
	}

	r.Get("/status", func(w http.ResponseWriter, r *http.Request) {
		if isDisabled {
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"subscriptionStatus": "free",
				"message":            "Stripe is disabled in local mode",
			})
			return
		}

		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"subscriptionStatus": reqCtx.SubscriptionStatus,
		})
	})

	r.Post("/create-checkout-session", func(w http.ResponseWriter, r *http.Request) {
		if isDisabled {
			helpers.WriteError(w, http.StatusServiceUnavailable, "Stripe is not configured")
			return
		}

		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		cached, ok := reqCtx.User.(*model.User)
		if !ok || cached == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), stripeCheckoutTimeout)
		defer cancel()

		// The user of the request can come from the auth cache and can be old.
		// The status and the customer must be those of the row.
		user, err := db.UserStore().FindByID(ctx, cached.ID)
		if err != nil {
			log.Error().Err(err).Int64("userId", cached.ID).Msg("Failed to read the account for a checkout session")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to create checkout session")
			return
		}
		if user == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// A second subscription makes the customer pay two times.
		if user.GetSubscriptionStatus() == "active" {
			helpers.WriteError(w, http.StatusConflict, "This account has an active subscription. Use the billing portal to change it.")
			return
		}

		log.Info().Int64("userId", user.ID).Msg("Creating checkout session")

		customerId, err := ensureStripeCustomer(ctx, db.UserStore(), api, user)
		if errors.Is(err, errStripeUnavailable) {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Stripe did not answer for a checkout session")
			helpers.WriteError(w, http.StatusBadGateway, "The billing service did not answer. Try again in a minute.")
			return
		}
		if err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to get the Stripe customer")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to create checkout session")
			return
		}

		// The stored status can be different from Stripe: an admin can change
		// it, and past_due is not "active". Stripe is the authority, thus the
		// relay asks Stripe before it sells a second subscription.
		subs, err := api.listSubscriptions(ctx, customerId)
		if err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Stripe did not give the subscriptions for a checkout session")
			helpers.WriteError(w, http.StatusBadGateway, "The billing service did not answer. Try again in a minute.")
			return
		}
		if billed := pickBilledSubscription(subs); billed != nil {
			log.Warn().Int64("userId", user.ID).Str("subscriptionId", billed.ID).Str("stripeStatus", billed.Status).Str("storedStatus", user.GetSubscriptionStatus()).Msg("Checkout refused: Stripe has a subscription for this account")
			helpers.WriteError(w, http.StatusConflict, "This account has a subscription. Use the billing portal to change it.")
			return
		}

		url, err := api.newSession(ctx, customerId, user.ID)
		if err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to create checkout session")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to create checkout session")
			return
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]string{"url": url})
	})

	r.Post("/create-portal-session", func(w http.ResponseWriter, r *http.Request) {
		if isDisabled {
			helpers.WriteError(w, http.StatusServiceUnavailable, "Stripe is not configured")
			return
		}

		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		user, ok := reqCtx.User.(*model.User)
		if !ok || user == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		log.Info().Int64("userId", user.ID).Msg("Redirecting user to customer portal")

		if cfg.StripePortalURL != "" {
			helpers.WriteJSON(w, http.StatusOK, map[string]string{"url": cfg.StripePortalURL})
			return
		}
		helpers.WriteError(w, http.StatusServiceUnavailable, "Stripe portal URL not configured")
	})

	return r
}

func WebhookRouter(db *database.DB, cfg *config.Config) chi.Router {
	r := newWebhookRouter(db, cfg, fetchStripeSubscription, listStripeSubscriptions)
	if cfg.StripeSecretKey != "" {
		// The check must not delay or stop the start of the relay.
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), stripeFetchTimeout)
			defer cancel()
			checkStripeKey(ctx, probeStripeSubscriptionRead)
		}()
	}
	return r
}

// newWebhookRouter takes the functions that get subscriptions from Stripe,
// thus a test needs no network.
func newWebhookRouter(db *database.DB, cfg *config.Config, fetch subscriptionFetcher, list subscriptionLister) chi.Router {
	r := chi.NewRouter()

	isDisabled := cfg.StripeSecretKey == ""

	if !isDisabled {
		stripe.Key = cfg.StripeSecretKey
	}
	source := subscriptionSource{fetch: fetch, list: list}
	keyIsLive, keyModeKnown := stripeKeyMode(cfg.StripeSecretKey)

	r.Post("/stripe", func(w http.ResponseWriter, r *http.Request) {
		if isDisabled {
			helpers.WriteJSON(w, http.StatusOK, map[string]string{"received": "true"})
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Error().Err(err).Msg("Failed to read webhook body")
			helpers.WriteError(w, http.StatusBadRequest, "Failed to read request body")
			return
		}

		// The API version of the webhook endpoint can be newer than the
		// version that stripe-go pins. That is safe here: the relay reads only
		// IDs from the event, and gets the state from the Stripe API.
		event, err := webhook.ConstructEventWithOptions(body, r.Header.Get("Stripe-Signature"), cfg.StripeWebhookSecret, webhook.ConstructEventOptions{
			IgnoreAPIVersionMismatch: true,
		})
		if err != nil {
			log.Error().Err(err).Msg("Webhook signature verification failed")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "Webhook Error: %v", err)
			return
		}

		eventType := string(event.Type)
		isSubscriptionEvent := strings.HasPrefix(eventType, "customer.subscription.")
		isInvoiceEvent := eventType == "invoice.paid" || eventType == "invoice.payment_succeeded" || eventType == "invoice.payment_failed"

		var procErr error
		switch {
		case (isSubscriptionEvent || isInvoiceEvent) && keyModeKnown && event.Livemode != keyIsLive:
			// A key of the other mode cannot read the subscription of the
			// event. The answer of Stripe would be 404, which says nothing
			// about the subscription.
			reportStripeFault("livemode",
				"A Stripe event and STRIPE_SECRET_KEY are of different modes (live and test). The relay changed nothing. Set the secret key and the webhook secret of the same mode.",
				map[string]any{"eventId": event.ID, "eventType": eventType, "eventLivemode": event.Livemode, "keyLivemode": keyIsLive})
			procErr = errStripeModeMismatch
		case isSubscriptionEvent:
			procErr = handleSubscriptionEvent(r.Context(), db, source, event)
		case isInvoiceEvent:
			procErr = handleInvoiceEvent(r.Context(), db, source, event)
		default:
			log.Info().Str("eventType", eventType).Msg("Unhandled event type")
		}

		// 2xx tells Stripe that the event is done, also when the relay chose
		// to ignore it. Each other status, 4xx included, makes Stripe send the
		// event again for up to three days.
		switch {
		case procErr == nil:
			w.WriteHeader(http.StatusOK)
		case errors.Is(procErr, errStripePayload):
			// A retry sends the same bytes, thus the answer is 200.
			log.Error().Err(procErr).Str("eventId", event.ID).Str("eventType", eventType).Msg("Cannot parse the Stripe event. The relay ignores it")
			w.WriteHeader(http.StatusOK)
		default:
			log.Error().Err(procErr).Str("eventId", event.ID).Str("eventType", eventType).Msg("Failed to process the Stripe event")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to process webhook")
		}
	})

	return r
}

// errStripeModeMismatch marks an event of the mode that the secret key is
// not of.
var errStripeModeMismatch = errors.New("the Stripe event and the secret key are of different modes")

// stripeKeyMode tells if a Stripe secret key or restricted key is a live key.
// known is false for a prefix that the relay does not know.
func stripeKeyMode(key string) (live, known bool) {
	switch {
	case strings.HasPrefix(key, "sk_live_"), strings.HasPrefix(key, "rk_live_"):
		return true, true
	case strings.HasPrefix(key, "sk_test_"), strings.HasPrefix(key, "rk_test_"):
		return false, true
	}
	return false, false
}

// stripeFaultAlertCooldown limits the alerts of one kind of Stripe fault.
// Stripe sends each failed event again for three days, thus one fault can
// come many times. A test sets it to 0.
var stripeFaultAlertCooldown = time.Hour

// reportStripeFault logs a fault of the Stripe configuration and fires an
// alert. In each such case the relay changes no account. The log line comes
// each time, the alert one time in the cooldown for each kind.
func reportStripeFault(kind, message string, details map[string]any) {
	log.Error().Str("fault", kind).Fields(details).Msg(message)
	if stripeFaultAlertCooldown > 0 && !alerts.Track("stripe_config_fault:"+kind, 1, stripeFaultAlertCooldown, stripeFaultAlertCooldown) {
		return
	}
	alerts.Fire(alerts.Event{
		Type:     alerts.TypeStripeConfigFault,
		Severity: "critical",
		Message:  message,
		Details:  details,
	})
}

// isStripeKeyFault tells if Stripe refused the key (401) or the key has no
// permission for the call (403).
func isStripeKeyFault(err error) bool {
	var stripeErr *stripe.Error
	return errors.As(err, &stripeErr) &&
		(stripeErr.HTTPStatusCode == http.StatusUnauthorized || stripeErr.HTTPStatusCode == http.StatusForbidden)
}

// reportStripeKeyFault reports err when it is a key fault, and tells if it
// was one.
func reportStripeKeyFault(err error) bool {
	if !isStripeKeyFault(err) {
		return false
	}
	var stripeErr *stripe.Error
	errors.As(err, &stripeErr)
	message := "Stripe refused the read of subscriptions. No subscription change reaches the accounts. The Stripe key needs the permission Subscriptions: Read."
	if stripeErr.HTTPStatusCode == http.StatusUnauthorized {
		message = "Stripe refused STRIPE_SECRET_KEY. No subscription change reaches the accounts. Set a valid key. A restricted key needs the permission Subscriptions: Read."
	}
	reportStripeFault("key", message, map[string]any{"httpStatus": stripeErr.HTTPStatusCode, "stripeMessage": stripeErr.Msg})
	return true
}

// Results of checkStripeKey.
const (
	stripeKeyOK      = "ok"
	stripeKeyFault   = "fault"
	stripeKeyUnknown = "unknown"
)

// checkStripeKey makes one read of subscriptions, which needs the permission
// that each webhook event needs. A key fault gives an error log and an
// alert. A different error says nothing about the key, thus it gives a
// warning only.
func checkStripeKey(ctx context.Context, probe func(ctx context.Context) error) string {
	err := probe(ctx)
	switch {
	case err == nil:
		return stripeKeyOK
	case reportStripeKeyFault(err):
		return stripeKeyFault
	default:
		log.Warn().Err(err).Msg("Cannot check the Stripe key: Stripe did not answer. The relay does this check again only at the next start")
		return stripeKeyUnknown
	}
}

// probeStripeSubscriptionRead lists one subscription.
func probeStripeSubscriptionRead(ctx context.Context) error {
	params := &stripe.SubscriptionListParams{}
	params.Context = ctx
	params.Limit = stripe.Int64(1)
	params.Single = true
	it := stripeSubscription.List(params)
	it.Next()
	return it.Err()
}

// errStripePayload marks a signed event whose data object does not parse, or
// has no subscription ID where one is necessary.
var errStripePayload = errors.New("stripe event data does not parse")

// errStripeSubscriptionGone tells that Stripe has no subscription with the ID.
var errStripeSubscriptionGone = errors.New("stripe has no such subscription")

// stripeFetchTimeout limits the call to the Stripe API for one event. Stripe
// sends the event again when the relay answers 500.
const stripeFetchTimeout = 15 * time.Second

// stripeCheckoutTimeout limits the Stripe calls of one checkout request.
const stripeCheckoutTimeout = 30 * time.Second

// subscriptionSnapshot is the current state of one subscription at Stripe.
type subscriptionSnapshot struct {
	ID       string
	Customer string
	// Status is the Stripe status, with no mapping.
	Status string
	// PeriodEnd and EndedAt are Unix seconds, or 0 when Stripe gives none.
	PeriodEnd int64
	EndedAt   int64
	// Missing tells that Stripe has no subscription with the ID, and that the
	// state comes from a "deleted" event only.
	Missing bool
}

// subscriptionFetcher gets one subscription from the Stripe API. It returns
// errStripeSubscriptionGone when Stripe has no subscription with the ID.
type subscriptionFetcher func(ctx context.Context, id string) (*subscriptionSnapshot, error)

// subscriptionLister gets the subscriptions of one customer that are not
// cancelled.
type subscriptionLister func(ctx context.Context, customerID string) ([]subscriptionSnapshot, error)

// subscriptionSource holds the two reads of the Stripe API that an event
// needs.
type subscriptionSource struct {
	fetch subscriptionFetcher
	list  subscriptionLister
}

func snapshotOf(sub *stripe.Subscription) subscriptionSnapshot {
	snapshot := subscriptionSnapshot{
		ID:        sub.ID,
		Status:    string(sub.Status),
		PeriodEnd: sub.CurrentPeriodEnd,
		EndedAt:   sub.EndedAt,
	}
	if sub.Customer != nil {
		snapshot.Customer = sub.Customer.ID
	}
	return snapshot
}

// fetchStripeSubscription uses the API version that stripe-go pins, thus the
// fields have the shape that the library parses.
func fetchStripeSubscription(ctx context.Context, id string) (*subscriptionSnapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, stripeFetchTimeout)
	defer cancel()
	params := &stripe.SubscriptionParams{}
	params.Context = ctx
	sub, err := stripeSubscription.Get(id, params)
	if err != nil {
		if isStripeNotFound(err) {
			return nil, errStripeSubscriptionGone
		}
		return nil, err
	}
	snapshot := snapshotOf(sub)
	return &snapshot, nil
}

// listStripeSubscriptions gets the subscriptions of the customer. Without a
// status filter, Stripe gives each one that is not cancelled.
func listStripeSubscriptions(ctx context.Context, customerID string) ([]subscriptionSnapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, stripeFetchTimeout)
	defer cancel()
	params := &stripe.SubscriptionListParams{Customer: stripe.String(customerID)}
	params.Context = ctx
	params.Limit = stripe.Int64(100)
	var subs []subscriptionSnapshot
	it := stripeSubscription.List(params)
	for it.Next() {
		subs = append(subs, snapshotOf(it.Subscription()))
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	return subs, nil
}

// pickPaidSubscription returns a subscription that gives paid access and is
// not the one with the ID except. An active one comes before a trial. The
// result is nil when the customer has none.
func pickPaidSubscription(subs []subscriptionSnapshot, except string) *subscriptionSnapshot {
	for _, status := range []string{"active", "trialing"} {
		for i := range subs {
			if subs[i].ID != except && subs[i].ID != "" && subs[i].Status == status {
				return &subs[i]
			}
		}
	}
	return nil
}

// stripeRef reads the ID of a Stripe object. Stripe sends the ID as a string,
// or the full object with an "id" field.
type stripeRef string

func (r *stripeRef) UnmarshalJSON(data []byte) error {
	var id string
	if err := json.Unmarshal(data, &id); err == nil {
		*r = stripeRef(id)
		return nil
	}
	var object struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(data, &object); err != nil {
		return err
	}
	*r = stripeRef(object.ID)
	return nil
}

func handleSubscriptionEvent(ctx context.Context, db *database.DB, source subscriptionSource, event stripe.Event) error {
	var payload struct {
		ID       string    `json:"id"`
		Customer stripeRef `json:"customer"`
	}
	if event.Data == nil {
		return fmt.Errorf("%w: the event has no data", errStripePayload)
	}
	if err := json.Unmarshal(event.Data.Raw, &payload); err != nil {
		return fmt.Errorf("%w: %v", errStripePayload, err)
	}
	if payload.ID == "" {
		return fmt.Errorf("%w: the subscription has no ID", errStripePayload)
	}
	return source.sync(ctx, db, event, payload.ID, string(payload.Customer))
}

// handleInvoiceEvent reads only the subscription of the invoice. The status
// comes from the subscription: a failed first invoice leaves it incomplete,
// and a failed renewal makes it past_due.
func handleInvoiceEvent(ctx context.Context, db *database.DB, source subscriptionSource, event stripe.Event) error {
	// API versions before 2025-03-31 give "subscription". Later versions give
	// "parent.subscription_details.subscription".
	var payload struct {
		Customer     stripeRef `json:"customer"`
		Subscription stripeRef `json:"subscription"`
		Parent       struct {
			SubscriptionDetails struct {
				Subscription stripeRef `json:"subscription"`
			} `json:"subscription_details"`
		} `json:"parent"`
	}
	if event.Data == nil {
		return fmt.Errorf("%w: the event has no data", errStripePayload)
	}
	if err := json.Unmarshal(event.Data.Raw, &payload); err != nil {
		return fmt.Errorf("%w: %v", errStripePayload, err)
	}
	subscriptionID := string(payload.Subscription)
	if subscriptionID == "" {
		subscriptionID = string(payload.Parent.SubscriptionDetails.Subscription)
	}
	if subscriptionID == "" {
		// An invoice with no subscription is not for this product.
		return nil
	}
	return source.sync(ctx, db, event, subscriptionID, string(payload.Customer))
}

// subscriptionWriteAttempts limits the read-decide-write loop. A write fails
// to match only when a different event changed the row between the read and
// the write.
const subscriptionWriteAttempts = 3

// subscriptionSyncRounds limits the rounds of get and write for one event.
const subscriptionSyncRounds = 3

// sync gets the subscription of the event from Stripe and writes its state
// to the account of the customer. The state from the API is the current
// state. Thus the order of the events has no effect, and an event that comes
// again changes nothing. An error is a fault that a retry can repair: the
// Stripe API or the database did not answer, or the configuration is wrong.
//
// The guarded write protects only the time between the read of the row and
// the write. The answer of Stripe is older than both. A second event can get
// and write a newer state in that time, and this write would then put the
// older state back. Thus each write starts a new round: the relay gets the
// subscription that the account now tracks again, and the round writes only
// when the state is different. The last writer always compares with an
// answer that Stripe gave after its write. The compare includes the end of
// the period.
func (s subscriptionSource) sync(ctx context.Context, db *database.DB, event stripe.Event, subscriptionID, eventCustomer string) error {
	target := subscriptionID
	for round := 0; round < subscriptionSyncRounds; round++ {
		current, err := s.current(ctx, event, target, subscriptionID, eventCustomer)
		if err != nil {
			return err
		}
		written, err := s.write(ctx, db, event, current)
		if err != nil {
			return err
		}
		if written == "" {
			return nil
		}
		target = written
	}
	return fmt.Errorf("the state of subscription %s at Stripe changed after each of %d writes", target, subscriptionSyncRounds)
}

// current gets the state of the subscription id from Stripe. eventSubscription
// is the subscription that the event names.
func (s subscriptionSource) current(ctx context.Context, event stripe.Event, id, eventSubscription, eventCustomer string) (*subscriptionSnapshot, error) {
	current, err := s.fetch(ctx, id)
	switch {
	case errors.Is(err, errStripeSubscriptionGone):
		// Stripe keeps a cancelled subscription, thus "no such subscription"
		// is almost always a key of the wrong mode or of a different Stripe
		// account. Only the event that tells the end of this subscription
		// makes "cancelled" a safe conclusion.
		if id != eventSubscription || event.Type != "customer.subscription.deleted" {
			reportStripeFault("subscription_missing",
				"Stripe has no subscription with the ID of an event. The relay changed nothing. Make sure that STRIPE_SECRET_KEY is of the Stripe account and mode of the webhook endpoint.",
				map[string]any{"eventId": event.ID, "eventType": string(event.Type), "subscriptionId": id})
			return nil, fmt.Errorf("get subscription %s from Stripe: %w", id, err)
		}
		current = &subscriptionSnapshot{Customer: eventCustomer, Status: "canceled", Missing: true}
	case err != nil:
		reportStripeKeyFault(err)
		return nil, fmt.Errorf("get subscription %s from Stripe: %w", id, err)
	case current == nil:
		return nil, fmt.Errorf("get subscription %s from Stripe: no result", id)
	}
	current.ID = id
	if current.Customer == "" {
		current.Customer = eventCustomer
	}
	return current, nil
}

// write puts the state into the row of the customer. It returns the ID of
// the subscription that it wrote, or the empty string when it wrote nothing.
func (s subscriptionSource) write(ctx context.Context, db *database.DB, event stripe.Event, current *subscriptionSnapshot) (string, error) {
	store := db.UserStore()
	for attempt := 0; attempt < subscriptionWriteAttempts; attempt++ {
		user, err := store.FindByStripeCustomerID(ctx, current.Customer)
		if err != nil {
			return "", fmt.Errorf("find the user of customer %s: %w", current.Customer, err)
		}
		if user == nil {
			// The customer can be of a deleted account, or of a different
			// product on the same Stripe account. A retry cannot repair this.
			log.Warn().
				Str("eventId", event.ID).
				Str("eventType", string(event.Type)).
				Str("customerId", current.Customer).
				Msg("Ignoring Stripe event: no account has this customer")
			return "", nil
		}

		if current.Missing && user.SubscriptionID.String != current.ID {
			// The event tells the end of a subscription that Stripe does not
			// have and that the account never tracked. It says nothing about
			// the account.
			log.Info().
				Int64("userId", user.ID).
				Str("eventId", event.ID).
				Str("eventType", string(event.Type)).
				Str("subscriptionId", current.ID).
				Str("accountSubscriptionId", user.SubscriptionID.String).
				Msg("Ignoring Stripe event: Stripe does not have the subscription, and the account does not track it")
			return "", nil
		}

		state := current
		next, apply := decideSubscriptionState(user, current)
		replaced := false
		if user.SubscriptionID.String == current.ID && subscriptionHasEnded(next.Status.String) {
			// The tracked subscription ended. The customer can pay for a
			// second one, and no event of that one comes before its renewal.
			subs, err := s.list(ctx, current.Customer)
			if err != nil {
				reportStripeKeyFault(err)
				return "", fmt.Errorf("list the subscriptions of customer %s: %w", current.Customer, err)
			}
			if other := pickPaidSubscription(subs, current.ID); other != nil {
				state, replaced = other, true
				next, apply = subscriptionStateOf(other, nil), true
			}
		}
		if !apply {
			log.Info().
				Int64("userId", user.ID).
				Str("eventId", event.ID).
				Str("eventType", string(event.Type)).
				Str("subscriptionId", current.ID).
				Str("stripeStatus", current.Status).
				Str("accountSubscriptionId", user.SubscriptionID.String).
				Msg("Ignoring Stripe event: the account keeps its subscription state")
			return "", nil
		}
		if sameSubscriptionState(user, next) {
			return "", nil
		}

		applied, err := store.ApplySubscriptionState(ctx, user, next)
		if err != nil {
			return "", fmt.Errorf("update the subscription of user %d: %w", user.ID, err)
		}
		if applied {
			log.Info().
				Int64("userId", user.ID).
				Str("eventId", event.ID).
				Str("subscriptionId", state.ID).
				Str("status", next.Status.String).
				Str("stripeStatus", state.Status).
				Bool("replacedEndedSubscription", replaced).
				Msg("Updated the subscription from Stripe")
			// A change to a second paid subscription is no new subscription
			// for the operator when the account stays active.
			if !replaced || user.GetSubscriptionStatus() != next.Status.String {
				fireSubscriptionAlerts(user, next)
			}
			return state.ID, nil
		}
	}
	return "", fmt.Errorf("the subscription of customer %s changed during each of %d write attempts", current.Customer, subscriptionWriteAttempts)
}

// storedSubscriptionStatus maps a Stripe status to the stored status. Paid
// access is the stored status "active" only, and a trial has paid access.
// The relay stores each other status as Stripe gives it.
//
// past_due gives no paid access: the account goes to the free limits at the
// first failed renewal payment, while Stripe tries the payment again. This is
// the same as release 3.4.1 and is a product decision, not a fault. Stripe
// recommends to remove access only at unpaid or canceled. A period of grace
// needs a decision of the owner before a change here.
func storedSubscriptionStatus(stripeStatus string) string {
	if stripeStatus == "trialing" {
		return "active"
	}
	return stripeStatus
}

// subscriptionHasEnded tells if a stored status is one that Stripe does not
// bill and that gives no access.
func subscriptionHasEnded(status string) bool {
	return status == "canceled" || status == "incomplete_expired" || status == "unpaid"
}

// decideSubscriptionState returns the columns to write for the state that
// Stripe gave. It returns false when the state must change nothing.
//
// An account tracks one subscription, but a customer can have more than one.
// An account that tracks none takes the subscription of the event. If not, a
// different subscription replaces the tracked one only when it has not ended,
// and the tracked one has ended or is not active while the different one is.
// Thus an old subscription cannot take a paid one away.
//
// An operator can set an account to active in the admin panel with no
// subscription. Such an account tracks none and is active. It takes only a
// subscription that is active: a checkout that the user did not complete, or
// a subscription that ended, must not take the access that the operator gave.
func decideSubscriptionState(user *model.User, current *subscriptionSnapshot) (model.SubscriptionState, bool) {
	status := storedSubscriptionStatus(current.Status)
	trackedID := user.SubscriptionID.String
	trackedStatus := user.GetSubscriptionStatus()

	var storedEnd *model.SQLiteTime
	if trackedID == current.ID {
		storedEnd = user.SubscriptionEndsAt
	} else if trackedID == "" {
		if trackedStatus == "active" && status != "active" {
			return subscriptionStateOf(current, nil), false
		}
	} else {
		replace := subscriptionHasEnded(trackedStatus) || (status == "active" && trackedStatus != "active")
		if subscriptionHasEnded(status) || !replace {
			return subscriptionStateOf(current, nil), false
		}
	}
	return subscriptionStateOf(current, storedEnd), true
}

// subscriptionStateOf returns the columns for a state from Stripe. storedEnd
// is the end that the row has for this subscription. It stays when Stripe
// gives no end.
func subscriptionStateOf(current *subscriptionSnapshot, storedEnd *model.SQLiteTime) model.SubscriptionState {
	status := storedSubscriptionStatus(current.Status)
	next := model.SubscriptionState{
		Status:         sql.NullString{String: status, Valid: true},
		SubscriptionID: sql.NullString{String: current.ID, Valid: true},
		EndsAt:         storedEnd,
	}
	end := current.PeriodEnd
	if status == "canceled" && current.EndedAt > 0 {
		end = current.EndedAt
	}
	if end > 0 {
		next.EndsAt = &model.SQLiteTime{Time: time.Unix(end, 0), Valid: true}
	}
	return next
}

// sameSubscriptionState tells if the row already has the state. This is the
// case when Stripe sends an event again.
func sameSubscriptionState(user *model.User, next model.SubscriptionState) bool {
	if user.SubscriptionStatus != next.Status || user.SubscriptionID != next.SubscriptionID {
		return false
	}
	if user.SubscriptionEndsAt == nil || next.EndsAt == nil {
		return user.SubscriptionEndsAt == nil && next.EndsAt == nil
	}
	return user.SubscriptionEndsAt.Valid == next.EndsAt.Valid && user.SubscriptionEndsAt.Time.Equal(next.EndsAt.Time)
}

// fireSubscriptionAlerts fires an alert for a change of status. before is the
// row before the write. A write occurs only when the state changes, thus an
// event that comes again fires nothing.
//
// A subscription that becomes active again after past_due, unpaid or paused
// is not a new subscription, thus it fires no alert.
func fireSubscriptionAlerts(before *model.User, next model.SubscriptionState) {
	previous := ""
	if before.SubscriptionID.String == next.SubscriptionID.String {
		previous = before.GetSubscriptionStatus()
	}
	status := next.Status.String
	details := map[string]any{"userId": before.ID, "subscriptionId": next.SubscriptionID.String}
	unpaidNow := status == "past_due" || status == "unpaid"
	unpaidBefore := previous == "past_due" || previous == "unpaid"

	switch {
	case status == previous:
	case status == "active" && (unpaidBefore || previous == "paused"):
	case status == "active":
		alerts.Fire(alerts.Event{
			Type:     alerts.TypeNewSubscription,
			Severity: "info",
			Message:  "New subscription activated",
			Details:  details,
		})
	case status == "canceled":
		alerts.Fire(alerts.Event{
			Type:     alerts.TypeSubscriptionCancelled,
			Severity: "info",
			Message:  "Subscription cancelled",
			Details:  details,
		})
	case unpaidNow && !unpaidBefore:
		alerts.Fire(alerts.Event{
			Type:     alerts.TypeStripePaymentFailed,
			Severity: "warning",
			Message:  "Stripe payment failed. The subscription is now " + status,
			Details:  details,
		})
	}
}

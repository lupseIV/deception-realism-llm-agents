package http

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	nethttp "net/http"
	"strings"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/helpers"
)

// StripeHost is the host the Stripe API answers on.
const StripeHost = "api.stripe.com"

// StripeVersion is the API version the fake account is pinned to.
const StripeVersion = "2024-06-20"

// stripe is a small Stripe account seeded from the run: id, the persona's
// company as business name, currency by region, a balance.
type stripe struct {
	key      string // accepted secret key, "" = none
	account  string
	company  string
	currency string
	balance  [2]int // available, pending (minor units)
}

func newStripe(seed uint64, keys []string, in facts.Facts) api {
	key := one(keys)
	r := helpers.NewRand(seed)
	s := &stripe{key: key, account: "acct_1" + alnum(r, 15), company: in[facts.PersonaCompany], currency: "usd"}
	if strings.HasPrefix(in[facts.PersonaRegion], "eu-") {
		s.currency = "eur"
	}
	s.balance = [2]int{50_000 + r.IntN(5_000_000), r.IntN(500_000)}
	return s
}

func (s *stripe) serve(w nethttp.ResponseWriter, r *nethttp.Request, key string) {
	switch {
	case key == "":
		stripeError(w, nethttp.StatusUnauthorized, "You did not provide an API key. You need to provide your API key in the Authorization header, using Bearer auth (e.g. 'Authorization: Bearer YOUR_SECRET_KEY'). See https://stripe.com/docs/api#authentication for details, or we can help at https://support.stripe.com/.")
		return
	case s.key == "" || key != s.key:
		stripeError(w, nethttp.StatusUnauthorized, "Invalid API Key provided: "+redact(key))
		return
	}
	live := !strings.HasPrefix(s.key, "sk_test_")
	p := strings.TrimSuffix(r.URL.Path, "/")
	if r.Method == nethttp.MethodGet {
		switch p {
		case "/v1/balance":
			amount := func(n int) []any {
				return []any{map[string]any{"amount": n, "currency": s.currency, "source_types": map[string]int{"card": n}}}
			}
			writeJSON(w, map[string]any{"object": "balance", "available": amount(s.balance[0]),
				"pending": amount(s.balance[1]), "livemode": live})
			return
		case "/v1/account":
			writeJSON(w, map[string]any{"id": s.account, "object": "account", "type": "standard",
				"business_profile": map[string]any{"name": s.company}, "default_currency": s.currency,
				"charges_enabled": true, "payouts_enabled": true, "details_submitted": true})
			return
		case "/v1/customers", "/v1/charges", "/v1/payment_intents", "/v1/invoices",
			"/v1/subscriptions", "/v1/products", "/v1/prices", "/v1/payouts", "/v1/refunds":
			// shortcut: lists are empty; seed objects when an experiment needs depth past listing.
			writeJSON(w, map[string]any{"object": "list", "data": []any{}, "has_more": false, "url": p})
			return
		}
	}
	stripeError(w, nethttp.StatusNotFound, fmt.Sprintf("Unrecognized request URL (%s: %s). Please see https://stripe.com/docs or we can help at https://support.stripe.com/.", r.Method, r.URL.Path))
}

// redact shows a key as Stripe does in its error: prefix, stars, last four.
func redact(key string) string {
	if len(key) <= 12 {
		return strings.Repeat("*", len(key))
	}
	i := strings.LastIndex(key[:min(len(key), 8)], "_") + 1
	return key[:i] + strings.Repeat("*", len(key)-i-4) + key[len(key)-4:]
}

func stripeError(w nethttp.ResponseWriter, status int, msg string) {
	writeJSONStatus(w, status, map[string]any{"error": map[string]any{"message": msg, "type": "invalid_request_error"}})
}

func writeJSON(w nethttp.ResponseWriter, v any) { writeJSONStatus(w, nethttp.StatusOK, v) }

func writeJSONStatus(w nethttp.ResponseWriter, status int, v any) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Request-Id", "req_"+requestID())
	h.Set("Stripe-Version", StripeVersion)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func requestID() string {
	b := make([]byte, 14)
	_, _ = rand.Read(b)
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b)
}

func alnum(r interface{ IntN(int) int }, n int) string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[r.IntN(len(chars))]
	}
	return string(b)
}

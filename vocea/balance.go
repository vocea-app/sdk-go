package vocea

import (
	"context"
	"net/url"
	"strconv"
)

// BalanceService handles balance top-ups: the packages on sale, the checkout
// that buys one, and the transaction history.
//
// The user's current balance lives on UsersService.Balance.
type BalanceService struct {
	http *httpClient
}

// ListPackages returns the active top-up packages, cheapest first. This is the
// one public endpoint of the SDK: it answers without a valid API key.
func (s *BalanceService) ListPackages(ctx context.Context) ([]BalancePackage, error) {
	var out []BalancePackage
	return out, s.http.requestJSON(ctx, "GET", "/balance/packages", nil, nil, &out)
}

// Checkout starts the purchase of a package and returns the payment URL the
// user has to open. successURL overrides where the payment provider sends the
// user back after paying; leave it empty to use the platform's own page.
func (s *BalanceService) Checkout(ctx context.Context, packageID, successURL string) (*Checkout, error) {
	var params url.Values
	if successURL != "" {
		params = url.Values{"success_url": {successURL}}
	}
	var out Checkout
	return &out, s.http.requestJSON(ctx, "POST", "/balance/checkout", params, map[string]string{"package_id": packageID}, &out)
}

// ListTransactions returns the paginated history of balance movements, newest
// first. Pass an empty transactionType to get every type; the API caps limit
// at 100 per page.
func (s *BalanceService) ListTransactions(ctx context.Context, page, limit int, transactionType TransactionType) (*PaginatedResponse[BalanceTransaction], error) {
	p := url.Values{"page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(limit)}}
	if transactionType != "" {
		p.Set("type", string(transactionType))
	}
	var out PaginatedResponse[BalanceTransaction]
	return &out, s.http.requestJSON(ctx, "GET", "/balance/transactions", p, nil, &out)
}

// Referrals returns the referral dashboard: everyone the user brought in, what
// each has generated, and the commission share that applies.
func (s *BalanceService) Referrals(ctx context.Context) (*ReferralStats, error) {
	var out ReferralStats
	return &out, s.http.requestJSON(ctx, "GET", "/balance/referrals", nil, nil, &out)
}

// ReferralHistory returns the commission movements for one referee.
func (s *BalanceService) ReferralHistory(ctx context.Context, refereeID string) (*ReferralHistory, error) {
	var out ReferralHistory
	return &out, s.http.requestJSON(ctx, "GET", pathf("/balance/referrals/%s", refereeID), nil, nil, &out)
}

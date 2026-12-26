package eodhd

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// ErrNoUsage reports that EODHD's answer about the API key's usage can't be used. It
// never says what was wrong with it, since the answer also holds the name and email
// address of the account's owner.
var ErrNoUsage = errors.New("EODHD's answer about the API key's usage can't be used")

// Usage is how much of a day's requests the API key has used, by every program that
// uses it. EODHD's day ends at midnight GMT.
type Usage struct {
	// Requests is how many were used, and DailyLimit how many the plan has in a day. What
	// the owner bought on top isn't part of either.
	Requests, DailyLimit int
}

// Usage returns the usage on today. EODHD's usage endpoint costs none of the requests.
// Its answer counts only when it is about today and its numbers make sense: a
// positive limit and a use between none and the limit; anything else is ErrNoUsage. A
// redirect isn't followed, since the API key is in the request's URL.
func (c *Client) Usage(ctx context.Context, today kernel.Date) (Usage, error) {
	hc := *c.http
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	stay := Client{http: &hc, baseURL: c.baseURL, token: c.token}
	body, err := stay.get(ctx, "/api/user", url.Values{})
	if err != nil {
		return Usage{}, errors.Join(ErrNoUsage, err)
	}
	return parseUsage(body, today)
}

// parseUsage reads the day, its use and the limit from a usage response, and nothing else.
func parseUsage(body []byte, today kernel.Date) (Usage, error) {
	var r struct {
		Date  string      `json:"apiRequestsDate"`
		Used  json.Number `json:"apiRequests"`
		Limit json.Number `json:"dailyRateLimit"`
	}
	if json.Unmarshal(body, &r) != nil {
		return Usage{}, ErrNoUsage
	}
	used, usedErr := strconv.Atoi(r.Used.String())
	limit, limitErr := strconv.Atoi(r.Limit.String())
	if usedErr != nil || limitErr != nil || r.Date != today.String() || used < 0 || limit <= 0 || used > limit {
		return Usage{}, ErrNoUsage
	}
	return Usage{Requests: used, DailyLimit: limit}, nil
}

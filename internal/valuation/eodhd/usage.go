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
// The day its answer names is null before the key's first request, and an earlier one
// before the day's first: nothing is used today then, whatever number it gives, and the
// limit must be positive. About today it counts only when its numbers make sense, a
// positive limit and a use between none and the limit. Anything else is ErrNoUsage. A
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
		// Date is kept as it is written, which tells a null day from none.
		Date  json.RawMessage `json:"apiRequestsDate"`
		Used  json.Number     `json:"apiRequests"`
		Limit json.Number     `json:"dailyRateLimit"`
	}
	if json.Unmarshal(body, &r) != nil {
		return Usage{}, ErrNoUsage
	}
	limit, limitErr := strconv.Atoi(r.Limit.String())
	usedToday, dayErr := countsFor(r.Date, today)
	if limitErr != nil || limit <= 0 || dayErr != nil {
		return Usage{}, ErrNoUsage
	}
	if !usedToday {
		return Usage{DailyLimit: limit}, nil
	}
	used, usedErr := strconv.Atoi(r.Used.String())
	if usedErr != nil || used < 0 || used > limit {
		return Usage{}, ErrNoUsage
	}
	return Usage{Requests: used, DailyLimit: limit}, nil
}

// countsFor reads the day a usage answer names and says whether its use is today's,
// which it isn't when the day is null or earlier. A day that is later, missing or no
// day is ErrNoUsage.
func countsFor(day json.RawMessage, today kernel.Date) (bool, error) {
	if string(day) == "null" {
		return false, nil
	}
	var text string
	if json.Unmarshal(day, &text) != nil {
		return false, ErrNoUsage
	}
	on, err := kernel.ParseDate(text)
	if err != nil || on.After(today) {
		return false, ErrNoUsage
	}
	return on.Equal(today), nil
}

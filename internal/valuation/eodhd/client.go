// Package eodhd is the market-data adapter for EODHD (D-22, D-51): an HTTP
// client for EODHD's search and end-of-day APIs. It finds an instrument's
// listing by ISIN on the Warsaw Stock Exchange, the LSE, Xetra or Euronext,
// and fetches the end-of-day closes of a listing or of an index. The owner
// brings the API key. EODHD's JSON shape never leaves this package, and
// every number is parsed from its text, never through a float.
package eodhd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

const (
	// DefaultBaseURL is EODHD's API.
	DefaultBaseURL = "https://eodhd.com"
	// searchLimit is the most search results asked for: enough for every
	// listing of one ISIN.
	searchLimit = 50
	// userAgent names OpenFief instead of Go's default.
	userAgent = "openfief"
	// maxBodyBytes bounds a response: thirty years of daily closes are
	// about 1.2 MB.
	maxBodyBytes = 16 << 20
)

var (
	// ErrNotFound reports a ticker EODHD doesn't know (HTTP 404).
	ErrNotFound = errors.New("EODHD has no such ticker")
	// ErrUnexpectedStatus reports any other HTTP status than 200 or 404,
	// such as 401 for a wrong API key. ErrQuotaUsedUp and ErrTooManyRequests
	// are such statuses too.
	ErrUnexpectedStatus = errors.New("unexpected EODHD response status")
	// ErrQuotaUsedUp reports that the plan's requests of the day and any extra
	// ones are used up (HTTP 402): EODHD answers none until midnight GMT.
	ErrQuotaUsedUp = errors.New("EODHD's request limit for the day is used up")
	// ErrTooManyRequests reports too many requests in one minute (HTTP 429):
	// EODHD answers again after a pause.
	ErrTooManyRequests = errors.New("EODHD asks for a pause after too many requests in a minute")
	// ErrMalformedResponse reports a body that is not what EODHD documents.
	ErrMalformedResponse = errors.New("malformed EODHD response")
)

// Close is the end-of-day close of a listing or the closing level of an
// index on one date, exactly as EODHD reports it, in the listing's quote
// currency.
type Close struct {
	Date  kernel.Date
	Close kernel.Decimal
	// Volume is how many units were traded that day (D-273), nil when EODHD
	// has none that can be read, or adjusted it for a later split, which Close isn't.
	Volume *kernel.Quantity
}

// Client calls EODHD's API with the owner's API key.
type Client struct {
	http    *http.Client
	baseURL string
	token   string
}

// New returns a client that sends its requests with hc to baseURL, normally
// DefaultBaseURL, authenticated with the API key token. The caller owns hc:
// its timeout, transport and proxy (in a plugin, the egress proxy). The
// client reads no environment, and no error it returns contains the key.
func New(hc *http.Client, baseURL, token string) *Client {
	return &Client{http: hc, baseURL: baseURL, token: token}
}

// Listings returns the listings EODHD's search finds for isin, on any
// exchange; Pick chooses one. A search that finds nothing is empty.
func (c *Client) Listings(ctx context.Context, isin ledger.ISIN) ([]Listing, error) {
	return c.search(ctx, isin.String(), url.Values{})
}

// Search returns the listings EODHD's search finds for a ticker's code on
// exchange, such as "SYNT" on "XETRA", for proposing its ISIN (D-116);
// FindByCode chooses among them. A search that finds nothing is empty.
func (c *Client) Search(ctx context.Context, code, exchange string) ([]Listing, error) {
	return c.search(ctx, code, url.Values{"exchange": {exchange}})
}

// Find returns the listings EODHD's search finds for query, a ticker's code
// or an ISIN, on any exchange, for a quote (D-226); MatchQuery chooses among
// them. A search that finds nothing is empty.
func (c *Client) Find(ctx context.Context, query string) ([]Listing, error) {
	return c.search(ctx, query, url.Values{})
}

// Closes returns ticker's daily closes between the dates from and to, both
// inclusive, in date order. A zero from asks for the whole history EODHD has. Days
// without a positive close are left out. An unknown ticker is ErrNotFound.
func (c *Client) Closes(ctx context.Context, ticker string, from, to kernel.Date) ([]Close, error) {
	q := url.Values{"period": {"d"}, "order": {"a"}, "to": {to.String()}}
	if !from.IsZero() {
		q.Set("from", from.String())
	}
	body, err := c.get(ctx, "/api/eod/"+url.PathEscape(ticker), q)
	if err != nil {
		return nil, fmt.Errorf("EODHD closes of %s: %w", ticker, err)
	}
	closes, err := parseCloses(body)
	if err != nil {
		return nil, fmt.Errorf("EODHD closes of %s: %w", ticker, err)
	}
	return closes, nil
}

// search sends EODHD's search for query with the extra parameters q.
func (c *Client) search(ctx context.Context, query string, q url.Values) ([]Listing, error) {
	q.Set("limit", strconv.Itoa(searchLimit))
	body, err := c.get(ctx, "/api/search/"+url.PathEscape(query), q)
	if errors.Is(err, ErrNotFound) {
		return []Listing{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("EODHD search for %s: %w", query, err)
	}
	listings, err := parseListings(body)
	if err != nil {
		return nil, fmt.Errorf("EODHD search for %s: %w", query, err)
	}
	return listings, nil
}

// get sends a GET for path with query plus the API key and JSON format, and
// returns the body of a 200. The API key is in the URL, so a transport
// error is returned without it.
func (c *Client) get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	query.Set("api_token", c.token)
	query.Set("fmt", "json")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path+"?"+query.Encode(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", withoutURL(err))
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, withoutURL(err)
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	closeErr := resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, ErrNotFound
	case resp.StatusCode != http.StatusOK:
		return nil, refusal(resp.StatusCode)
	case readErr != nil:
		return nil, fmt.Errorf("read response: %w", readErr)
	case closeErr != nil:
		return nil, fmt.Errorf("close response: %w", closeErr)
	}
	return body, nil
}

// refusal is the error of a response with status, which is neither 200 nor 404.
func refusal(status int) error {
	err := fmt.Errorf("%w: %d", ErrUnexpectedStatus, status)
	switch status {
	case http.StatusPaymentRequired:
		return fmt.Errorf("%w: %w", ErrQuotaUsedUp, err)
	case http.StatusTooManyRequests:
		return fmt.Errorf("%w: %w", ErrTooManyRequests, err)
	}
	return err
}

// withoutURL returns err without the request URL a *url.Error carries,
// which holds the API key.
func withoutURL(err error) error {
	if ue, ok := errors.AsType[*url.Error](err); ok {
		return fmt.Errorf("%s request: %w", ue.Op, ue.Err)
	}
	return err
}

// parseListings maps a search response: an array of results whose field
// names are capitalized, such as {"Code": "SYNT", "Exchange": "XETRA",
// "Currency": "EUR", "ISIN": "..."}. A result without a valid ISIN, such
// as a fuzzy match on the name, is left out.
func parseListings(body []byte) ([]Listing, error) {
	var results []map[string]json.RawMessage
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMalformedResponse, err)
	}
	out := make([]Listing, 0, len(results))
	for _, r := range results {
		isin, err := ledger.ParseISIN(text(r["ISIN"]))
		if err != nil {
			continue
		}
		out = append(out, Listing{ISIN: isin, Code: text(r["Code"]), Exchange: text(r["Exchange"]), Currency: text(r["Currency"]), Name: text(r["Name"])})
	}
	return out, nil
}

// text is a JSON string's value, or "" for null, a missing field or any
// other JSON value.
func text(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

// bar is one day of EODHD's end-of-day API. Close is kept as the number's
// text, so that no price ever passes through a float; adjusted_close,
// which back-adjusts for splits and dividends, only tells whether the day's
// volume fits its close (volume). Those two may be anything at all: what isn't a number
// takes the day's volume away and never its close.
type bar struct {
	Date          string          `json:"date"`
	Close         json.Number     `json:"close"`
	AdjustedClose json.RawMessage `json:"adjusted_close"` //nolint:tagliatelle // EODHD's own name
	Volume        json.RawMessage `json:"volume"`
}

// volume returns the units traded on the day with the close closing, or nil when
// they aren't known in the units that close prices. EODHD adjusts a volume for
// every split after its day and never the close, so before a 2-for-1 split the
// two multiplied are twice the day's turnover. EODHD doesn't say here when a
// split was, but adjusted_close differs from the close by its ratio, and by the
// dividends since: a day on which the two differ by the ratio of a 5-for-4 split
// or more has no volume, nor has one without an adjusted_close, or with either of the
// two unreadable.
func (b *bar) volume(closing kernel.Decimal) *kernel.Quantity {
	v, err := kernel.ParseQuantity(number(b.Volume))
	if err != nil || v.Sign() < 0 {
		return nil
	}
	adjusted, err := kernel.ParseDecimal(number(b.AdjustedClose))
	if err != nil || splitSince(closing, adjusted) {
		return nil
	}
	return &v
}

// number is a JSON number's text, also of one written as a string, or "" for null, a
// missing field or any other JSON value.
func number(raw json.RawMessage) string {
	var n json.Number
	if json.Unmarshal(raw, &n) != nil {
		return ""
	}
	return n.String()
}

// splitSince reports whether closing and adjusted, the same day's close and
// adjusted close, differ by the ratio 5 to 4 or more, either way.
func splitSince(closing, adjusted kernel.Decimal) bool {
	const more, less = 5, 4
	five, four := kernel.NewDecimal(more, 0), kernel.NewDecimal(less, 0)
	return adjusted.Mul(five).Cmp(closing.Mul(four)) <= 0 || adjusted.Mul(four).Cmp(closing.Mul(five)) >= 0
}

// parseCloses maps an end-of-day response, sorted by date. A day whose
// close is null or not positive, which EODHD reports for days without
// trading, is left out.
func parseCloses(body []byte) ([]Close, error) {
	var bars []bar
	if err := json.Unmarshal(body, &bars); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMalformedResponse, err)
	}
	out := make([]Close, 0, len(bars))
	for _, b := range bars {
		on, err := kernel.ParseDate(b.Date)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrMalformedResponse, err)
		}
		if b.Close == "" {
			continue
		}
		closing, err := kernel.ParseDecimal(b.Close.String())
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrMalformedResponse, on, err)
		}
		if closing.Sign() <= 0 {
			continue
		}
		out = append(out, Close{Date: on, Close: closing, Volume: b.volume(closing)})
	}
	slices.SortStableFunc(out, func(a, b Close) int { return a.Date.Compare(b.Date) })
	return out, nil
}

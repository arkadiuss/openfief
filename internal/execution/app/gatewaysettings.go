package app

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrSettings reports that some of the gateway's durations conflict, so that it takes and
// sends nothing new until they are mended.
var ErrSettings = errors.New("the gateway's settings conflict")

// Setting names one of the gateway's durations, one of the install's with the variable that
// sets it.
type Setting string

// The gateway's durations. The owner sets SettingStale and SettingConfirm, and the broker's
// connection states SettingLag. The others are the install's.
const (
	SettingCallTimeout Setting = "call timeout (OPENFIEF_GATEWAY_CALL_TIMEOUT)"
	SettingSettle      Setting = "wait before an unanswered order is looked up (OPENFIEF_GATEWAY_SETTLE)"
	SettingEvery       Setting = "time between comparisons (OPENFIEF_GATEWAY_COMPARE_EVERY)"
	SettingLag         Setting = "lag of the broker's lists"
	SettingInFlight    Setting = "allowance for a fill in flight (OPENFIEF_GATEWAY_IN_FLIGHT)"
	SettingStale       Setting = "age at which a comparison is stale"
	SettingConfirm     Setting = "time before a difference suspends"
)

// The bounds of the durations, besides those they set each other (GatewayParams.Fit).
const (
	minCall, maxCall = time.Second, time.Minute
	// minSettle is a safety limit: an order looked up too early is taken for one that
	// never arrived, and placed a second time.
	minSettle, maxSettle = 10 * time.Second, 10 * time.Minute
	minLag, maxLag       = time.Second, time.Hour
	minEvery             = time.Minute
	oneDay               = 24 * time.Hour
	maxConfirm           = 7 * oneDay
)

// Given is a setting with its value.
type Given struct {
	Setting Setting
	Value   time.Duration
}

// Conflict is a duration the gateway can't work with as it was set.
type Conflict struct {
	Given

	// Text is what was set when it is no duration at all, with a zero Value.
	Text string
	// Least and Most are what it may be.
	Least, Most time.Duration
	// With are the settings, at the values used, whose sum is the limit it breaks: none
	// when that is a fixed one.
	With []Given
	// Used is what the gateway works with instead: the nearest value allowed, or the
	// default for a Text.
	Used time.Duration
}

// String says what was set, what it conflicts with and what is used.
func (c *Conflict) String() string {
	if c.Text != "" {
		return fmt.Sprintf("the %s is %q, which is no duration: %s is used", c.Setting, c.Text, c.Used)
	}
	if len(c.With) == 0 {
		return fmt.Sprintf("the %s is %s, and may be from %s to %s: %s is used", c.Setting, c.Value, c.Least, c.Most, c.Used)
	}
	with := make([]string, len(c.With))
	for i, w := range c.With {
		with[i] = fmt.Sprintf("the %s of %s", w.Setting, w.Value)
	}
	return fmt.Sprintf("the %s is %s, which is less than %s: %s is used", c.Setting, c.Value, strings.Join(with, " and "), c.Used)
}

// bound is what one duration may be.
type bound struct {
	setting     Setting
	value       *time.Duration
	least, most time.Duration
	// above are the settings whose sum is another least value.
	above []Setting
}

// Fit returns the durations the gateway works with, each the nearest to what p has that fits
// the others, and what had to be changed for it. A setting that conflicts never keeps the
// gateway from running, since the orders open at the broker still have to be cancelled and
// booked: it takes and sends nothing new instead (Freshness). Where one of the owner's
// durations conflicts with the install's, the owner's gives way. The settings refuse what
// Fit has to change (D-286). A lag of 0 is read as the least one, and conflicts with nothing.
func (p GatewayParams) Fit() (GatewayParams, []Conflict) {
	late := []Setting{SettingCallTimeout, SettingSettle, SettingLag}
	used := map[Setting]time.Duration{}
	if p.Lag == 0 {
		// A connection whose broker's lists are never behind says so, which is no mistake.
		p.Lag = minLag
	}
	var out []Conflict
	// Each comes after those it depends on. The most those can be is below its own most.
	for _, b := range []bound{
		{setting: SettingCallTimeout, value: &p.CallTimeout, least: minCall, most: maxCall},
		{setting: SettingSettle, value: &p.Settle, least: minSettle, most: maxSettle},
		{setting: SettingLag, value: &p.Lag, least: minLag, most: maxLag},
		{setting: SettingEvery, value: &p.Every, least: minEvery, most: oneDay},
		// What a call, the broker's lists and an order on its way can make look like a
		// difference has to be over before one counts.
		{setting: SettingInFlight, value: &p.Patience.InFlight, most: oneDay, above: late},
		{setting: SettingConfirm, value: &p.Patience.Confirm, most: maxConfirm, above: late},
		{setting: SettingStale, value: &p.Stale, most: oneDay, above: []Setting{SettingEvery}},
	} {
		if c := b.fit(used, p.Unread[b.setting]); c != nil {
			out = append(out, *c)
		}
		used[b.setting] = *b.value
	}
	return p, out
}

// fit makes the duration the nearest it may be, and returns how it conflicts, nil when it
// doesn't, nor was set to text.
func (b *bound) fit(used map[Setting]time.Duration, text string) *Conflict {
	c := &Conflict{Given: Given{Setting: b.setting, Value: *b.value}, Text: text, Least: b.least, Most: b.most}
	with := make([]Given, len(b.above))
	for i, s := range b.above {
		with[i] = Given{Setting: s, Value: used[s]}
		c.Least += used[s]
	}
	c.Used = min(max(*b.value, c.Least), c.Most)
	if c.Used == *b.value && text == "" {
		return nil
	}
	if text != "" {
		c.Value = 0
	} else if *b.value < c.Least {
		c.With = with
	}
	*b.value = c.Used
	return c
}

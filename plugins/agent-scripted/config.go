package main

import (
	"errors"
	"regexp"
	"slices"

	"github.com/arkadiuss/openfief/plugins/agent-scripted/script"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// The errors of a config the manifest's schema doesn't allow.
var (
	errBadScript   = errors.New("config: script names none of the scripts")
	errBadUnlisted = errors.New("config: unlisted needs an isin, a symbol and a limitPrice above zero")
)

var priceForm = regexp.MustCompile(`^\d{1,12}(\.\d{1,12})?$`)

// rawConfig is OPENFIEF_CONFIG, as the manifest's schema has it.
type rawConfig struct {
	Script          string       `json:"script"`
	LowTurnoverISIN string       `json:"lowTurnoverIsin"`
	Unlisted        *rawUnlisted `json:"unlisted"`
}

// rawUnlisted is an instrument the fief may not buy.
type rawUnlisted struct {
	ISIN       string `json:"isin"`
	Symbol     string `json:"symbol"`
	LimitPrice string `json:"limitPrice"`
}

// parse returns the config. The operator has held it to the schema already.
func (r *rawConfig) parse() (*script.Config, error) {
	cfg := &script.Config{Script: script.Name(r.Script), LowTurnoverISIN: r.LowTurnoverISIN}
	if !slices.Contains(script.Names(), cfg.Script) {
		return nil, errBadScript
	}
	if u := r.Unlisted; u != nil {
		if u.ISIN == "" || u.Symbol == "" || !priceForm.MatchString(u.LimitPrice) {
			return nil, errBadUnlisted
		}
		cfg.Unlisted = &script.Unlisted{Instrument: &agentv1.Instrument{Isin: u.ISIN, Symbol: u.Symbol}, LimitPrice: u.LimitPrice}
	}
	return cfg, nil
}

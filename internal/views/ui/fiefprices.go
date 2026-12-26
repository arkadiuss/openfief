package ui

import (
	"cmp"
	"net/http"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// fiefPriceSource says how the closes of what fiefs may trade reach the core.
type fiefPriceSource struct {
	// Asked reports that a market-data connector is told what fiefs may trade.
	Asked bool
	// Says is why there may be no price, and what the owner can do.
	Says string
}

// fiefPriceSourceOf reads from the installed plugins whether one may be told what fiefs may
// trade (D-123), and says what is missing when none may.
func fiefPriceSourceOf(plugins []*viewsv1.Plugin) fiefPriceSource {
	var asks, asksBoth, marketData string
	for _, p := range plugins {
		switch {
		case p.GetFiefInstruments():
			return fiefPriceSource{Asked: true, Says: "Each sync of " + p.GetInstance() + " asks for their closes. The plugins page says why one brought none."}
		case p.GetRequestedFiefInstruments() && p.GetMarketData():
			asks = cmp.Or(asks, p.GetInstance())
		case p.GetRequestedFiefInstruments():
			asksBoth = cmp.Or(asksBoth, p.GetInstance())
		case (p.GetMarketData() || p.GetRequestedMarketData()) && marketData == "":
			marketData = p.GetInstance()
		}
	}
	return fiefPriceGap(asks, asksBoth, marketData)
}

// fiefPriceGap says what is missing while no connector is told what fiefs may trade: the
// grant's approval for asks, or that and the one for holdings for asksBoth, a newer version
// of marketData, or a connector at all. Each is an instance, empty for none.
func fiefPriceGap(asks, asksBoth, marketData string) fiefPriceSource {
	switch {
	case asks != "":
		return fiefPriceSource{Says: "You haven't approved that " + asks + " is told what your fiefs may trade, so it isn't asked for their closes. Approve fiefInstruments in its PluginGrant to get them."}
	case asksBoth != "":
		return fiefPriceSource{Says: "You haven't approved that " + asksBoth + " is told what you hold and what your fiefs may trade, so it isn't asked for their closes. Approve both marketData and fiefInstruments in its PluginGrant to get them."}
	case marketData != "":
		return fiefPriceSource{Says: "The installed version of " + marketData + " doesn't ask to be told what your fiefs may trade, so it isn't asked for their closes. Upgrade it with the openfief command-line tool, which shows that part for you to approve."}
	}
	return fiefPriceSource{Says: "No market-data connector is installed, so nothing asks for their closes. Install one with the openfief command-line tool."}
}

// fiefPrices reads how the closes of what fiefs may trade reach the core. A core that can't
// list its plugins now leaves that open, which Says says.
func (s *server) fiefPrices(r *http.Request, sess session) fiefPriceSource {
	got, err := s.read.ListPlugins(r.Context(), bearer(&viewsv1.ListPluginsRequest{}, sess))
	if err != nil {
		s.log.WarnContext(r.Context(), "listing the plugins for the prices of a fief", "code", connect.CodeOf(err).String())
		return fiefPriceSource{Says: "OpenFief can't read the installed plugins now, so it can't say whether one is asked for their closes."}
	}
	return fiefPriceSourceOf(got.Msg.GetPlugins())
}

// unpriced reports whether an instrument the fief may trade has no price.
func unpriced(f *viewsv1.Fief) bool {
	for _, t := range f.GetTradable() {
		if !t.GetPriced() {
			return true
		}
	}
	return false
}

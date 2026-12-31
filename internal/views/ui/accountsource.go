package ui

import (
	"cmp"
	"net/http"
	"net/url"
	"slices"
	"strings"

	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// noSource is the posted choice of an account that nothing feeds yet.
const noSource = "none"

// createAccountWords is the button that creates an account with no step after it.
const createAccountWords = "Create account"

// accountSource is a choice of where a new account's data comes from (D-314):
// an installed connector and an institution it books for.
type accountSource struct {
	// Value is what the form posts: "instance/institution".
	Value, Instance string
	// Name is the institution's, and How a sentence on how its data arrives.
	Name, How string
	// Button names the step that follows creating the account.
	Button string
}

// knownSource is what the pages say of an institution's data, by its ID, until
// connectors declare it themselves.
type knownSource struct {
	Name, How, Way, Button string
}

// knownSources are the institutions the first-party connectors book for.
func knownSources() map[string]knownSource {
	return map[string]knownSource{
		bondInstitution: {
			Name: "Polish treasury bonds", Way: feedLots, Button: "Create account and add its lots",
			How: "You paste your bonds from the bond service or enter them by hand. OpenFief values them.",
		},
		"xtb": {
			Name: "XTB", Way: feedFiles, Button: "Create account and upload a statement",
			How: "You upload statement files you export from xStation.",
		},
		syncedInstitution: {
			Name: "Interactive Brokers", Way: feedSync, Button: createAccountWords,
			How: "It syncs by itself. You can also upload a Flex statement.",
		},
	}
}

// accountSources returns a choice for each institution that a connector of
// plugins books for, in the order of their names, but those that no account is
// at. One that also brings market data is a choice like any other.
func accountSources(plugins []*viewsv1.Plugin) []accountSource {
	known := knownSources()
	var out []accountSource
	for _, p := range plugins {
		if !isConnector(p) {
			continue
		}
		for _, id := range p.GetApprovedInstitutions() {
			if slices.Contains(accountlessInstitutions(), id) {
				continue
			}
			k := known[id]
			out = append(out, accountSource{
				Value: p.GetInstance() + "/" + id, Instance: p.GetInstance(), Name: cmp.Or(k.Name, id),
				How: cmp.Or(k.How, "This connector brings its data in."), Button: cmp.Or(k.Button, createAccountWords),
			})
		}
	}
	slices.SortStableFunc(out, func(a, b accountSource) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.Instance, b.Instance))
	})
	return out
}

// accountlessInstitutions are what the first-party connectors of exchange rates
// and prices book for, which no account is at.
func accountlessInstitutions() []string {
	return []string{"nbp", "eodhd"}
}

// isConnector reports whether p is a connector, or asks to be one.
func isConnector(p *viewsv1.Plugin) bool {
	return slices.Contains(p.GetCapabilities(), connectorCapability) || slices.Contains(p.GetRequestedCapabilities(), connectorCapability)
}

// chosenSource fills req's connector instance and institution from the posted
// choice of a source. A picked broker account, which names both itself, wins
// over it, and so does a form without the choice.
func chosenSource(r *http.Request, req *ingestv1.CreateAccountRequest) {
	source := r.PostFormValue("source")
	if source == "" {
		return
	}
	if req.GetBrokerAccount() != "" {
		req.Institution = ""
		return
	}
	if source == noSource {
		req.ConnectorInstance = ""
		return
	}
	req.ConnectorInstance, req.Institution, _ = strings.Cut(source, "/")
}

// afterCreating is where the owner goes once account was created from a posted
// source or a picked broker account: to the entry its data needs, or to next
// when nothing is entered by hand or no connector instance was chosen, without
// which the core takes no entry.
func afterCreating(account *ingestv1.Account, instance, next string) string {
	if instance == "" {
		return next
	}
	return cmp.Or(firstEntry(account.GetId(), knownSources()[account.GetInstitution()].Way), next)
}

// firstEntry is the form that brings the account id its first data when that
// arrives by hand, empty when it doesn't.
func firstEntry(id, way string) string {
	at := "/accounts/" + url.PathEscape(id)
	switch way {
	case feedLots:
		return at + "?" + url.Values{tabParam: {tabLots}}.Encode() + "#bond-lot-title"
	case feedFiles:
		return at + "#upload"
	}
	return ""
}

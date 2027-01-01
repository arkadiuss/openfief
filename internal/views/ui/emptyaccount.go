package ui

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"connectrpc.com/connect"

	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// How an account's data arrives (D-314).
const (
	feedNone  = "none"
	feedLots  = "lots"
	feedFiles = "files"
	feedSync  = "sync"
	// feedSeveral is an account whose lots or files the core refuses, since more
	// than one connector instance is bound to it.
	feedSeveral = "several"
	// feedMissing is an account whose connector isn't installed, feedUnapproved
	// one whose connector waits for the owner's approval, feedStarting one whose
	// connector starts, as after each install, upgrade and restart, and
	// feedStopped one whose connector doesn't run for another reason.
	feedMissing    = "missing"
	feedUnapproved = "unapproved"
	feedStarting   = "starting"
	feedStopped    = "stopped"
)

// syncedInstitution is the institution whose connector takes statement files
// and also syncs by itself.
const syncedInstitution = "ibkr"

// syncStartedParam is the account page's query after its "Sync now": when the
// sync was started, RFC 3339.
const syncStartedParam = "syncing"

// syncShownFor is how long the page says that a sync the owner started runs
// when no attempt of it was recorded: one that couldn't be planned leaves none.
const syncShownFor = 10 * time.Minute

// accountFeed is how the data of an account without any arrives, and how far it
// got: what its first step depends on.
type accountFeed struct {
	Way string
	// Ready says that the core takes a statement file for it now, with feedFiles.
	Ready bool
	// Bonds says that lots, not files, are what the core refuses, with
	// feedSeveral.
	Bonds bool
	// Connector is the instance that syncs the account, with feedSync, or that
	// doesn't run, with feedMissing, feedUnapproved, feedStarting and
	// feedStopped.
	Connector string
	// Syncs says that another connector can feed the account beside the missing
	// one, with feedMissing: only one that syncs works with two.
	Syncs bool
	// Diagnosable says that the plugins page has the command that shows what
	// keeps the connector from starting, with feedStarting.
	Diagnosable bool
	// Due is when its first sync is due, empty when nobody can say.
	Due string
	// Failing says that its latest sync failed, and Synced when one last went
	// through without bringing this account anything.
	Failing bool
	Synced  string
	// Started says that a sync the owner just started still runs.
	Started bool
}

// feedOf returns how the data of an account at institution arrives, from the
// connector instances bound to it and the installed plugins, whether the core
// takes statement files for it, and the syncs' statuses. A nil installed is a
// core that can't say. An institution the pages don't know takes files when the
// core says so, and is taken to sync otherwise.
func feedOf(institution string, bound []string, installed []*viewsv1.Plugin, files bool, statuses []*viewsv1.SyncStatus, now time.Time) accountFeed {
	way := knownSources()[institution].Way
	syncs := way == feedSync || way == "" && !files
	switch {
	case len(bound) == 0:
		return accountFeed{Way: feedNone}
	case !syncs && len(bound) > 1:
		return accountFeed{Way: feedSeveral, Bonds: way == feedLots}
	}
	feeding := feedingConnector(bound, installed)
	switch {
	case feeding.Way != "":
		feeding.Syncs = feeding.Way == feedMissing && way == feedSync
		return feeding
	case syncs:
		return syncFeed(feeding.Connector, statuses, now)
	case way == feedLots:
		return accountFeed{Way: feedLots}
	}
	return accountFeed{Way: feedFiles, Ready: files}
}

// feedingConnector returns the instance of bound that feeds an account: the
// first that runs, else the first installed, else the first. The way is
// feedMissing, feedUnapproved, feedStarting or feedStopped when it doesn't run,
// and empty when it does or installed is nil.
func feedingConnector(bound []string, installed []*viewsv1.Plugin) accountFeed {
	if installed == nil {
		return accountFeed{Connector: bound[0]}
	}
	out := accountFeed{Way: feedMissing, Connector: bound[0]}
	for _, instance := range bound {
		i := slices.IndexFunc(installed, func(p *viewsv1.Plugin) bool { return p.GetInstance() == instance })
		switch {
		case i < 0:
		case installed[i].GetReady():
			return accountFeed{Connector: instance}
		case out.Way != feedMissing:
		case waitsForApproval(installed[i]):
			out = accountFeed{Way: feedUnapproved, Connector: instance}
		case starts(installed[i]):
			out = accountFeed{Way: feedStarting, Connector: instance, Diagnosable: pluginStatusOf(installed[i]).Command != ""}
		default:
			out = accountFeed{Way: feedStopped, Connector: instance}
		}
	}
	return out
}

// syncFeed returns how far the syncs of the connector instance got.
func syncFeed(instance string, statuses []*viewsv1.SyncStatus, now time.Time) accountFeed {
	f := accountFeed{Way: feedSync, Connector: instance, Due: nextSync([]string{instance}, statuses, now)}
	st := syncStatusOf(instance, statuses)
	f.Failing = st.GetFailures() > 0
	if at, err := time.Parse(time.RFC3339, st.GetLastSuccessAt()); err == nil {
		f.Synced = when(at)
	}
	return f
}

// syncStatusOf returns the status of the connector instance, nil without one.
func syncStatusOf(instance string, statuses []*viewsv1.SyncStatus) *viewsv1.SyncStatus {
	i := slices.IndexFunc(statuses, func(st *viewsv1.SyncStatus) bool { return st.GetConnectorInstance() == instance })
	if i < 0 {
		return nil
	}
	return statuses[i]
}

// syncRuns reports whether the sync that the owner started at started, as the
// page's address says, still runs: no attempt has ended since, and it started
// no longer than syncShownFor ago.
func syncRuns(started string, st *viewsv1.SyncStatus, now time.Time) bool {
	from, err := time.Parse(time.RFC3339, started)
	if err != nil || from.After(now) || now.Sub(from) >= syncShownFor {
		return false
	}
	ended, err := time.Parse(time.RFC3339, st.GetLastAttemptAt())
	return err != nil || ended.Before(from)
}

// installedPlugins returns the installed plugins, nil when the core can't read
// its cluster.
func (s *server) installedPlugins(r *http.Request, sess session) ([]*viewsv1.Plugin, error) {
	got, err := s.read.ListPlugins(r.Context(), bearer(&viewsv1.ListPluginsRequest{}, sess))
	if connect.CodeOf(err) == connect.CodeUnavailable {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ListPlugins: %w", err)
	}
	// None installed is an answer, not a core that can't say.
	return append([]*viewsv1.Plugin{}, got.Msg.GetPlugins()...), nil
}

// emptyFeed adds to data how the account's data arrives when it has none: it
// was never valued and the ledger has no transaction of it. For a session that
// can't bring any in, it only says that there is none. For the owner of a bond
// account, with data or without, it also says whether the core takes a lot now.
// It returns the method that failed with its error.
func (s *server) emptyFeed(r *http.Request, sess session, data *accountData) (string, error) {
	empty, err := s.isEmpty(r, sess, data)
	if err != nil {
		return "ListTransactions", err
	}
	if empty {
		data.Empty = &accountFeed{}
	}
	if !sess.Owner() || !empty && data.BondLot == nil {
		return "", nil
	}
	installed, err := s.installedPlugins(r, sess)
	if err != nil {
		return "ListPlugins", err
	}
	feed := feedOf(data.Account.GetInstitution(), data.Instances, installed, data.UploadForm != nil, data.Syncs, s.now())
	data.TakesLot = data.BondLot != nil && feed.Way == feedLots
	if empty {
		feed.Started = feed.Way == feedSync && syncRuns(r.URL.Query().Get(syncStartedParam), syncStatusOf(feed.Connector, data.Syncs), s.now())
		data.Empty = &feed
	}
	return "", nil
}

// isEmpty reports whether data's account was never valued and has no
// transaction.
func (s *server) isEmpty(r *http.Request, sess session, data *accountData) (bool, error) {
	if data.Status.GetValuedThrough() != "" {
		return false, nil
	}
	has, err := s.hasData(r, sess, data.Account.GetId())
	return err == nil && !has, err
}

// syncAccount has the core sync the connector instance of an account at once,
// the "Sync now" of one that waits for its first data (D-314), then back to the
// account, or with the core's reason for refusing it.
func (s *server) syncAccount(w http.ResponseWriter, r *http.Request, sess session) {
	instance := r.PostFormValue("instance")
	if instance == "" || len(instance) > maxInstanceChars {
		s.errorPage(w, r, http.StatusBadRequest, "The form is malformed.")
		return
	}
	started := s.now().UTC().Format(time.RFC3339)
	_, err := s.syncs.RetrySync(r.Context(), connect.NewRequest(&ingestv1.RetrySyncRequest{
		Origin: sess.Origin, SessionToken: sess.Token, Instance: instance,
	}))
	if err == nil {
		http.Redirect(w, r, "/accounts/"+url.PathEscape(r.PathValue("id"))+"?"+url.Values{syncStartedParam: {started}}.Encode(), http.StatusSeeOther)
		return
	}
	code := connect.CodeOf(err)
	status, refused := refusalStatus(code)
	if code == connect.CodeUnavailable || code == connect.CodeFailedPrecondition {
		status, refused = http.StatusServiceUnavailable, true
	}
	if !refused || code == connect.CodePermissionDenied {
		s.coreFailed(w, r, "RetrySync", err)
		return
	}
	s.renderAccount(w, r, sess, status, accountForm{Error: connectMessage(err)})
}

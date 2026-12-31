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
	// Connector is the instance that syncs the account, with feedSync.
	Connector string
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
// connector instances bound to it and those installed, whether the core takes
// statement files for it, and the syncs' statuses. A nil installed is a core
// that can't say. An institution the pages don't know takes files when the core
// says so, and is taken to sync otherwise.
func feedOf(institution string, bound, installed []string, files bool, statuses []*viewsv1.SyncStatus, now time.Time) accountFeed {
	live := slices.DeleteFunc(slices.Clone(bound), func(instance string) bool {
		return installed != nil && !slices.Contains(installed, instance)
	})
	way := knownSources()[institution].Way
	switch {
	case len(live) == 0:
		return accountFeed{Way: feedNone}
	case way == feedSync || way == "" && !files:
		return syncFeed(live[0], statuses, now)
	case len(bound) > 1:
		return accountFeed{Way: feedSeveral, Bonds: way == feedLots}
	case way == feedLots:
		return accountFeed{Way: feedLots}
	}
	return accountFeed{Way: feedFiles, Ready: files}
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

// installedPlugins returns the names of the installed plugin instances, nil
// when the core can't read its cluster.
func (s *server) installedPlugins(r *http.Request, sess session) ([]string, error) {
	got, err := s.read.ListPlugins(r.Context(), bearer(&viewsv1.ListPluginsRequest{}, sess))
	if connect.CodeOf(err) == connect.CodeUnavailable {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ListPlugins: %w", err)
	}
	out := make([]string, 0, len(got.Msg.GetPlugins()))
	for _, p := range got.Msg.GetPlugins() {
		out = append(out, p.GetInstance())
	}
	return out, nil
}

// emptyFeed adds to data how the account's data arrives when it has none: it
// was never valued and the ledger has no transaction of it. For a session that
// can't bring any in, it only says that there is none.
func (s *server) emptyFeed(r *http.Request, sess session, data *accountData) error {
	if data.Status.GetValuedThrough() != "" {
		return nil
	}
	if has, err := s.hasData(r, sess, data.Account.GetId()); err != nil || has {
		return err
	}
	data.Empty = &accountFeed{}
	if !sess.Owner() {
		return nil
	}
	installed, err := s.installedPlugins(r, sess)
	if err != nil {
		return err
	}
	feed := feedOf(data.Account.GetInstitution(), data.Instances, installed, data.UploadForm != nil, data.Syncs, s.now())
	feed.Started = feed.Way == feedSync && syncRuns(r.URL.Query().Get(syncStartedParam), syncStatusOf(feed.Connector, data.Syncs), s.now())
	data.Empty = &feed
	return nil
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

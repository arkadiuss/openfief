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
)

// syncedInstitution is the institution whose connector takes statement files
// and also syncs by itself. Any other that takes files is taken to live on
// them, until connectors declare how they feed an account.
const syncedInstitution = "ibkr"

// syncStartedParam is the account page's query after its "Sync now".
const syncStartedParam = "syncing"

// accountFeed is how the data of an account without any arrives, and how far it
// got: what its first step depends on.
type accountFeed struct {
	Way string
	// Connector is the instance that syncs the account, with feedSync.
	Connector string
	// Due is when its first sync is due, empty when nobody can say.
	Due string
	// Failing says that its latest sync failed, and Synced when one last went
	// through without bringing this account anything.
	Failing bool
	Synced  string
	// Started says that the owner has just started a sync.
	Started bool
}

// feedOf returns how the data of an account at institution arrives, from the
// connector instances bound to it, whether the core takes statement files for
// it, and the syncs' statuses.
func feedOf(institution string, instances []string, files bool, statuses []*viewsv1.SyncStatus, now time.Time) accountFeed {
	switch {
	case len(instances) == 0:
		return accountFeed{Way: feedNone}
	case institution == bondInstitution:
		return accountFeed{Way: feedLots}
	case files && institution != syncedInstitution:
		return accountFeed{Way: feedFiles}
	}
	f := accountFeed{Way: feedSync, Connector: instances[0], Due: nextSync(instances[:1], statuses, now)}
	i := slices.IndexFunc(statuses, func(st *viewsv1.SyncStatus) bool { return st.GetConnectorInstance() == f.Connector })
	if i < 0 {
		return f
	}
	f.Failing = statuses[i].GetFailures() > 0
	if at, err := time.Parse(time.RFC3339, statuses[i].GetLastSuccessAt()); err == nil {
		f.Synced = when(at)
	}
	return f
}

// emptyFeed adds to data how the account's data arrives when it has none: it
// was never valued and the ledger has no transaction of it. For a session that
// can't bring any in, it only says that there is none.
func (s *server) emptyFeed(r *http.Request, sess session, data *accountData) error {
	if data.Status.GetValuedThrough() != "" {
		return nil
	}
	got, err := s.read.ListTransactions(r.Context(), bearer(&viewsv1.ListTransactionsRequest{AccountId: data.Account.GetId(), PageSize: 1}, sess))
	if err != nil {
		return fmt.Errorf("ListTransactions: %w", err)
	}
	if len(got.Msg.GetTransactions()) > 0 {
		return nil
	}
	feed := accountFeed{}
	if sess.Owner() {
		feed = feedOf(data.Account.GetInstitution(), data.Instances, data.UploadForm != nil, data.Syncs, s.now())
		feed.Started = r.URL.Query().Has(syncStartedParam)
	}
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
	_, err := s.syncs.RetrySync(r.Context(), connect.NewRequest(&ingestv1.RetrySyncRequest{
		Origin: sess.Origin, SessionToken: sess.Token, Instance: instance,
	}))
	if err == nil {
		http.Redirect(w, r, "/accounts/"+url.PathEscape(r.PathValue("id"))+"?"+syncStartedParam+"=1", http.StatusSeeOther)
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

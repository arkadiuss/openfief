package ui

import (
	"fmt"
	"net/http"
	"slices"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/views/app/answer"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// firstSteps are the owner's accounts with the step that brings each its first
// data (D-314), for the overview while none has any and for the wizard's end.
type firstSteps struct {
	Accounts []firstDataStep
	// WithData is how many of them have data.
	WithData int
}

// waiting is how many accounts wait for their first data; none without steps.
func (f *firstSteps) waiting() int {
	if f == nil {
		return 0
	}
	return len(f.Accounts) - f.WithData
}

// firstDataStep is one account with how its data arrives.
type firstDataStep struct {
	Account *viewsv1.Account
	Feed    accountFeed
	// Done says that the account has data, and Next that its step is the first
	// the owner has to take.
	Done, Next bool
}

// Href is the page that takes the step, empty when no page takes it now.
func (f *firstDataStep) Href() string {
	switch id := f.Account.GetId(); f.Feed.Way {
	case feedLots:
		return firstEntry(id, f.Feed.Way)
	case feedFiles:
		if f.Feed.Ready {
			return firstEntry(id, f.Feed.Way)
		}
	case feedNone, feedSeveral, feedMissing:
		return accountsPath + "#account-" + id
	case feedUnapproved, feedStopped:
		return pluginsPath
	}
	return ""
}

// readFirstSteps reads whether each of accounts has data, and how the data of
// the others arrives.
func (s *server) readFirstSteps(r *http.Request, sess session, accounts []*viewsv1.Account) (*firstSteps, error) {
	var done []string
	for _, a := range accounts {
		has, err := s.hasData(r, sess, a.GetId())
		if err != nil {
			return nil, err
		}
		if has {
			done = append(done, a.GetId())
		}
	}
	return s.stepsOf(r, sess, accounts, done)
}

// stepsOf reads how the data of each of accounts arrives, those in done having
// theirs already.
func (s *server) stepsOf(r *http.Request, sess session, accounts []*viewsv1.Account, done []string) (*firstSteps, error) {
	ctx := r.Context()
	bindings, err := s.read.ListConnectorBindings(ctx, bearer(&viewsv1.ListConnectorBindingsRequest{}, sess))
	if err != nil {
		return nil, fmt.Errorf("ListConnectorBindings: %w", err)
	}
	syncs, err := s.read.ListSyncStatuses(ctx, bearer(&viewsv1.ListSyncStatusesRequest{}, sess))
	if err != nil {
		return nil, fmt.Errorf("ListSyncStatuses: %w", err)
	}
	files, err := s.statements.ListStatementAccounts(ctx, connect.NewRequest(&ingestv1.ListStatementAccountsRequest{Origin: sess.Origin, SessionToken: sess.Token}))
	if err != nil {
		return nil, fmt.Errorf("ListStatementAccounts: %w", err)
	}
	installed, err := s.installedPlugins(r, sess)
	if err != nil {
		return nil, err
	}
	out := &firstSteps{WithData: len(done)}
	for _, a := range accounts {
		step := firstDataStep{Account: a, Done: slices.Contains(done, a.GetId())}
		instances := boundTo(a.GetId(), bindings.Msg.GetBindings())
		takesFiles := slices.ContainsFunc(files.Msg.GetAccounts(), func(f *ingestv1.StatementAccount) bool { return f.GetAccountId() == a.GetId() })
		step.Feed = feedOf(a.GetInstitution(), instances, installed, takesFiles, syncs.Msg.GetStatuses(), s.now())
		out.Accounts = append(out.Accounts, step)
	}
	if i := slices.IndexFunc(out.Accounts, func(f firstDataStep) bool { return !f.Done && f.Href() != "" }); i >= 0 {
		out.Accounts[i].Next = true
	}
	return out, nil
}

// hasData reports whether the ledger has a transaction of account.
func (s *server) hasData(r *http.Request, sess session, account string) (bool, error) {
	got, err := s.read.ListTransactions(r.Context(), bearer(&viewsv1.ListTransactionsRequest{AccountId: account, PageSize: 1}, sess))
	if err != nil {
		return false, fmt.Errorf("ListTransactions: %w", err)
	}
	return len(got.Msg.GetTransactions()) > 0, nil
}

// withoutData adds to data what the overview shows in place of the total and
// the charts while none of accounts, those the session may see, was valued or
// has data: the first steps for the owner, the accounts alone for anyone else.
func (s *server) withoutData(r *http.Request, sess session, accounts []*viewsv1.Account, statuses []*viewsv1.ValuationStatus, data *overviewData) error {
	if len(accounts) == 0 || latestValued(statuses) != "" {
		return nil
	}
	// The core loads all of an account's transactions to answer, so the first
	// one with data ends it.
	for _, a := range accounts {
		if has, err := s.hasData(r, sess, a.GetId()); err != nil || has {
			return err
		}
	}
	if !sess.Owner() {
		data.NoData = accounts
		return nil
	}
	var err error
	data.FirstSteps, err = s.stepsOf(r, sess, accounts, nil)
	return err
}

// boundTo returns the connector instances bindings bind to account.
func boundTo(account string, bindings []*viewsv1.ConnectorBinding) []string {
	var out []string
	for _, b := range bindings {
		if b.GetAccountId() == account {
			out = append(out, b.GetConnectorInstance())
		}
	}
	return out
}

// waitingWords says that n accounts wait for their first data.
func waitingWords(n int) string {
	return "Nothing is valued yet: " + answer.Plural(n, "account waits for its first data.", "accounts wait for their first data.")
}

package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/ledger"
)

// MaxItemsOfADay is how many things of one kind have an item of their own that somebody
// outside can make happen as often as they like, such as direct trades, for each account and
// day. The others of the day share one, so a flood doesn't bury the rest of the Inbox.
const MaxItemsOfADay = 10

// when returns where and when the trade was first seen.
func (t *OutsideTrade) when() (ledger.AccountID, time.Time) { return t.Account, t.First }

// when returns where and when the first of the reports came.
func (r *UnbookedReport) when() (ledger.AccountID, time.Time) { return r.Account, r.First }

// dated is what happened on an account at a time.
type dated[T any] interface {
	*T

	when() (ledger.AccountID, time.Time)
}

// theRest are the things of an account and a day, in UTC, that have no item of their own.
type theRest struct {
	account ledger.AccountID
	day     string
	more    int
}

// fewOfADay returns what the items say of what list returns: say of each of the first
// MaxItemsOfADay of an account and day, and sayRest of the others together.
func fewOfADay[T any, P dated[T]](list func(context.Context) ([]T, error), say func(P) saying, sayRest func(*theRest) saying) func(context.Context) ([]saying, error) {
	return func(ctx context.Context) ([]saying, error) {
		found, err := list(ctx)
		if err != nil {
			return nil, err
		}
		slices.SortStableFunc(found, func(a, b T) int {
			inA, atA := P(&a).when()
			inB, atB := P(&b).when()
			return cmp.Or(cmp.Compare(inA, inB), atA.Compare(atB))
		})
		out := make([]saying, 0, len(found))
		var day theRest
		seen := 0
		for i := range found {
			account, at := P(&found[i]).when()
			if d := at.UTC().Format(time.DateOnly); account != day.account || d != day.day {
				day, seen = theRest{account: account, day: d}, 0
			}
			seen++
			switch {
			case seen <= MaxItemsOfADay:
				out = append(out, say(&found[i]))
			case seen == MaxItemsOfADay+1:
				day.more = 1
				out = append(out, sayRest(&day))
			default:
				day.more++
				out[len(out)-1] = sayRest(&day)
			}
		}
		return out, nil
	}
}

// itself is what was said already.
func itself(s *saying) saying { return *s }

// subject names the account and the day.
func (r *theRest) subject() string { return subjectOf(r.account, "day", r.day) }

func sayMoreDirect(r *theRest) saying {
	return saying{r.subject(), fmt.Sprintf("Somebody traded in this broker account directly, not through OpenFief, far more often than usual: beside the %d orders of %s (UTC) that have items of their own, there are %d more. "+
		"If it wasn't you, act now: sign in at the broker, cancel what you don't know, change the password and call them. "+
		"What filled is booked on the account, outside any fief; a fief it leaves short is suspended. If it was you, resolve this.", MaxItemsOfADay, r.day, r.more)}
}

func sayMoreReports(r *theRest) saying {
	return saying{r.subject(), fmt.Sprintf("The broker sent many reports that OpenFief can't book: beside the %d of %s (UTC) that have items of their own, there are %d more, so the books may lack trades. "+
		"Look in the broker's own history for what happened that day. If the account's units or cash differ, another item says so. Then resolve this.", MaxItemsOfADay, r.day, r.more)}
}

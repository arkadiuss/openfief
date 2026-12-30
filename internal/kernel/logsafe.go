package kernel

import (
	"errors"
	"fmt"
	"strings"
)

// LogSafe describes err for a log line without any value it may carry
// (GR-12): the messages of the errors among known in its chain, which the
// caller vouches name a rule and never an amount, a holding, an ISIN or an
// account number, joined by "; ", or else only the innermost error's Go
// type, such as "*pgconn.PgError", whose text may quote a row, with a
// database error's SQLSTATE (sqlState): the shipped database logs no failed
// statement, so this line is where the owner learns what failed. Nil is "".
// Each context passes its own known errors. Without one, a RefusalError is
// named, since its text is a constant; no other is assumed safe.
func LogSafe(err error, known ...error) string {
	if err == nil {
		return ""
	}
	var named []string
	for _, k := range known {
		if errors.Is(err, k) {
			named = append(named, k.Error())
		}
	}
	if len(named) > 0 {
		return strings.Join(named, "; ")
	}
	cause := innermost(err)
	if r, ok := errors.AsType[*RefusalError](cause); ok {
		return r.Text
	}
	if code := sqlState(cause); code != "" {
		return fmt.Sprintf("unclassified error of type %T, SQLSTATE %s", cause, code)
	}
	return fmt.Sprintf("unclassified error of type %T", cause)
}

// sqlState returns the SQLSTATE of a database error, such as "23514" for a
// broken check constraint, and "" for any other error or for one whose code
// isn't the five digits and upper-case letters of a SQLSTATE, which may
// then be a value.
func sqlState(err error) string {
	const length = 5
	db, ok := err.(interface{ SQLState() string })
	if !ok {
		return ""
	}
	code := db.SQLState()
	if len(code) != length || strings.Trim(code, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return ""
	}
	return code
}

// innermost follows err's chain, the first of joined errors at each step,
// to the error that wraps nothing.
func innermost(err error) error {
	for {
		if next := errors.Unwrap(err); next != nil {
			err = next
			continue
		}
		var joined interface{ Unwrap() []error }
		if errors.As(err, &joined) {
			if errs := joined.Unwrap(); len(errs) > 0 && errs[0] != nil {
				err = errs[0]
				continue
			}
		}
		return err
	}
}

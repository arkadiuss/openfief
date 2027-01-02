package kernel

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// LogSafe describes err for a log line without any value it may carry
// (GR-12): the messages of the errors among known in its chain, which the
// caller vouches name a rule and never an amount, a holding, an ISIN or an
// account number, joined by "; ", or else only the Go type of each innermost
// error, such as "*pgconn.PgError", whose text may quote a row. Either way it
// gives a database error's SQLSTATE (sqlState): the shipped database logs no
// failed statement, so this line is where the owner learns what failed. Nil
// is "". Each context passes its own known errors. A RefusalError that wraps
// nothing is named too, when no known error is, since its text is a constant;
// no other is assumed safe.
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
	causes := innermost(err)
	if len(named) > 0 {
		out := []string{strings.Join(named, "; ")}
		for _, cause := range causes {
			if code := sqlState(cause); code != "" && !slices.Contains(out, "SQLSTATE "+code) {
				out = append(out, "SQLSTATE "+code)
			}
		}
		return strings.Join(out, ", ")
	}
	var described []string
	for _, cause := range causes {
		if d := describe(cause); !slices.Contains(described, d) {
			described = append(described, d)
		}
	}
	return strings.Join(described, "; ")
}

// describe says what LogSafe may say of an error that no known one names.
func describe(cause error) string {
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

// innermost follows err's chain, every branch of joined errors, to the
// errors that wrap nothing, in their order.
func innermost(err error) []error {
	if next := errors.Unwrap(err); next != nil {
		return innermost(next)
	}
	var out []error
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range joined.Unwrap() {
			if e != nil {
				out = append(out, innermost(e)...)
			}
		}
	}
	if len(out) == 0 {
		return []error{err}
	}
	return out
}

package kernel

import "strings"

// maxRecordID is how long a record's ID is at most.
const maxRecordID = 128

// IsRecordID reports whether s is a plain ID of a record: 1 to 128 ASCII letters,
// digits, '.', '_' and '-', starting with a letter or a digit. So an ID holds no space,
// no line break and no character that can't be seen, and shows as what it is wherever a
// person reads it. One that starts as a secret of ours does is none, since an ID is
// logged and shown: the audit log refuses it too, which a test of identity compares.
func IsRecordID(s string) bool {
	if s == "" || len(s) > maxRecordID || !isAlnum(rune(s[0])) || startsAsSecret(s) {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return !isAlnum(r) && r != '.' && r != '_' && r != '-' })
}

// startsAsSecret reports whether s starts as a script token's secret, a session's token or
// an enrollment code does.
func startsAsSecret(s string) bool {
	return strings.HasPrefix(s, "ofs_") || strings.HasPrefix(s, "ofsess_") || strings.HasPrefix(s, "ofenroll_")
}

// isAlnum reports whether r is an ASCII letter or a digit.
func isAlnum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

package kernel

import "strings"

// maxRecordID is how long a record's ID is at most.
const maxRecordID = 128

// IsRecordID reports whether s is a plain ID of a record: 1 to 128 ASCII letters,
// digits, '.', '_' and '-', starting with a letter or a digit. So an ID holds no space,
// no line break and no character that can't be seen, and shows as what it is wherever a
// person reads it.
func IsRecordID(s string) bool {
	if s == "" || len(s) > maxRecordID || !isAlnum(rune(s[0])) {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return !isAlnum(r) && r != '.' && r != '_' && r != '-' })
}

// isAlnum reports whether r is an ASCII letter or a digit.
func isAlnum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

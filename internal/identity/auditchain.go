package identity

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Errors about the audit chain (D-250).
var (
	// ErrAuditChainVersion reports an encoding version this core doesn't
	// know, so it can't tell the entry's hash.
	ErrAuditChainVersion = errors.New("unknown audit chain version")
	// ErrInvalidAuditHead reports a head that is not an entry's ID and hash.
	ErrInvalidAuditHead = errors.New("an audit head is an entry's ID, a colon and its hash in 64 lower-case hex digits")
)

// AuditChainVersion is the version of the encoding new entries are hashed in.
// An encoding never changes: a new field of an entry, or another hash, is a
// new version, and the entries of the older ones keep theirs.
const AuditChainVersion = 1

// auditChainTag starts the encoding of version 1, so its hash is of nothing
// else.
const auditChainTag = "openfief.audit.entry.v1"

// AuditHash is the SHA-256 hash of an audit entry in the chain. The zero hash
// stands before the first entry.
type AuditHash [sha256.Size]byte

// String returns h in lower-case hex.
func (h AuditHash) String() string { return hex.EncodeToString(h[:]) }

// ChainedAuditEntry is an audit entry with its place in the chain (D-250):
// everything the log stores of it.
type ChainedAuditEntry struct {
	AuditEntry

	// Version is the version of the encoding Hash is of.
	Version int
	// OutboxJob is the ID of the job that carried the entry through the
	// outbox; nil for one written with its change.
	OutboxJob *int64
	// ChainedByUpgrade says the entry was stored before the log had a chain,
	// and entered it when the core was upgraded: the chain says nothing of
	// what happened to it before that.
	ChainedByUpgrade bool
	// Previous is the hash of the entry before it, and Hash its own.
	Previous, Hash AuditHash
}

// ComputeHash returns the hash e has, from its fields, whatever Hash says, or
// an error wrapping ErrAuditChainVersion.
//
// Version 1 is SHA-256 over a tag, the previous hash, the entry's ID, its time
// in microseconds since 1970 (what the database keeps), whether the upgrade
// chained it, its outbox job (a byte that says whether there is one, and the
// ID), the actor's kind and ID, the action, the outcome and the references in
// their order. Integers are 8 bytes, big-endian; a text is its length in 4
// bytes and its UTF-8 bytes; the references are preceded by their count in 4
// bytes. So no two different entries have one encoding.
func (e *ChainedAuditEntry) ComputeHash() (AuditHash, error) {
	if e.Version != AuditChainVersion {
		return AuditHash{}, fmt.Errorf("%w: %d", ErrAuditChainVersion, e.Version)
	}
	b := appendText(nil, auditChainTag)
	b = append(b, e.Previous[:]...)
	b = appendInt64(b, e.Seq)
	b = appendInt64(b, e.At.UnixMicro())
	b = appendBool(b, e.ChainedByUpgrade)
	b = appendBool(b, e.OutboxJob != nil)
	if e.OutboxJob != nil {
		b = appendInt64(b, *e.OutboxJob)
	}
	for _, s := range []string{string(e.Actor.Kind), e.Actor.ID, string(e.Action), string(e.Outcome)} {
		b = appendText(b, s)
	}
	b = appendLength(b, len(e.Refs))
	for _, r := range e.Refs {
		b = appendText(appendText(b, string(r.Kind)), r.ID)
	}
	return sha256.Sum256(b), nil
}

// appendInt64 appends v to b in 8 bytes, big-endian, two's complement.
func appendInt64(b []byte, v int64) []byte {
	return binary.BigEndian.AppendUint64(b, uint64(v)) //nolint:gosec // the bits are what is encoded
}

// appendLength appends n to b in 4 bytes, big-endian.
func appendLength(b []byte, n int) []byte {
	return binary.BigEndian.AppendUint32(b, uint32(n)) //nolint:gosec // an entry is a few kilobytes
}

// appendText appends the length of s and s to b.
func appendText(b []byte, s string) []byte { return append(appendLength(b, len(s)), s...) }

// appendBool appends v to b as a byte, 1 or 0.
func appendBool(b []byte, v bool) []byte {
	if v {
		return append(b, 1)
	}
	return append(b, 0)
}

// AuditHead is the newest entry of a chain: its ID and hash. Kept somewhere
// else, it proves later that the entries up to it are still the same. The
// zero head is of an empty log.
type AuditHead struct {
	ID   int64
	Hash AuditHash
}

// Chain returns e as the entry after h, with the ID seq and, through the
// outbox, the job that carried it.
func (h AuditHead) Chain(e *AuditEntry, seq int64, job *int64) (ChainedAuditEntry, error) {
	c := ChainedAuditEntry{AuditEntry: *e, Version: AuditChainVersion, OutboxJob: job, Previous: h.Hash}
	c.Seq = seq
	var err error
	c.Hash, err = c.ComputeHash()
	return c, err
}

// String returns h as ParseAuditHead reads it: the ID, a colon and the hash.
func (h AuditHead) String() string { return strconv.FormatInt(h.ID, 10) + ":" + h.Hash.String() }

// ParseAuditHead reads a head as String writes it, or fails with an error
// wrapping ErrInvalidAuditHead.
func ParseAuditHead(s string) (AuditHead, error) {
	id, digits, _ := strings.Cut(s, ":")
	n, idErr := strconv.ParseInt(id, 10, 64)
	raw, hashErr := hex.DecodeString(digits)
	if idErr != nil || hashErr != nil || n <= 0 || len(raw) != sha256.Size {
		return AuditHead{}, ErrInvalidAuditHead
	}
	h := AuditHead{ID: n, Hash: AuditHash(raw)}
	if h.String() != s {
		return AuditHead{}, ErrInvalidAuditHead
	}
	return h, nil
}

// AuditDamage is what is wrong with an entry of the audit chain.
type AuditDamage string

// The kinds of damage, a closed set.
const (
	// DamageChanged is an entry that is not what its hash was made of: a
	// field, its ID or a hash was changed.
	DamageChanged AuditDamage = "changed"
	// DamageBroken is an entry that is whole but doesn't follow the one
	// before it: entries between them were removed, inserted or moved.
	DamageBroken AuditDamage = "broken link"
	// DamageStart is a first entry that names one before it: the oldest
	// entries were removed.
	DamageStart AuditDamage = "missing start"
	// DamageUnreadable is a row that is no entry at all, such as one with a
	// field missing.
	DamageUnreadable AuditDamage = "unreadable"
	// DamageVersion is an entry in an encoding this core doesn't know: it was
	// changed, or written by a newer core.
	DamageVersion AuditDamage = "unknown version"
	// DamageHeadMissing is a head the owner kept whose entry is gone: the log
	// was cut off before it, or rewritten.
	DamageHeadMissing AuditDamage = "kept head missing"
	// DamageHeadDiffers is a head the owner kept whose entry has another hash
	// now: the log was rewritten.
	DamageHeadDiffers AuditDamage = "kept head differs"
)

// explain says what d means.
func (d AuditDamage) explain() string {
	switch d {
	case DamageChanged:
		return "it is not what its hash was made of"
	case DamageBroken:
		return "it does not follow the entry before it: entries were removed, inserted or moved here"
	case DamageStart:
		return "the log starts with it, but it names an entry before it: the oldest entries were removed"
	case DamageUnreadable:
		return "its row is no audit entry"
	case DamageVersion:
		return "its encoding is not one this core knows"
	case DamageHeadMissing:
		return "the kept head names it, but the log does not hold it: entries were cut off, or the log was rewritten"
	case DamageHeadDiffers:
		return "its hash is not the kept head's: the log was rewritten"
	}
	return string(d)
}

// AuditChainError is the first damage found in the audit chain.
type AuditChainError struct {
	// Entry is the ID of the entry the damage shows at.
	Entry  int64
	Damage AuditDamage
}

// Error names the entry by its ID and the damage, and quotes nothing of the
// entry.
func (e *AuditChainError) Error() string {
	return fmt.Sprintf("audit entry %d: %s: %s", e.Entry, e.Damage, e.Damage.explain())
}

// AuditChainReport is what a check of the audit chain found intact.
type AuditChainReport struct {
	// Head is the last entry that verified; zero when none did.
	Head AuditHead
	// Entries is how many entries verified.
	Entries int64
	// ByUpgrade is how many of them the upgrade chained, and UpgradedThrough
	// the last one's ID.
	ByUpgrade, UpgradedThrough int64
}

// AuditChainCheck verifies the audit chain, an entry at a time.
type AuditChainCheck struct {
	report AuditChainReport
	// kept is the head the owner kept, nil when none or once it was found.
	kept *AuditHead
}

// NewAuditChainCheck returns the check of a whole log, which must also hold
// the head the owner kept, unless that is nil.
func NewAuditChainCheck(kept *AuditHead) *AuditChainCheck { return &AuditChainCheck{kept: kept} }

// Add checks the next entry, oldest first, and returns an *AuditChainError
// when it is the first damaged one. Nothing may be added after an error.
func (c *AuditChainCheck) Add(e *ChainedAuditEntry) error {
	if damage := c.damage(e); damage != "" {
		return &AuditChainError{Entry: e.Seq, Damage: damage}
	}
	c.report.Head = AuditHead{ID: e.Seq, Hash: e.Hash}
	c.report.Entries++
	if e.ChainedByUpgrade {
		c.report.ByUpgrade++
		c.report.UpgradedThrough = e.Seq
	}
	return nil
}

// Finish says the log has no more entries, and returns an *AuditChainError
// when the kept head was not among them.
func (c *AuditChainCheck) Finish() error {
	if c.kept != nil {
		return &AuditChainError{Entry: c.kept.ID, Damage: DamageHeadMissing}
	}
	return nil
}

// Report returns what was found intact so far.
func (c *AuditChainCheck) Report() AuditChainReport { return c.report }

// damage returns what is wrong with e, the entry after those added, or "".
func (c *AuditChainCheck) damage(e *ChainedAuditEntry) AuditDamage {
	hash, err := e.ComputeHash()
	switch {
	case err != nil:
		return DamageVersion
	case hash != e.Hash:
		return DamageChanged
	case e.Previous != c.report.Head.Hash && c.report.Entries == 0:
		return DamageStart
	case e.Previous != c.report.Head.Hash:
		return DamageBroken
	}
	if c.kept != nil && c.kept.ID == e.Seq {
		if c.kept.Hash != e.Hash {
			return DamageHeadDiffers
		}
		c.kept = nil
	}
	return ""
}

// Package approvals holds the formats of what the owner signs when they approve a
// change of a fief (D-244): a new fief, a lease change and a move to a more autonomous
// mode. The core writes a content in one of them (Encode) and signs over its very
// bytes; the built-in UI reads it (Decode) and puts it in words.
//
// Both use this package, so they can't disagree on a byte of it, and it lives where the
// UI may import it: it knows the shared kernel and neither the fiefs nor the UI. The
// formats are for this product alone. A change to one makes a new version of it, with
// a name of its own (FormatNewFief and the others), since an open request keeps the
// bytes it was made with.
package approvals

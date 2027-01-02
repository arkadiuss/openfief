// Package snapshotcheck compares, for the end-to-end suite's upgrade run, what a
// release stored with what the upgraded install holds (D-161), as hashes of
// rows. It allows for the one thing that changes by itself: a new day in the
// core's time zone, which the core values, so the derived valuation tables gain
// that day. It needs no cluster and is never released.
package snapshotcheck

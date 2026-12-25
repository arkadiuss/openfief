package ingest

// WatermarkOrigin says whom the watermark of a market-data connector instance belongs to:
// the plugin that returned it and what its grant approved then. Such a watermark can
// name the instruments the owner holds and those fiefs may trade (D-93), which the grant
// lets this plugin know (D-123). It is the zero value for any other connector, whose
// watermark stays with the instance's name (D-58), and for a watermark from before
// origins were kept.
type WatermarkOrigin struct {
	// Repository is the running image's, without its tag and digest.
	Repository string
	// Signer is who signed the running image, empty while that isn't known: the status
	// names the signer of the requested image, which may still wait for the owner's approval.
	Signer string
	// MarketData and FiefInstruments are what the grant approves of the running version.
	MarketData, FiefInstruments bool
}

// Next returns the origin to keep at a sync of the instance as it is now, and whether that
// sync may get the watermark kept under o. It may not once the grant no longer
// approves something it did, nor when the image comes from another repository or signer.
// An updated image of the same two keeps it, and so does a watermark without an origin,
// which from this sync on has one.
func (o WatermarkOrigin) Next(now WatermarkOrigin) (WatermarkOrigin, bool) {
	if !o.MarketData {
		return now, true
	}
	otherSigner := o.Signer != "" && now.Signer != "" && o.Signer != now.Signer
	if !now.MarketData || (o.FiefInstruments && !now.FiefInstruments) || o.Repository != now.Repository || otherSigner {
		return now, false
	}
	if now.Signer == "" {
		now.Signer = o.Signer
	}
	return now, true
}

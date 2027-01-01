package ingest

// treasuryBondsBefore is TreasuryBonds' ID up to 2026.11.0-alpha.3.
const treasuryBondsBefore InstitutionID = "treasury-bonds"

// CurrentInstitution returns the ID an institution has today: TreasuryBonds
// for its earlier ID, and id itself for any other. A treasury bond connector
// that the owner has not upgraded yet still has the earlier ID in its signed
// manifest, its grant and its deliveries, so the core reads an institution
// with this wherever one enters it: a plugin's declarations, a delivery and
// an account being created. Stored data was migrated (D-161), so nothing
// else knows the earlier ID.
func CurrentInstitution(id InstitutionID) InstitutionID {
	if id == treasuryBondsBefore {
		return TreasuryBonds
	}
	return id
}

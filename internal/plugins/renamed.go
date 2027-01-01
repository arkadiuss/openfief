package plugins

import "slices"

// renamedCatalogNames maps a catalog name OpenFief published a plugin under
// to the name its later releases use. The catalog keeps every release's
// entries (D-90), so a renamed plugin's versions are listed under both.
func renamedCatalogNames() map[string]string {
	return map[string]string{
		// The treasury bond connector, named for its country from the release
		// after 2026.11.0-alpha.3.
		"treasury-bonds": "pl-treasury-bonds",
	}
}

// addOtherNames adds to names each plugin's other catalog name, so an
// upgrade finds its versions from before and after a rename.
func addOtherNames(names map[string]bool) {
	for old, renamed := range renamedCatalogNames() {
		if names[old] || names[renamed] {
			names[old], names[renamed] = true, true
		}
	}
}

// renamedVersion returns the name the catalog lists version under, when name
// is a plugin's earlier one and only the later one has that version.
func renamedVersion(c *Catalog, name, version string) (string, bool) {
	renamed, ok := renamedCatalogNames()[name]
	return renamed, ok && slices.ContainsFunc(c.Entries, func(e CatalogEntry) bool {
		return e.Name == renamed && e.Version == version
	})
}

// laterName is what a list of name's versions adds about the versions the
// catalog lists under the plugin's later name; empty when it has none.
func laterName(c *Catalog, name string) string {
	renamed, ok := renamedCatalogNames()[name]
	if !ok || !slices.ContainsFunc(c.Entries, func(e CatalogEntry) bool { return e.Name == renamed }) {
		return ""
	}
	return "; later versions are named " + renamed
}

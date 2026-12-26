package plugins

import (
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strings"
)

// Capability is what a plugin may act as (D-11).
type Capability string

// The capabilities.
const (
	// CapabilityConnector brings data in through an ingest path.
	CapabilityConnector Capability = "connector"
	// CapabilityView presents the canonical record elsewhere, read-only.
	CapabilityView Capability = "view"
	// CapabilityModelProvider serves a model provider to the core's model
	// router: it lists models and generates with them (D-205).
	CapabilityModelProvider Capability = "model-provider"
	// CapabilityAgent works on one thesis with one fief: the core wakes it, and
	// it asks to trade by sending intents (D-253). See validateAgent.
	CapabilityAgent Capability = "agent"
)

// Capabilities returns every capability a manifest may declare. The parser
// accepts exactly these, and the Enum markers of the operator's API types, so
// the generated CRDs, must list the same values.
func Capabilities() []Capability {
	return []Capability{CapabilityConnector, CapabilityView, CapabilityModelProvider, CapabilityAgent}
}

func (c Capability) known() bool {
	return slices.Contains(Capabilities(), c)
}

// DataTier names a class of data a plugin asks to see. Tiers are declared and
// granted like any other permission; what each tier contains is not decided
// for M0 (proposal P-33), so a tier is only a name here.
type DataTier string

const maxDataTierLen = 32

func (d DataTier) valid() bool {
	if d == "" || len(d) > maxDataTierLen {
		return false
	}
	for _, r := range d {
		if !isLowerAlnum(r) && ('A' > r || r > 'Z') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// SecretMount is a Kubernetes Secret, in the openfief namespace, that a plugin
// asks to have mounted read-only at MountPath. The manifest names it by its
// Role, such as "flex-token"; each instance mounts its own Secret,
// SecretName(instance, role), so two instances of one image never share one
// (D-89). An Optional Secret need not exist: the pod starts without it and
// sees an empty directory at MountPath, as for the extra CA bundle a
// connector trusts only when the owner creates one.
type SecretMount struct {
	Role      string
	MountPath string
	Optional  bool
}

// SecretNameSeparator joins an instance and a role in the name of the
// instance's Secret. Neither an instance name nor a role may hold it, so a
// Secret's name reads only one way (D-89).
const SecretNameSeparator = "--"

// SecretName is the name of the Secret an instance mounts for a role:
// "<instance>--<role>" (D-89).
func SecretName(instance, role string) string { return instance + SecretNameSeparator + role }

// validateNoSeparator returns ErrSecretNameSeparator for field when n, an
// instance name or a Secret role, holds SecretNameSeparator (D-89).
func validateNoSeparator(field, n string) []error {
	if strings.Contains(n, SecretNameSeparator) {
		return []error{fieldErr(field, ErrSecretNameSeparator, n)}
	}
	return nil
}

// ReservedMountPath is where Kubernetes and OpenFief put service account
// tokens; no Secret may be mounted at, above or below it.
const ReservedMountPath = "/var/run/secrets"

// Manifest is what a plugin declares: capabilities, egress hosts, secrets,
// data tiers, config schema (D-11) and, for a view plugin that serves
// browsers, the path prefix the core proxies to it (D-81). The config schema
// is a JSON Schema document kept as bytes; checking a config against it is
// an adapter's job.
type Manifest struct {
	Capabilities []Capability
	Egress       []EgressHost
	Secrets      []SecretMount
	DataTiers    []DataTier
	ConfigSchema []byte
	// BrowserPath is the path prefix the plugin serves to browsers through
	// the core, such as "/"; empty when it serves no browser.
	BrowserPath string
	// EgressFromConfig names top-level config fields whose value, an https
	// URL, gives a host the plugin reaches through the egress proxy instead
	// of a fixed one (D-75).
	EgressFromConfig []string
	// ClusterService, when not nil, asks for one in-cluster service that the
	// owner picks at install and the plugin reaches directly (D-74).
	ClusterService *ClusterServiceRequest
	// CrossCheckPrices declares that a connector sends cross-check prices:
	// the core stores them only from a connector that declares it (D-112).
	CrossCheckPrices bool
	// StatementFiles declares that a connector takes statement files the
	// owner uploads, so the UI offers the upload form on the accounts bound
	// to it (D-109).
	StatementFiles bool
	// MarketData declares a market-data connector: one that is told, on
	// each sync, the instruments the owner holds and the model portfolio's
	// targets (D-93). It is a permission the grant approves, so the owner
	// sees at install that the plugin will learn what they hold (D-123).
	MarketData bool
	// FiefInstruments declares that a market-data connector is also told the
	// instruments the owner's fiefs may trade (D-93). The grant approves it on
	// its own (D-123).
	FiefInstruments bool
	// BondTerms declares that a connector delivers treasury bond series
	// terms, and IndexLevels that it delivers market index levels. Each is a
	// permission the grant approves: the core stores them only from a
	// connector whose manifest declares them and whose grant approves that
	// (D-179).
	BondTerms   bool
	IndexLevels bool
	// IndexReadings declares that a connector delivers the index readings
	// bond terms depend on, such as CPI and the NBP reference rate. Like
	// BondTerms, the grant approves it (D-186).
	IndexReadings bool
	// Institutions are the institutions a connector books for, such as
	// "ibkr": the core refuses a delivery that names any other (D-182).
	Institutions []string
}

// Validate returns every problem in m, each a *FieldError, joined; or nil.
// Every string of m must be SafeText (D-46, D-90).
func (m *Manifest) Validate() error {
	var errs []error
	if len(m.Capabilities) == 0 {
		errs = append(errs, &FieldError{Field: "capabilities", Err: ErrNoCapability})
	}
	errs = append(errs, validateCapabilities(m.Capabilities)...)
	errs = append(errs, validateEgress(m.Egress)...)
	errs = append(errs, validateSecretMounts(m.Secrets)...)
	errs = append(errs, validateDataTiers(m.DataTiers)...)
	errs = append(errs, validateManifestBrowserPath(m)...)
	errs = append(errs, validateConfigFields(m.EgressFromConfig)...)
	errs = append(errs, m.ClusterService.validate()...)
	if m.MarketData && !slices.Contains(m.Capabilities, CapabilityConnector) {
		errs = append(errs, &FieldError{Field: "marketData", Err: ErrMarketDataNeedsConnector})
	}
	if m.FiefInstruments && !m.MarketData {
		errs = append(errs, &FieldError{Field: "fiefInstruments", Err: ErrFiefInstrumentsNeedMarketData})
	}
	errs = append(errs, m.validateDeliveries()...)
	errs = append(errs, m.validateAgent()...)
	errs = append(errs, validateInstitutions(m)...)
	if len(m.ConfigSchema) > 0 && !json.Valid(m.ConfigSchema) {
		errs = append(errs, &FieldError{Field: "configSchema", Err: ErrInvalidJSON})
	}
	errs = append(errs, validateManifestText(m)...)
	return errors.Join(errs...)
}

// validateInstitutions checks a manifest's institutions (D-182): each a
// lower-case DNS label, such as "ibkr", named once, and declared only by a
// connector.
func validateInstitutions(m *Manifest) []error {
	var errs []error
	if len(m.Institutions) > 0 && !slices.Contains(m.Capabilities, CapabilityConnector) {
		errs = append(errs, &FieldError{Field: "institutions", Err: ErrInstitutionsNeedConnector})
	}
	return append(errs, validateInstitutionNames("institutions", m.Institutions)...)
}

// validateInstitutionNames checks the institutions of a manifest or a
// grant, under field: each a lower-case label, none twice.
func validateInstitutionNames(field string, institutions []string) []error {
	var errs []error
	for i, in := range institutions {
		if validateLabel(in) != nil {
			errs = append(errs, fieldErr(indexed(field, i), ErrInvalidName, in))
		}
	}
	return append(errs, duplicates(field, institutions, func(s string) string { return s })...)
}

func validateCapabilities(cs []Capability) []error {
	var errs []error
	for i, c := range cs {
		if !c.known() {
			errs = append(errs, fieldErr(indexed("capabilities", i), ErrUnknownCapability, string(c)))
		}
	}
	return append(errs, duplicates("capabilities", cs, func(c Capability) string { return string(c) })...)
}

func validateEgress(hs []EgressHost) []error {
	var errs []error
	for i, h := range hs {
		if err := h.validate(); err != nil {
			errs = append(errs, &FieldError{Field: indexed("egress", i), Err: err})
		}
	}
	return append(errs, duplicates("egress", hs, EgressHost.String)...)
}

func validateDataTiers(ds []DataTier) []error {
	var errs []error
	for i, d := range ds {
		if !d.valid() {
			errs = append(errs, fieldErr(indexed("dataTiers", i), ErrInvalidDataTier, string(d)))
		}
	}
	return append(errs, duplicates("dataTiers", ds, func(d DataTier) string { return string(d) })...)
}

func validateSecretNames(field string, names []string) []error {
	var errs []error
	for i, n := range names {
		if !validSecretName(n) {
			errs = append(errs, fieldErr(indexed(field, i), ErrInvalidName, n))
		}
		errs = append(errs, validateUnreserved(indexed(field, i), n)...)
	}
	return append(errs, duplicates(field, names, func(s string) string { return s })...)
}

func validateSecretMounts(ms []SecretMount) []error {
	roles := make([]string, 0, len(ms))
	paths := make([]string, 0, len(ms))
	for _, m := range ms {
		roles = append(roles, m.Role)
		paths = append(paths, m.MountPath)
	}
	var errs []error
	for i, r := range roles {
		if validateLabel(r) != nil {
			errs = append(errs, fieldErr(indexed("secrets", i)+".role", ErrInvalidName, r))
			continue
		}
		errs = append(errs, validateNoSeparator(indexed("secrets", i)+".role", r)...)
	}
	errs = append(errs, duplicates("secrets", roles, func(s string) string { return s })...)
	for i, p := range paths {
		if !validMountPath(p) {
			errs = append(errs, fieldErr(indexed("secrets", i)+".mountPath", ErrInvalidMountPath, p))
		}
	}
	return append(errs, overlappingPaths("secrets", paths)...)
}

// validSecretName checks the Kubernetes Secret name rule (a DNS-1123
// subdomain): at most 253 lower-case letters, digits, '-' and '.', starting
// and ending with a letter or digit.
func validSecretName(n string) bool {
	if n == "" || len(n) > maxHostnameLen {
		return false
	}
	for label := range strings.SplitSeq(n, ".") {
		if label == "" || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !isLowerAlnum(r) && r != '-' {
				return false
			}
		}
	}
	return true
}

// validMountPath accepts a clean absolute path that is not "/" and does not
// touch ReservedMountPath.
func validMountPath(p string) bool {
	return path.IsAbs(p) && path.Clean(p) == p && p != "/" && !strings.Contains(p, ":") &&
		!pathsOverlap(p, ReservedMountPath)
}

// pathsOverlap reports whether a and b are equal or one contains the other.
func pathsOverlap(a, b string) bool {
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}

func overlappingPaths(field string, paths []string) []error {
	var errs []error
	for i, p := range paths {
		for _, q := range paths[:i] {
			if pathsOverlap(p, q) {
				errs = append(errs, fieldErr(indexed(field, i)+".mountPath", ErrOverlappingMountPaths, p))
				break
			}
		}
	}
	return errs
}

// duplicates reports each element of xs whose key appeared earlier.
func duplicates[T any](field string, xs []T, key func(T) string) []error {
	var errs []error
	seen := make(map[string]bool, len(xs))
	for i, x := range xs {
		k := key(x)
		if seen[k] {
			errs = append(errs, fieldErr(indexed(field, i), ErrDuplicate, k))
		}
		seen[k] = true
	}
	return errs
}

// sortedCopy returns a sorted copy of xs, or nil when xs is empty.
func sortedCopy[T any](xs []T, compare func(a, b T) int) []T {
	if len(xs) == 0 {
		return nil
	}
	out := slices.Clone(xs)
	slices.SortFunc(out, compare)
	return out
}

// validateDeliveries refuses bond terms, index levels or index readings
// declared by a plugin that can't act as a connector: only a connector
// delivers them (D-179, D-186).
func (m *Manifest) validateDeliveries() []error {
	if slices.Contains(m.Capabilities, CapabilityConnector) {
		return nil
	}
	var errs []error
	if m.BondTerms {
		errs = append(errs, &FieldError{Field: "bondTerms", Err: ErrDeliveryNeedsConnector})
	}
	if m.IndexLevels {
		errs = append(errs, &FieldError{Field: "indexLevels", Err: ErrDeliveryNeedsConnector})
	}
	if m.IndexReadings {
		errs = append(errs, &FieldError{Field: "indexReadings", Err: ErrDeliveryNeedsConnector})
	}
	return errs
}

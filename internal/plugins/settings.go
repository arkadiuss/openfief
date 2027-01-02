package plugins

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// RedactedValue stands where a summary would show a value the config schema
// marks as secret.
const RedactedValue = "(secret)"

// Setting is one setting a plugin's config schema names, read from its
// properties: a top-level one, such as "currency", or one inside an object
// or a list, such as "retention.days" or "models[].id". A setting reached
// only through $ref, allOf and the like is not read.
type Setting struct {
	Name string
	// Type is the setting's type, or its allowed values.
	Type string
	// Default is the schema's default as JSON; empty without one.
	Default string
	// Required reports that the object holding the setting requires it.
	Required bool
	// Secret reports that the schema marks the setting as secret
	// (SecretSettings).
	Secret bool
}

// SettingChange is a setting both versions have whose type or default
// differs.
type SettingChange struct{ From, To Setting }

// SettingsDiff is how the settings of one version of a plugin differ from
// another's, each list sorted by name.
type SettingsDiff struct {
	Added   []Setting
	Removed []Setting
	Changed []SettingChange
	// NewlyRequired are settings both versions have that only the new one
	// requires.
	NewlyRequired []Setting
	// Other reports schemas that differ in something the lists don't show,
	// such as a limit or a pattern.
	Other bool
}

// IsEmpty reports two schemas that are the same JSON value.
func (d *SettingsDiff) IsEmpty() bool {
	return len(d.Added) == 0 && len(d.Removed) == 0 && len(d.Changed) == 0 && len(d.NewlyRequired) == 0 && !d.Other
}

// DiffSettings compares the config schema an upgrade replaces, from, with
// the new version's, to (D-308). Either may be empty: a plugin without one
// names no setting.
func DiffSettings(from, to []byte) SettingsDiff {
	old, now := settingsByName(from), settingsByName(to)
	var d SettingsDiff
	for _, name := range slices.Sorted(maps.Keys(now)) {
		s := now[name]
		was, ok := old[name]
		if !ok {
			d.Added = append(d.Added, s)
			continue
		}
		if was.Type != s.Type || was.Default != s.Default {
			d.Changed = append(d.Changed, SettingChange{From: was, To: s})
		}
		if s.Required && !was.Required {
			d.NewlyRequired = append(d.NewlyRequired, s)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(old)) {
		if _, ok := now[name]; !ok {
			d.Removed = append(d.Removed, old[name])
		}
	}
	if len(d.Added)+len(d.Removed)+len(d.Changed)+len(d.NewlyRequired) == 0 {
		d.Other = !sameJSON(from, to)
	}
	return d
}

// schemaNode is the part of a config schema that names settings.
type schemaNode struct {
	Type       any                        `json:"type"`
	Enum       []any                      `json:"enum"`
	Default    json.RawMessage            `json:"default"`
	Properties map[string]json.RawMessage `json:"properties"`
	Required   []string                   `json:"required"`
	Items      json.RawMessage            `json:"items"`
}

func settingsByName(schema []byte) map[string]Setting {
	out := map[string]Setting{}
	secret := SecretSettings(schema)
	var walk func(raw []byte, prefix string, hidden bool)
	walk = func(raw []byte, prefix string, hidden bool) {
		var n schemaNode
		if decodeNumbers(raw, &n) != nil {
			return
		}
		for name, sub := range n.Properties {
			var p schemaNode
			// A property that is not an object, such as true, allows any value.
			if decodeNumbers(sub, &p) != nil {
				p = schemaNode{}
			}
			s := Setting{
				Name: prefix + name, Type: SettingType(sub), Default: string(p.Default),
				Required: slices.Contains(n.Required, name), Secret: hidden || secret.Holds(name),
			}
			out[s.Name] = s
			walk(sub, s.Name+".", s.Secret)
		}
		if len(n.Items) > 0 {
			walk(n.Items, strings.TrimSuffix(prefix, ".")+"[].", hidden)
		}
	}
	walk(schema, "", secret.all)
	return out
}

// SettingType names a schema property's type, or its allowed values.
func SettingType(property []byte) string {
	values, oneOf := SettingTypes(property)
	switch {
	case oneOf:
		return "one of " + strings.Join(values, ", ")
	case len(values) > 0:
		return strings.Join(values, " or ")
	}
	return "any"
}

// SettingTypes returns the values a schema property allows, with true, or
// else the names of its types; neither for any value.
func SettingTypes(property []byte) ([]string, bool) {
	var p schemaNode
	if decodeNumbers(property, &p) != nil {
		return nil, false
	}
	var values []string
	if len(p.Enum) > 0 {
		for _, v := range p.Enum {
			values = append(values, jsonText(v))
		}
		return values, true
	}
	switch t := p.Type.(type) {
	case string:
		return []string{t}, false
	case []any:
		for _, x := range t {
			values = append(values, jsonText(x))
		}
	}
	return values, false
}

// jsonText is a string as it is, and any other value as JSON.
func jsonText(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "?"
	}
	return string(b)
}

// MissingSettings are the settings a config schema requires that config
// gives no value for, sorted: each required one of the config itself, and of
// each object and list item that config does give.
func MissingSettings(schema, config []byte) []string {
	if len(config) == 0 {
		config = []byte("{}")
	}
	var value any
	if decodeNumbers(config, &value) != nil {
		return nil
	}
	var missing []string
	addMissing(&missing, schema, value, "")
	return uniqueSorted(missing)
}

// addMissing adds to missing what v, at prefix, lacks of what the schema
// node raw requires.
func addMissing(missing *[]string, raw []byte, v any, prefix string) {
	var n schemaNode
	if decodeNumbers(raw, &n) != nil {
		return
	}
	switch v := v.(type) {
	case map[string]any:
		for _, name := range n.Required {
			if _, ok := v[name]; !ok {
				*missing = append(*missing, prefix+name)
			}
		}
		for name, sub := range n.Properties {
			if x, ok := v[name]; ok {
				addMissing(missing, sub, x, prefix+name+".")
			}
		}
	case []any:
		for _, x := range v {
			addMissing(missing, n.Items, x, strings.TrimSuffix(prefix, ".")+"[].")
		}
	}
}

// Secrecy is which settings a config schema marks as secret: with writeOnly,
// format "password" or x-secret. It goes by a setting's own name, wherever
// it is, which hides more rather than less; a mark outside any property
// hides every setting.
type Secrecy struct {
	names map[string]bool
	all   bool
}

// Holds reports whether the setting called name is secret.
func (s *Secrecy) Holds(name string) bool { return s.all || s.names[name] }

// SecretSettings reads the secret marks of each of the schemas.
func SecretSettings(schemas ...[]byte) Secrecy {
	out := Secrecy{names: map[string]bool{}}
	for _, schema := range schemas {
		var doc any
		if len(schema) > 0 && decodeNumbers(schema, &doc) == nil {
			out.read(doc, "")
		}
	}
	return out
}

// Redact returns config with each secret setting's value replaced by
// RedactedValue; config itself when it holds none. A config that can't be
// read is replaced whole when any setting is secret.
func (s *Secrecy) Redact(config []byte) []byte {
	return s.redact(config).config
}

// Found names the secret settings config holds a value for, sorted.
func (s *Secrecy) Found(config []byte) []string {
	return uniqueSorted(s.redact(config).found)
}

// redaction is a config with its secret values hidden, and the name of
// each value hidden.
type redaction struct {
	config []byte
	found  []string
}

func (s *Secrecy) redact(config []byte) redaction {
	if len(config) == 0 || (!s.all && len(s.names) == 0) {
		return redaction{config: config}
	}
	whole := []byte(RedactedValue)
	var value any
	if decodeNumbers(config, &value) != nil {
		return redaction{config: whole, found: []string{"the whole config"}}
	}
	var found []string
	s.hide(value, &found)
	if len(found) == 0 {
		return redaction{config: config}
	}
	out, err := json.Marshal(value)
	if err != nil {
		out = whole
	}
	return redaction{config: out, found: found}
}

// hide replaces each secret value within v and adds its name to found.
func (s *Secrecy) hide(v any, found *[]string) {
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			s.hide(x, found)
		}
	case map[string]any:
		for name, x := range v {
			if s.Holds(name) {
				v[name] = RedactedValue
				*found = append(*found, name)
				continue
			}
			s.hide(x, found)
		}
	}
}

// read adds the marks of the schema node v, which describes the setting
// called property, or no setting when that is empty.
func (s *Secrecy) read(v any, property string) {
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			s.read(x, property)
		}
	case map[string]any:
		s.readNode(v, property)
	}
}

func (s *Secrecy) readNode(node map[string]any, property string) {
	if node["writeOnly"] == true || node["x-secret"] == true || node["format"] == "password" {
		s.all = s.all || property == ""
		s.names[property] = true
	}
	for key, x := range node {
		if props, ok := x.(map[string]any); ok && key == "properties" {
			for name, sub := range props {
				s.read(sub, name)
			}
			continue
		}
		s.read(x, property)
	}
}

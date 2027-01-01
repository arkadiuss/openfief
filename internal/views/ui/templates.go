package ui

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// webFS holds the page templates and the static files the UI serves:
// vendored htmx and Chart.js, its own scripts and its stylesheet.
//
//go:embed web
var webFS embed.FS

// errNoPage reports a page name with no template.
var errNoPage = errors.New("no such page template")

// pages holds one parsed template set per page, each the layout plus the
// page's own content and the shared fragments.
type pages struct {
	sets map[string]*template.Template
}

// page is what every page template gets: its title, the session (nil on
// the login and enrollment pages) and the page's own data.
type page struct {
	Title   string
	Session *session
	Data    any
	// OfFiefs has the navigation mark Accounts, where the fiefs are, on a page with a title of its own.
	OfFiefs bool
}

// templateFuncs are the helpers templates format values with, amounts in
// the number format f (D-113).
func templateFuncs(f numberFormat) template.FuncMap {
	return template.FuncMap{
		"money":           f.money,
		"amount":          f.amount,
		"bonds":           f.bonds,
		"fall":            f.fall,
		"share":           share,
		"percent":         percent,
		"book":            bookLabel,
		"instrument":      instrumentLabel,
		"enum":            enumLabel,
		"balance":         f.balance,
		"missing":         missingLabel,
		"wrapper":         wrapperLabel,
		"formLabel":       formLabel,
		"className":       classLabel,
		"feeRule":         f.feeRule,
		"trust":           trustLabel,
		"unapproved":      unapproved,
		"badge":           badgeOf,
		"roleFields":      roleFields,
		"sleeveSelect":    sleeveSelect,
		"terms":           termsFields,
		"themeColor":      themeColor,
		"waitingRows":     waitingRows,
		"signed":          f.signed,
		"clientEvents":    func() bool { return false }, // execute sets the real answer
		"askLink":         askLink,
		"askVals":         askVals,
		"thesisCardNote":  func() string { return thesisCardNote },
		"needsAction":     needsAction,
		"sideWord":        sideWord,
		"typed":           typedField,
		"pick":            pickOf,
		"formErrors":      formErrorsOf,
		"shownID":         shownID,
		"shownInstrument": func(i *viewsv1.Instrument) []textPart { return shownID(instrumentLabel(i)) },

		"proposalTarget": proposalTarget,
		"driftPoints":    driftPoints,
		"proposalStatus": proposalStatusWords,
	}
}

// parsePages parses every page under web/templates/pages with the layout
// and the fragments.
func parsePages() (*pages, error) {
	base, err := template.New("layout.html").Funcs(templateFuncs(plainFormat())).ParseFS(webFS,
		"web/templates/layout.html", "web/templates/fragments/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse layout: %w", err)
	}
	names, err := fs.Glob(webFS, "web/templates/pages/*.html")
	if err != nil {
		return nil, fmt.Errorf("list pages: %w", err)
	}
	p := &pages{sets: map[string]*template.Template{}}
	for _, name := range names {
		set, cloneErr := base.Clone()
		if cloneErr != nil {
			return nil, fmt.Errorf("clone layout: %w", cloneErr)
		}
		if _, parseErr := set.ParseFS(webFS, name); parseErr != nil {
			return nil, fmt.Errorf("parse %s: %w", name, parseErr)
		}
		p.sets[strings.TrimSuffix(path.Base(name), ".html")] = set
	}
	return p, nil
}

// render writes a template of a page with status, its amounts in the
// number format f, buffered so a template error never sends half a page:
// tmpl is "layout.html" for the whole page or a fragment's name for an
// htmx swap. Each render executes a clone of the parsed set with f's
// helpers, so the parsed set is never executed and stays clonable.
func (p *pages) render(w http.ResponseWriter, status int, name, tmpl string, data any, f numberFormat, events bool) error {
	body, err := p.execute(name, tmpl, data, f, events)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	return nil
}

// execute runs a template of a page on a clone of its parsed set, with
// amounts in the number format f, and the layout loading the script that
// reports the page's events (D-227) when events is true, and returns what it
// wrote.
func (p *pages) execute(name, tmpl string, data any, f numberFormat, events bool) ([]byte, error) {
	parsed, ok := p.sets[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", errNoPage, name)
	}
	set, err := parsed.Clone()
	if err != nil {
		return nil, fmt.Errorf("clone %s: %w", name, err)
	}
	var buf bytes.Buffer
	funcs := templateFuncs(f)
	funcs["clientEvents"] = func() bool { return events }
	if err := set.Funcs(funcs).ExecuteTemplate(&buf, tmpl, data); err != nil {
		return nil, fmt.Errorf("render %s: %w", name, err)
	}
	return buf.Bytes(), nil
}

// show renders a whole page, or a plain 500 when the template fails.
func (s *server) show(w http.ResponseWriter, r *http.Request, status int, name string, data page) {
	s.showTemplate(w, r, status, name, "layout.html", data)
}

// showTemplate renders one template of a page, with amounts in the number
// format the request's session read (plainFormat() without one), or a plain
// 500 when it fails.
func (s *server) showTemplate(w http.ResponseWriter, r *http.Request, status int, name, tmpl string, data any) {
	// Only the whole page has a layout, so only it asks whether the pages report.
	events := tmpl == "layout.html" && s.events.enabled(r.Context())
	if err := s.pages.render(w, status, name, tmpl, data, requestFormat(r), events); err != nil {
		s.log.ErrorContext(r.Context(), "render page", "page", name, "error", kernel.LogSafe(err))
		http.Error(w, "the page could not be rendered", http.StatusInternalServerError)
	}
}

// errorPage renders the error page with status and a message for the
// owner. It never names a token or an amount.
func (s *server) errorPage(w http.ResponseWriter, r *http.Request, status int, message string) {
	s.show(w, r, status, "error", page{Title: http.StatusText(status), Data: message})
}

// unapproved returns the institutions of declared that approved lacks: those
// a connector's manifest declares and its grant doesn't approve (D-185).
func unapproved(declared, approved []string) []string {
	var out []string
	for _, d := range declared {
		if !slices.Contains(approved, d) {
			out = append(out, d)
		}
	}
	return out
}

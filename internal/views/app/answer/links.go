package answer

import (
	"strconv"
	"strings"
)

// Links says where a card's links go. The pages are the UI's, so it supplies
// the routes; a caller that shows no page, such as the MCP server's tools,
// supplies none and every Href is empty (NoLinks).
type Links interface {
	// Inbox is the Inbox, and InboxItem one of its items.
	Inbox() string
	InboxItem(id int64) string
	// Plugins is the installed plugins' page.
	Plugins() string
	// Account is an account's page, and Sleeve a sleeve on the overview.
	Account(id string) string
	Sleeve(id string) string
	// Instrument is an instrument's page, by ISIN.
	Instrument(isin string) string
	// Allocation is the overview's allocation by the dimension's key
	// (Dimension.Key).
	Allocation(dimension string) string
	// Overview is the overview on the day, YYYY-MM-DD.
	Overview(day string) string
	// PerformanceChart is the performance chart from the day, YYYY-MM-DD.
	PerformanceChart(from string) string
}

// NoLinks is the Links of a caller that draws no page: every link is empty.
type NoLinks struct{}

var _ Links = NoLinks{}

// Inbox returns "".
func (NoLinks) Inbox() string { return "" }

// InboxItem returns "".
func (NoLinks) InboxItem(int64) string { return "" }

// Plugins returns "".
func (NoLinks) Plugins() string { return "" }

// Account returns "".
func (NoLinks) Account(string) string { return "" }

// Sleeve returns "".
func (NoLinks) Sleeve(string) string { return "" }

// Instrument returns "".
func (NoLinks) Instrument(string) string { return "" }

// Allocation returns "".
func (NoLinks) Allocation(string) string { return "" }

// Overview returns "".
func (NoLinks) Overview(string) string { return "" }

// PerformanceChart returns "".
func (NoLinks) PerformanceChart(string) string { return "" }

// Page is a kind of page a card links to, for a caller that draws no page
// itself but hands its cards on to one that does (PageRefs).
type Page string

// The pages of Links.
const (
	PageInbox       Page = "inbox"
	PageInboxItem   Page = "inbox-item"
	PagePlugins     Page = "plugins"
	PageAccount     Page = "account"
	PageSleeve      Page = "sleeve"
	PageInstrument  Page = "instrument"
	PageAllocation  Page = "allocation"
	PageOverview    Page = "overview"
	PagePerformance Page = "performance"
)

// pageRefSeparator stands between a reference's page and its argument; no
// page's name holds it.
const pageRefSeparator = ":"

// PageRefs is the Links of the Ask box's model loop, which runs in the core
// and knows no address of the UI's: each link is a reference that names the
// page and what it shows (ParsePageRef), and the UI makes the address.
type PageRefs struct{}

var _ Links = PageRefs{}

// Inbox refers to the Inbox.
func (PageRefs) Inbox() string { return pageRef(PageInbox, "") }

// InboxItem refers to an item of the Inbox by its ID.
func (PageRefs) InboxItem(id int64) string { return pageRef(PageInboxItem, strconv.FormatInt(id, 10)) }

// Plugins refers to the installed plugins' page.
func (PageRefs) Plugins() string { return pageRef(PagePlugins, "") }

// Account refers to an account's page by its ID.
func (PageRefs) Account(id string) string { return pageRef(PageAccount, id) }

// Sleeve refers to a sleeve on the overview by its ID.
func (PageRefs) Sleeve(id string) string { return pageRef(PageSleeve, id) }

// Instrument refers to an instrument's page by its ISIN.
func (PageRefs) Instrument(isin string) string { return pageRef(PageInstrument, isin) }

// Allocation refers to the overview's allocation by the dimension's key.
func (PageRefs) Allocation(dimension string) string { return pageRef(PageAllocation, dimension) }

// Overview refers to the overview on the day.
func (PageRefs) Overview(day string) string { return pageRef(PageOverview, day) }

// PerformanceChart refers to the performance chart from the day.
func (PageRefs) PerformanceChart(from string) string { return pageRef(PagePerformance, from) }

// ParsePageRef returns the page a reference of PageRefs names and what it
// shows there, false for an empty link.
func ParsePageRef(ref string) (Page, string, bool) {
	name, arg, ok := strings.Cut(ref, pageRefSeparator)
	return Page(name), arg, ok
}

// pageRef is the reference of page showing arg.
func pageRef(page Page, arg string) string { return string(page) + pageRefSeparator + arg }

---
title: Design system
description: "OpenFief's look and voice: the marks, the tincture palette, type, components and Kasztan the mascot, and the rules for using them on the docs site and in the built-in UI."
covers:
  - design/**
  - site/assets/css/**
  - site/layouts/**
---

Everything OpenFief shows people (the docs site, the landing page and the built-in UI) draws from one design system. Its files live in [`design/`](../../design/), and this page is the rule book for them. The author chose this direction; the parts marked **(P)** are Claude Code proposals awaiting the author's approval.

## Concepts

**The metaphor is the product.** A [fief](../glossary.md) is land a lord grants a vassal on conditions, taken back when they break. OpenFief's visual language follows that feudal deal and nothing else: a gate the agent's orders pass through, a carved-out corner of a shield for each lease, a seal for the owner's approval, and a drawbridge for the kill switch. When the metaphor gets in the way of a plain label, the plain label wins.

**Puszcza, the Polish forest.** OpenFief is built for Polish investors first, and the palette and mascot come from Białowieża: a royal hunting forest whose żubr (European bison) Polish kings put under crown protection in the 16th century. The żubr lives inside a guarded domain under rules it can't argue with, which is exactly what an agent's fief is. The żubr is also a heraldic charge already: the Pomian coat of arms carries a bison's head.

**Tinctures, and the rule of tincture.** Heraldry names its colors *tinctures* and splits them into metals (or, gold; argent, silver) and colors (vert, gules, sable). Its oldest rule says never put a metal on a metal or a color on a color. That rule existed so a shield could be told apart across a battlefield, and it is a contrast rule. The tokens keep both the names and the rule: gold and silver go on vert, sable or gules, never gold on a light ground.

## The marks

| Mark | File | Means | Use for | Smallest |
|---|---|---|---|---|
| ![Gate](../../design/marks/gate.svg) Gate | [`gate.svg`](../../design/marks/gate.svg), [`gate-reversed.svg`](../../design/marks/gate-reversed.svg), [`favicon.svg`](../../design/marks/favicon.svg) | OpenFief itself: the gateway every order passes, with the fief, in gold, inside its arch | Wordmark lockup, favicon, navigation, anything that names the product | 16 px |
| ![Seal](../../design/marks/seal.svg) Seal | [`seal.svg`](../../design/marks/seal.svg), [`seal-reversed.svg`](../../design/marks/seal-reversed.svg) | The gate on the shield: the gateway acting for the owner | App icon, docs hero, approval requests, stickers | 32 px |
| ![Canton](../../design/marks/canton.svg) Canton | [`canton.svg`](../../design/marks/canton.svg) | One fief: in heraldry a canton is the square set apart in the shield's upper corner | The glyph for a lease in the UI: fief chips, fief cards. Grey when revoked | 14 px |

- The Gate is the logo. The Canton is never used as the logo, and the Seal never below 32 px, where its gate turns to mush.
- The wordmark is `openfief`, lower case, in the display face at weight 800, to the right of the Gate, which is as tall as the word's cap height plus descender.
- Keep clear space of a quarter of the mark's width around it. On a dark or vert ground, use the reversed file.
- The square inside the gate is always gold. It is the one fixed point of the brand.
- The app icons, `marks/app-icon-*.png`, are the Seal on argent, rendered from `seal.svg` and the `--argent` token by [`app-icons.mjs`](../../scripts/app-icons.mjs) (`task design:icons`): 180 px for Apple's touch icon, 192 and 512 px, and a maskable 512 px one whose seal stays inside the central circle a platform's mask keeps. They are the only raster files in `design/`; regenerate them, never edit them.

## Icons

The icons in [`design/icons/`](../../design/icons/) draw OpenFief's parts in diagrams, on the landing page and, later, in the UI. They are drawn like the marks: on a 24 px grid, with a 2 px stroke and square joins. Strokes are `currentColor`, so an icon takes the color of the text around it. Gold appears only where it means what it means in the marks, the fief or the owner's seal: the gate's square, the canton, the seal's center, the bond's rosette and the agent's eyes, since an agent holds a fief.

| Group | For | Icons |
|---|---|---|
| OpenFief's parts | the core, its operator and proxy, the plugin kinds, and the walls between them | ![gate](../../design/icons/gate.svg) `gate` ![operator](../../design/icons/operator.svg) `operator` ![egress](../../design/icons/egress.svg) `egress` ![connector](../../design/icons/connector.svg) `connector` ![view](../../design/icons/view.svg) `view` ![agent](../../design/icons/agent.svg) `agent` ![wall](../../design/icons/wall.svg) `wall` ![route](../../design/icons/route.svg) `route` |
| The money | what the record holds and how it is valued | ![ledger](../../design/icons/ledger.svg) `ledger` ![chart](../../design/icons/chart.svg) `chart` ![fx](../../design/icons/fx.svg) `fx` ![bond](../../design/icons/bond.svg) `bond` ![statement](../../design/icons/statement.svg) `statement` ![database](../../design/icons/database.svg) `database` ![fief](../../design/icons/fief.svg) `fief` |
| People and the outside | who and what OpenFief talks to | ![owner](../../design/icons/owner.svg) `owner` ![browser](../../design/icons/browser.svg) `browser` ![script](../../design/icons/script.svg) `script` ![phone](../../design/icons/phone.svg) `phone` ![institution](../../design/icons/institution.svg) `institution` ![globe](../../design/icons/globe.svg) `globe` |
| Trust and control | signatures, credentials and the levers that stop things | ![seal](../../design/icons/seal.svg) `seal` ![key](../../design/icons/key.svg) `key` ![secret](../../design/icons/secret.svg) `secret` ![image](../../design/icons/image.svg) `image` ![cluster](../../design/icons/cluster.svg) `cluster` ![clock](../../design/icons/clock.svg) `clock` ![killswitch](../../design/icons/killswitch.svg) `killswitch` |

- An icon labels a thing; it never replaces its name. Every icon in a diagram or a card has its text next to it.
- One icon means one thing everywhere. The `gate` is OpenFief's core, as the Gate mark is OpenFief; `connector`, `view` and `agent` are the plugin kinds; `institution` is any bank, broker or data publisher.
- In a Mermaid diagram, an icon is a node shape from the pack `fief`, which the docs build registers from this folder: `core@{ icon: "fief:gate", form: "square", label: "Core", pos: "b", h: 40 }`. Use them for diagrams of parts and how they connect; diagrams of code stay plain ([Documentation](docs.md#writing-a-concept-page)).
- A new icon is one more file in the folder, on the same grid, with a `<title>`. The docs build picks it up by its file name.

## Color

Tinctures are the palette; components use the semantic tokens built on them, so dark mode redefines only those. The values live in [`tokens.css`](../../design/tokens.css), the only place a hex code is written.

| Tincture | Token | Light | Dark ground | Role |
|---|---|---|---|---|
| Vert | `--vert` | `#1E3A2B` | `#3F7A5A` (`--vert-bright`) | The brand: primary fills, the hero, current page |
| Or | `--or` | `#C99A2E` | `#D9AE4A` (`--or-bright`) | The fief: the gate's square, the canton, the seal, focus rings |
| Gules | `--gules` | `#B4232A` | `#E0575C` (`--gules-bright`) | Revoking, cancelling, errors |
| Kasztan | `--kasztan` | `#8A4B2A` | | The mascot's coat; small labels and eyebrows |
| Sable | `--sable` | `#14171A` | | Text; text on gold |
| Argent | `--argent` | `#F3F4EF` | | Light ground; text and marks on vert |

Semantic tokens, by job: `--bg`, `--surface`, `--sunken` for grounds; `--text`, `--muted`, `--border` for content; `--accent` and `--on-accent` for the primary action; `--highlight` for gold fills and `--highlight-text` for the rare gold text; `--danger` and `--on-danger`; `--link`; `--label` for small uppercase labels (kasztan, lightened on dark); `--focus`; and a soft background with its text color for each status (`--ok-*`, `--warn-*`, `--danger-*`, `--neutral-*`).

- Body text meets WCAG 2.1's 4.5:1 contrast, small grey labels included. Gold (`--or`) on a light ground is about 2.5:1, so it is never text there.
- Status is never color alone: every pill carries a word, and an icon when it matters (verified, unverified).
- Dark mode follows the reader's system setting. A page can force one scheme with `data-theme="light"` or `data-theme="dark"` on `<html>`.

## Type

| Role | Family | Weights | Token |
|---|---|---|---|
| Display: headlines, the wordmark, empty states | Bricolage Grotesque | 700, 800 | `--font-display` |
| Interface: everything read and clicked | IBM Plex Sans | 400, 500, 600 | `--font-sans` |
| Figures: amounts, quantities, IDs, code | IBM Plex Mono | 400, 500 | `--font-mono` |

- The fonts are self-hosted in [`design/fonts/`](../../design/fonts/), loaded by [`fonts.css`](../../design/fonts/fonts.css), with Latin Extended so Polish names render. All three are under the SIL Open Font License 1.1, whose text sits beside them. Nothing loads from another host.
- Amounts are always monospace with tabular figures (`font-variant-numeric: tabular-nums`), so columns line up, and always show their currency, because every amount keeps its original currency (D-20). Write them in the owner's number format (D-113), whose Polish default is `5 000,00 PLN`.
- Headings are tight (`letter-spacing: -0.02em`), body text is 16 px at 1.6 line height, and lines stay under about 75 characters.

## Space and shape

- Spacing steps on a 4 px base: `--space-1` to `--space-7` are 4, 8, 12, 16, 24, 32 and 48 px. Lay out sibling groups with flex or grid and a gap.
- Corners are near-square, like a shield's edge: 2 px for inputs, 6 px (`--radius`) for cards and buttons, and fully round only for pills.
- Touch targets are at least 44 px. Focus is a 2 px `--focus` ring with a 2 px offset, never removed.
- Motion is limited to state changes, under 200 ms, and off under `prefers-reduced-motion`.

## Components

The pattern library, as drawn. M0 needs only the first group; the rest belong to the agent milestones and are built in part (M1 and later).

**M0, tracker and built-in UI ([UI](../concepts/ui.md)):**

- **Buttons.** Primary: `--accent` fill, `--on-accent` text. Secondary: 1.5 px `--accent` outline. Quiet: underlined text. Destructive: `--danger` fill. One primary per view.
- **Status pills.** A plugin's trust badge (D-56, D-87): *Verified* (ok, check icon), *Yours* (neutral), *Unreviewed* (warn), *Blocked* (danger, cross icon), with the exact signer under it. Valuation state (D-36): *Revaluation pending* or *running* (neutral pill with a gold dot), and *valued through* a date in monospace.
- **Tables.** Holdings and transactions: monospace, right-aligned figures; a sunken header row; no zebra stripes. On a phone each row becomes a card, one line per cell with its column's header on the left and the value on the right, figures still monospaced, right-aligned and with their currency **(P)**; where that can't be done (no script), wide tables scroll inside their own box.
- **Navigation.** On a phone it folds behind a *Menu* button in the top bar and opens as a full-width list **(P)**.
- **Inputs.** A label above every field, a 1.5 px `--border-strong` border with the 2 px input radius, a currency suffix inside amount fields, and help text under the field in `--muted`.
- **Charts.** The allocation and value-over-time charts (D-30) use vert, then or, kasztan, a grey and the vert tint, in that order, with direct labels where they fit.
- **Empty states.** Every place that can be empty names one of five reasons (loading, off, not set up, needs you, empty), each with its pill, its mark and its next step: [Guidance](guidance.md) has the pattern and the texts (D-310). Kasztan asleep marks *not set up* and good news; Kasztan at the drawbridge marks *needs you*.

**M0 screens (D-192 to D-196):**

- **Top bar.** The wordmark, then Overview, Accounts, Inbox with the count of its open items and waiting approvals as a gold pill, Settings; the session's scope and *Sign out* at the end. On a phone it folds behind *Menu*.
- **Overview.** One column of cards on a phone, a 12-column grid from 960 px:
  - *Ask*: a surface card spanning the width. A display-font status sentence, then the Ask box (a 52 px field with a search icon and a `/` hint, focused by `/`, and the Ask button inside it at the right, a 44 px primary icon button named *Ask*, on the field's row at every width down to 360 px and never on a line of its own), the answers as a thread, a conversation (D-224; a small *New conversation* control above it clears it; each question is an `--accent-soft` bubble on the right, the answer card under it with its table and one *Open …* link; a table figure is never bare, so a sync's attempt row says in its detail that the figure is the error class), suggestion chips drawn from the current state under it, and the help folded behind a small *How this works* disclosure, so the box's resting state is a field, a row and one quiet line. On a phone the chips are one row that scrolls on its own, never stacked buttons that take the screen. A question in flight is shown in the answer's place, never as a status line beside the field: the question in its bubble and a *pending line*, three muted dots that pulse (they hold still under `prefers-reduced-motion`) and a few plain words about what is happening (*Looking it up…*, *Thinking…*, *Checking you're a person…*); the Ask button is off meanwhile, and the earlier turns of the thread stay. A model's answer has no head, its name appears once, in the muted note at its foot with the cards it used and the disclaimer, and what the model offers is drawn with the same chips under its text: a refusal's commands to ask instead, and a clarifying answer's choices, each answered by the box itself. A command's answer keeps its muted head saying it came from the owner's record with no AI model.
  - *Value*: an `--accent` hero card: an `--or-bright` eyebrow, gross in large mono with its currency, the change this month and the year's time-weighted return, then net and liquidation.
  - *Over time*: one chart card with a segmented switch (Value, Performance, Allocation), the *Tracking began* marker on the time charts and one caption line. Value can show gross alone or all three values; Allocation is bars by asset class, currency, institution or sleeve, each bar a link to the holdings behind it.
  - *Needs you*: the first three open items, each a status pill, a title, one line of context and its action, and *Open inbox (n)*. With nothing open it is Kasztan asleep and one line.
  - *Accounts*: grouped under sleeve eyebrows with each sleeve's total; a row is the name, institution and wrapper, a status pill, the value and the month's change, and the whole row is a link.
  - *Recent activity*, a dated list.
- **Inbox.** A title and one sentence, a segmented filter (Open, Acknowledged, Done) with counts, then a card per group with an eyebrow and count; an item is a title, one line of context with links to its account or instrument, a status pill, the evidence (two prices side by side, a sync's timeline in a disclosure) and its action in place. A side column offers Ask suggestions about the open items.
- **Account.** A breadcrumb, the name with sleeve, wrapper and sync pills, the account's actions (*Upload statement* primary, *Enter cash balance*), a gold banner for its own open items, four figure cards (gross, net, liquidation, time-weighted return), then tabs: Holdings, Transactions, Lots, Cash, Reconciliation, Account settings. Every holding links to its instrument.
- **Access.** A tab of the settings navigation, for the owner only. A card of script tokens: a table of name and ID, status pill, dates, MCP and what each may view in words, with *Revoke* in the destructive style and a folded *Change what it may view*; then the form of a new token. A card of view plugins in the same shape. What a token or a plugin may view is a *fieldset* of checkboxes, the whole household first, then sleeves, then accounts, each with its name; never a free-text field, so nothing but a listed target can be granted. A new token's secret is shown once, in a notice card above the page, in monospace.
- **Theses and opinions (D-225, D-229).** Settings' *Theses* tab, for the owner only: a card of draft theses, each a statement link, a horizon pill, its instruments as pills and its version; a draft's page with its fields (horizon, instruments, *Wrong if*, sources), an edit form and the version history folded one fold to a version. The Ask box's thesis answer is a bordered card under the answer with the same fields, a note that it is not investment advice and holds no lease size, and one primary button, *Save as draft thesis*, which becomes a line with a link once saved. The Models page gains an *Opinions in the Ask box* card with its state pill, the tier note and one button. No page offers to start an agent: the Theses page says only that it arrives with the control plane.
- **Instrument.** The same frame for one instrument: price chart with its source, holdings and lots across accounts, transactions, price checks with their history, ticker and ISIN, OKI class.

**Agent surfaces:**

- **Fiefs.** A view of *Accounts*, behind a segmented *Accounts · Fiefs* switch. The owner sees every fief; someone else sees those of the accounts they may view, once approved, without the owner's actions and what waits for the owner. A card per fief: the canton (grey once it is over), its account as the title, a state pill and a mode pill, the start of the thesis in the agent's frame, a meter of the lease in use with its parts named under it (holdings, open orders, fees kept for selling, losses not won back), then lease, used, left, value, fall from the peak, account and agent. A fief's page has a gold banner saying why it is suspended, then a card each for what waits for the owner, budget, terms, thesis, orders and history. The owner's actions are beside the title. The rules as chips come later.

**Agent surfaces, built in part:**

- **Approval request of an order.** On the owner's phone: the seal, the proposed order, the agent's "wrong if" condition, and the gateway's checks (within lease, rules pass, separate account). The page every kind of request shares is built ([Built-in UI](../concepts/ui.md#approvals)): the seal beside *Your decision*, with *Approve with your passkey* and *Deny*, plain labels in place of the design's *Seal it* and *Reject*. Values that come from the request stand in a frame (`--sunken`, `--border-strong`), and signs for characters that don't show in the warning colors, so neither passes for OpenFief's own words.
- **Kill switch.** A sable panel titled *Raise the drawbridge*, saying what revoking does, with a `--danger` button that names the agent. Hold-to-confirm for two seconds **(P)**. The page is built without the panel and the hold ([Killing agents](../concepts/ui.md#killing-agents)): a passkey confirms the kill.

## Kasztan, the mascot

Kasztan is a żubr in a castellan's gold chain of office. A *kasztelan* kept a castle and its rules for the crown; *kasztan* is also Polish for chestnut, the color of his coat. He appears in four poses, one per system state:

| Pose | File | Shown when |
|---|---|---|
| ![On duty](../../design/mascot/kasztan-on-duty.svg) On duty | [`kasztan-on-duty.svg`](../../design/mascot/kasztan-on-duty.svg) | Sign-in, about, the landing page: everything is normal |
| ![The seal](../../design/mascot/kasztan-seal.svg) The seal | [`kasztan-seal.svg`](../../design/mascot/kasztan-seal.svg) | Success: an approval went through, an import finished |
| ![Drawbridge](../../design/mascot/kasztan-drawbridge.svg) Drawbridge | [`kasztan-drawbridge.svg`](../../design/mascot/kasztan-drawbridge.svg) | A fief was revoked, or something needs the owner now |
| ![Asleep](../../design/mascot/kasztan-asleep.svg) Asleep | [`kasztan-asleep.svg`](../../design/mascot/kasztan-asleep.svg) | Empty states: no accounts, no fiefs yet |

- Kasztan appears in empty, success, error and onboarding states, at most once per screen. Never in a data table, a chart, or next to a loss.
- Place him on `--argent` or `--sunken`; the poses are drawn for a light ground.
- The poses are a flat-vector draft. A final illustration should keep the proportions, the chain and the four states.

## Voice

- **Plain first, feudal second.** Data views use the [glossary](../glossary.md)'s terms exactly: holding, not position; instrument, not ticker. The feudal words (gate, seal, drawbridge, charter) go in headings, empty states and the landing page, never in place of a domain term.
- Say what happens, with the consequence: "Revokes trading rights and cancels open orders. The rest of your portfolio is untouched."
- No exclamation marks in the UI, and no emoji. Kasztan carries the warmth.

## How it works

`design/` is the single source; the docs site and the built-in UI consume it and never copy a value out of it.

```mermaid
flowchart LR
  subgraph design["design/"]
    tokens["tokens.css<br/>tinctures and roles"]
    fonts["fonts/<br/>fonts.css and woff2"]
    marks["marks/<br/>gate, seal, canton"]
    mascot["mascot/<br/>four Kasztan poses"]
    icons["icons/<br/>line icons"]
  end
  diagrams["scripts/docs-diagrams.mjs<br/>Mermaid icon pack fief"]
  site["Docs site<br/>site/assets/css/site.css"]
  ui["Built-in UI<br/>internal/views/ui"]
  embed["design/design.go<br/>go:embed"]
  tokens -- "concatenated first" --> site
  fonts -- "served under /docs/design/" --> site
  marks --> site
  mascot --> site
  icons --> diagrams --> site
  design --> embed
  embed -- "served under /static/design/" --> ui
```

- Hugo mounts `design/` twice ([`site/hugo.toml`](../../site/hugo.toml)): into the assets, where [`head.html`](../../site/layouts/_partials/head.html) concatenates `tokens.css` before [`site.css`](../../site/assets/css/site.css), and into the static files under `/docs/design/`, which serves the fonts, the favicon and the images on this page. So this page's images work both on GitHub and on the site.
- The site's own stylesheet uses only semantic tokens. The Gate in its top bar is inline SVG ([`mark.html`](../../site/layouts/_partials/mark.html)) in `currentColor` with a gold square, so the content security policy needs no image source for it.
- The built-in UI serves the same files. [`design/design.go`](../../design/design.go) is a Go package with one embedded file system holding `tokens.css`, `fonts/`, `marks/` and `mascot/` at their own paths, because Go's `embed` can't reach files outside its package's directory. The UI serves it under `/static/design/`, and every page loads `fonts.css`, then `tokens.css`, then the UI's own [`style.css`](../../internal/views/ui/web/static/style.css), which uses only semantic tokens. Nothing is copied, so there is no copy to drift; the UI's image build copies `design/` next to `internal/`, and Hugo's mounts leave `design.go` out of the site. The Gate in the UI's top bar is inline SVG, as on the site; Kasztan and the favicon are images from the same files, which the UI's content security policy allows as its own (`img-src 'self'`, `font-src 'self'`).
- The UI's charts take their colors from the tokens at runtime: `style.css` maps the five series onto semantic tokens (`--series-1` is `--accent`, then `--highlight`, `--label`, `--border-strong` and `--accent-soft`), and the chart script reads them as computed CSS custom properties, so the charts follow light, dark and `data-theme`, and redraw when the reader's scheme changes. Tests in [`design_test.go`](../../internal/views/ui/design_test.go) fail on any color written outside `tokens.css` in the UI's templates, scripts or stylesheet, on a custom property the stylesheet uses that nothing defines, and on a page that doesn't load the design system.
- Mermaid diagrams render in the same palette: [`docs-diagrams.mjs`](../../scripts/docs-diagrams.mjs) passes a light and a dark set of tincture-based theme variables, and registers the icons as the Mermaid icon pack `fief`, swapping their gold for `--or-bright` in the dark rendering. The landing page inlines its feature icons, so they take the text color. The built-in UI doesn't use the icons yet, so `design.go` doesn't embed them.

## Not built yet

- Direct labels on the UI's charts. Chart.js draws none without a plugin, so the value-over-time chart names its two lines in a legend, and the allocation's bars are labelled on their axis.
- The agent surfaces listed above as later wait for their milestones.
- Kasztan's final illustration.

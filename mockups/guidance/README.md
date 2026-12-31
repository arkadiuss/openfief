# Mock screens of the guidance design

Static pages that show the guidance design (D-310 to D-317) with the built-in UI's real stylesheet. They are a design aid for whoever builds it: not product code, not part of any build, and not meant for `main`. Every account, series and amount is invented.

[docs/dev/guidance.md](../../docs/dev/guidance.md) holds the words. Where a mock page and that page differ, guidance.md is right.

## Look at them

```
mockups/guidance/serve.sh            # serves the pages at http://127.0.0.1:18741/08-lots.html and so on
mockups/guidance/serve.sh shots      # writes screenshots to shots/, desktop 1280 and phone 390
mockups/guidance/serve.sh shots 08   # only the pages whose name starts with 08
```

`serve.sh` links `design/`, the UI's `style.css` and `layout.js` beside the pages, so they always show the UI's current styles. The pages load `/static/...`, so a page opened as a file has no styles. Screenshots need Node with Playwright and a Chromium.

## Files

| File | Holds |
|---|---|
| `pages/` | The screens, as markup the templates can take over: the classes are the UI's own plus those in `guide.css`. |
| `guide.css` | The CSS this design adds, semantic tokens only: the state line, the journey list, the source cards, the command line, a plugin's framed words, the new row's mark. |
| `serve.sh`, `shot.js` | Serving and screenshots. |

The pages are generated. Their generator is a Python script, which this repository's checks don't take, so the design session keeps it: ask there for a changed page, or edit the HTML here.

## Pages

| Page | Shows | Decision |
|---|---|---|
| `00-pattern` | The five reasons in three sizes | D-310 |
| `01-overview-loading`, `02-inbox`, `03-account-loading` | Loading on the overview, in the Inbox and on an account | D-311 |
| `04-plugins` | A status in words and a next step for each plugin | D-310 |
| `05-ask` | The standing line, why no model answers, *What's next?* and *How do I …?* | D-312, D-313 |
| `06-add-account` | Adding an account from where its data comes from | D-314 |
| `07-account-empty` | An empty account's first tab, by how its data arrives | D-314 |
| `08-lots` | After one lot: the form stays open, the new row is marked, and the box for many lots | D-315 |
| `08b-lots-check` | Many lots at once: the table that confirms them, while a line needs a fix and once every line is ready, and what a line's check can say | D-315 |
| `09-fiefs-off` | The Fiefs view while agents are off | D-310 |
| `10-overview-day-one` | The overview while no account has data | D-314 |

The captions in small capitals on a page are notes for the builder, not UI text. The mock writes some dates long and some as the UI does: follow the format the real page already uses.

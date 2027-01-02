# Mock screens of the agent's review

Static pages that show an agent's review on a fief's page (D-298) with the built-in UI's real stylesheet. They are a design aid for whoever builds it: not product code, not part of any build, and not meant for `main`. The instruments are the demo dataset's made-up ones, and every amount is invented.

## Look at them

```
mockups/reviews/serve.sh            # serves the pages at http://127.0.0.1:18742/01-fief-review.html and so on
mockups/reviews/serve.sh shots      # writes screenshots to shots/, desktop 1280 and phone 390
mockups/reviews/serve.sh shots 02   # only the pages whose name starts with 02
```

`serve.sh` links `design/`, the UI's `style.css` and `layout.js` beside the pages, so they always show the UI's current styles. The pages load `/static/...`, so a page opened as a file has no styles. Screenshots need Node with Playwright and a Chromium.

## Pages

| Page | Shows |
|---|---|
| `01-fief-review` | The fief's page as its owner reads it, with the demo's scripted agent. New: the *Review* card under the thesis, with the earlier reviews, and the *Why* line of each order. The Budget card is cut short, and Terms, What it may trade and History are left out: they don't change. |
| `02-states` | Every state of the Review card and of an order's reason, one card each. |
| `03-one-review` | An earlier review on a page of its own, where a rule denied one of its orders. An order's *Why* and a row of the earlier reviews lead here. |

`review.css` holds the CSS the design adds, semantic tokens only.

## The design

- **The latest review stands under the thesis**, in the five parts D-298 names. Each part pairs what the agent says, in the frame the UI gives an agent's text, with OpenFief's own records beside it. The two stand side by side on a wide screen and one under the other on a narrow one, each under its own label.
- **The records are those of the moment the review was written** (D-320), so a review that says one thing where the records say another shows without arithmetic. What happened in the fief afterwards is one line under the review, *Since then*.
- **The earlier reviews are a list from the core's records alone**: when, why the agent woke, what it sent and what became of it. The agent's text is one step away, on the review's page. A wake that ended without a review is a row of that list, marked.
- **An order says why**: a line under its facts leads to the review of the wake that sent it, or says that the wake ended without one. The owner's own sale has no such line. The screen that approves an order quotes the part *What it intends next* and links the whole review.
- **One line under the date says what kind of text this is**: the agent keeps nothing between wakes and starts its next one from this text (with or without a model), or it is an external agent's report and may not be all it works from.
- **Reviews follow the thesis grant** (D-297): where the thesis is withheld, so are the reviews and an order's reason. The demo's sessions hold that grant (D-300), so a visitor reads them.

## What the page needs from the core

| For | The page needs |
|---|---|
| A review | When it was written; why its wake began (D-260's events); the thesis version the fief followed; the five parts, each as lines of the agent's text; the sources of *what changed* |
| The records beside it | As they were when the review was stored (D-320): the fall from the peak and the limit, the value and the day of its oldest price, the holdings with units and cost. The core stores them with the review. A figure it couldn't tell then reads *Not known then* with the reason, and a review from before they were stored reads *Figures not kept* |
| *What changed* | Between the review before and this one: the fills, the orders that ended, and each intent a rule denied, with the rule |
| *What it intends next* | The intents sent in the wake and what became of each: allowed, denied and by which rule, or a draft in draft-only mode |
| *When it looks again* | The next scheduled wake, and the day's cap on event wakes |
| *Since then* | What the core recorded after the review: fills, orders that ended, denials, a suspension, a kill |
| A wake without a review | When, why it began, the intents it sent, and why no review came: the agent stopped, it ran past its time, a kill stopped it, or it ended the wake and sent none |
| The line under the date | Whether the agent uses no model, a model the core routes, or its own (D-254) |
| An order | The review of the wake that sent it, or that wake where it ended without one |

## Not drawn yet

The conversation (D-299). A thesis text the agent proposes in a review (D-301) is in `mockups/thesis-proposal`, and the owner's wake settings (D-304) are in `mockups/wakes`.

The pages are generated. Their generator is a Python script, which this repository's checks don't take, so the design session keeps it: ask there for a changed page, or edit the HTML here.

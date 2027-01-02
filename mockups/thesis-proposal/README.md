# Mock screens of a thesis text an agent proposes

Static pages that show a thesis text a fief's agent proposes in a review, and the owner accepting it with one act (D-301), with the built-in UI's real stylesheet. They build on `mockups/reviews`. They are a design aid for whoever builds it: not product code, not part of any build, and not meant for `main`. The instruments are made up, and every amount is invented. The demo's scripted agent proposes nothing, so the example is that of an agent with a model.

## Look at them

```
mockups/thesis-proposal/serve.sh            # serves the pages at http://127.0.0.1:18744/01-proposal.html and so on
mockups/thesis-proposal/serve.sh shots      # writes screenshots to shots/, desktop 1280 and phone 390
```

`serve.sh` links `design/`, the UI's `style.css` and `layout.js`, and `mockups/reviews/review.css` beside the pages. The pages load `/static/...`, so a page opened as a file has no styles. Screenshots need Node with Playwright and a Chromium.

## Pages

| Page | Shows |
|---|---|
| `01-proposal` | The fief's page as its owner reads it: a line in the Thesis card that a change is proposed, and the proposal as a sixth part of the Review card. The review's five parts are left out: they are in `mockups/reviews`. |
| `02-states` | Every state of a proposal, one card each. |

`proposal.css` holds the CSS the design adds, semantic tokens only.

## The design

- **The proposal is a part of the review that proposes it**, after the five parts, and shows on the review's own page in the same way. A line in the Thesis card leads to it, so an owner who reads only the thesis still learns of it.
- **It opens with who may change the thesis**: not the agent, only the owner, by accepting this text as it stands or by editing the thesis.
- **Why, in the agent's words**, in the frame the UI gives an agent's text.
- **The difference, part by part**: the text now and as proposed, side by side on a wide screen and one under the other on a narrow one. In the statement the changed words are marked, struck through on the left and underlined on the right. In a list each item that is new or taken out carries a label. Parts that are the same in both are one sentence.
- **The instruments of a thesis are not the fief's list** (D-240), and the page says so wherever the two part: an instrument the proposal takes out stays on the fief's list, and one it adds is not on it, with the way to change the list.
- **What it reaches**: every fief on the thesis, each with its state, and what stays as it is: the lease, the mode, the rules and what the fief may trade. That is also why it takes no passkey. An order that waits for approval stays as it is.
- **One button**, *Make this version 2 of the thesis*, and beside it the way to edit the thesis by hand. To leave the thesis alone the owner does nothing, and the page says so.
- **A proposal is never removed.** Once accepted, or once the thesis has moved on, the review keeps it and says what became of it.

## What the pages need from the core

| For | The pages need |
|---|---|
| The proposal | From the review: the proposed statement, horizon, instruments, invalidation conditions and sources, and why |
| The difference | The thesis at the version the review was written under |
| What became of it | Whether it waits, was accepted (when, and as which version), or is out of date because the thesis has a newer version than the review's |
| What it reaches | Every fief on the thesis that the reader may see, with its state |
| The note on instruments | The fief's own list, to tell which proposed instruments are not on it and which stay on it |
| The waiting orders | How many of the fief's intents wait for approval |
| The Thesis card | Whether an open proposal exists and in which review; for a version, the review it was accepted from |
| The earlier reviews | For each review, whether it proposed a text and what became of it |
| A later proposal | Whether a later review proposes another text while this one still waits |

## Readings of mine

- An out-of-date proposal stays readable, folded, and without marks: there is nothing to compare it with any more.
- Where two reviews propose different texts, the earlier one says that a later one exists. Either can be accepted while the thesis is at its version.
- Whether a proposal also shows in the Inbox is a question for the author and is not drawn.

The pages are generated. Their generator is a Python script, which this repository's checks don't take, so the design session keeps it: ask there for a changed page, or edit the HTML here.

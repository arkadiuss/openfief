# Mock screens of a fief's wake settings

Static pages that show where the owner sets what wakes a fief's agent (D-304, D-260), with the built-in UI's real stylesheet. They are a design aid for whoever builds it: not product code, not part of any build, and not meant for `main`. The instruments are the demo dataset's made-up ones, and every amount is invented.

## Look at them

```
mockups/wakes/serve.sh            # serves the pages at http://127.0.0.1:18743/01-change-wakes.html and so on
mockups/wakes/serve.sh shots      # writes screenshots to shots/, desktop 1280 and phone 390
mockups/wakes/serve.sh shots 02   # only the pages whose name starts with 02
```

`serve.sh` links `design/`, the UI's `style.css` and `layout.js` beside the pages. The pages load `/static/...`, so a page opened as a file has no styles. Screenshots need Node with Playwright and a Chromium.

## Pages

| Page | Shows |
|---|---|
| `01-change-wakes` | The fief's *Change it* page with the new card *What wakes its agent*, as a fief with a short-term thesis has it before its owner set anything. The page's other cards are left out: they don't change. |
| `02-states` | Every state of the form and of what the fief's page says, one card each. |

`wake.css` holds the CSS the design adds, semantic tokens only.

## The design

- **One card on *Change it*, last on the page**, with one form and one button, since the core stores all of it together. It is the only card there that never asks for a passkey, and it says why: a wake lets the agent do nothing more than its lease, mode and rules allow.
- **Three groups: the schedule, a price move, the events.** Each choice is a radio with its own sentence, and the default is marked *Default* and says what it is the default for. The percentage starts at the core's suggestion, which the core never applies by itself.
- **The price move says what it can't do**: closes only, so no wake during the day; a split reads as a move; it counts from the next close on.
- **The cap says what an event is**, and what happens past it: the event waits, and the agent is told at its next wake.
- **After saving, one line says what holds now** and when the next scheduled wake is. Saving what holds already says that nothing was stored.
- **The fief's page gets a card *Wakes*** after Terms: the schedule with the next wake, the price move, the day's event wakes, and for the owner the way to the form. Whoever may see the fief's numbers reads it.
- **A state that stops wakes stands above the form**: a suspended fief, a kill, agents off. The form still works, and the line says from when it holds.
- **News kinds are left out**: the core doesn't wake on news yet.

## What the pages need from the core

| For | The pages need |
|---|---|
| The form | `GetFiefWakeSettings`: the schedule in force, whether the owner set it, the default schedule, the day's cap and its default, the price move, the suggested percentage |
| The default's sentence | The thesis's horizon, and for a weekly default its weekday |
| The line after saving, and the card *Wakes* | The time of the next scheduled wake |
| The card *Wakes* | How many event wakes the day has used |
| The states above the form | Whether the fief is suspended, a kill holds it, or agents are off |
| A wake for a price move | In the wake's record: which instrument moved, how far and on which day, for the review's first line and its row in the earlier reviews |
| A move that couldn't be told | Not offered today. A close that is disputed counts for nothing, so no move is told and nobody is told that. The last but one card of `02-states` draws the line the page would need |

## Readings of mine

- A new fief starts with the defaults. The form is on *Change it*, which a fief has once it is active, and not on the screen that proposes a fief.
- A viewer reads the card *Wakes* and has no link to the form.

The pages are generated. Their generator is a Python script, which this repository's checks don't take, so the design session keeps it: ask there for a changed page, or edit the HTML here.

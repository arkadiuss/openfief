# Words of the pages that change a fief

A working list, not for main. "Survived" is what the lost pages said, approved by the author with the screens. "New" is written again and needs their approval.

Routes: `/fiefs/new`, `/fiefs/terms/{id}`, `/fiefs/change/{id}`, `/fiefs/again/{id}`, `/fiefs/end/{id}`.

## Survived

### Propose a fief (whole screen)

- Crumbs: Accounts / Fiefs / Propose a fief. Title: Propose a fief.
- You lease part of a sleeve to one agent, for one thesis. Nothing starts from this page: you read it all once more on the next one, and approve it there with your passkey.
- Card "Who, and for what". Thesis: One of your theses. The fief follows its text when you change it. Agent: One of the agents you installed. Sleeve: The offensive sleeve the money comes from. Account: It trades here, for good. Another account takes another fief. Lease: The most it may use. {amount} of the sleeve and of this account is free.
- Card "What the agent may do on its own". Draft-only: The agent writes up what it would do. Nothing is placed. Approve-each: Every order waits for your approval. Autotrade: Orders within the lease and the rules go straight to the broker, without asking you.
- {Account} has a trading connection, so you place no order by hand there.
- Card "Gains and losses". Sweep: Gains go back to the sleeve. The lease stays as it is. Compound: Gains raise the lease, up to a ceiling you set. Ceiling, for compound: The most the lease may grow to. Drawdown limit: The fief is suspended when it falls this far below its highest value. Nothing is sold by itself.
- Card "Rules for its orders". OpenFief refuses every order outside them. The agent can read them. Instruments it may buy: One to a line: the ISIN, then the symbol. It can always sell what it holds. Largest purchase: The most one order may buy for, at its limit price. Limit price: At most this far from the latest price. Orders a day: Counted over the last 24 hours. Least turnover of an instrument: A day, on average over 20 trading days. 0 switches this off. The rules end: From that day on the agent can send no orders, until you give it new rules. It may buy. It may sell.
- Buttons: Go on to your approval, Cancel.
- Values: approve-each, sweep, 20%, 5%, 10. The largest purchase, the least turnover and the last day start empty.
- The core didn't say just now which are installed.
- Mode: OpenFief can't trade in this account yet, so choose draft-only.

### Change this fief, active (whole screen)

- Crumbs: Accounts / Fiefs / Fief in {account} / Change it. Title: Change this fief.
- Card "Lease". Now, Used. New lease: At least the {amount} it uses. At most {amount}, its ceiling. A new lease always takes your passkey, a lower one too. You read it and approve it on the next page. Button: Ask for this lease.
- Card "Mode". **More on its own** than now takes your passkey, on the next page. It holds for orders the agent sends from then on. **Less on its own** holds at once. Going to draft-only ends the orders that wait for you: {n} now. Button: Change the mode.
- Card "Rules for its orders". Looser rules take your passkey, on the next page. Tighter ones hold at once. Button: Change the rules.
- Card "Gains and losses". Looser settings take your passkey, on the next page: compound instead of sweep, a higher ceiling, a wider drawdown limit. Tighter ones hold at once. Ceiling: The most the lease may grow to. At least the lease as it is now, {amount}. Drawdown limit: How far below its highest value the fief may fall. **The fief is {n}% below its highest value now.** A drawdown limit of {n}% or less suspends it as soon as you send this. Nothing is sold by itself. Button: Change these settings.

### Single sentences

- Active fief's page, buttons: Change it, End it, Kill this agent.
- After a lower mode: The mode is draft-only now. 1 order that waited for you has ended.
- End: A closed fief never opens again. For the same thesis, propose a new one. / It can't be undone. For the same thesis, propose a new fief.
- Proposed fief: It is only proposed. It gets its lease and starts once you set its terms and approve them. / The lease and the thesis are as proposed. For others, reject this one and propose a new one.
- Approved fief: Changed your mind? Take your approval back. The fief is then only proposed again.
- List: No fiefs yet. / A fief appears here as soon as one is proposed.
- Refusals: those in `fiefchangewords.go` on claude/wip-pages.
- Thesis: Propose a fief on this thesis. / An agent starts from one as a fief that you propose, and it always needs your approval. / No agent can work on it: this OpenFief takes no fiefs while trading is off.

## New

None yet.

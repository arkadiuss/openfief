package attention

// KindOrderNotAsked is a fief whose agent sent an order that waits for the owner's approval
// and that the owner wasn't asked about (D-244). It clears once they are, or once none waits.
// Subject: the fief. It is the owner's alone (OwnerOnly), and a decision (GroupOf).
const KindOrderNotAsked = "order-not-asked"

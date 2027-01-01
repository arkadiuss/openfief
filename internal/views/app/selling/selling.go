// Package selling holds the use cases of the owner's own sale of what suspended or revoked fiefs hold
// (docs/DESIGN.md D-245, D-246, D-266, D-271): what it would sell and at which lowest prices, selling
// with the owner's passkey, and cancelling such a sale. All of it is the owner's alone.
//
// The views context imports neither the fiefs context, nor execution, nor
// identity. What they do comes through Core, which cmd/core implements.
package selling

import (
	"context"
	"fmt"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
)

// Errors of the use cases, besides views.ErrInvalidSale, views.ErrSaleTooLarge and views.ErrInvalidKillScope.
var (
	// ErrNoSession reports a session token that is missing, unknown, expired or
	// revoked.
	ErrNoSession error = &kernel.RefusalError{
		Text:   "no valid session",
		Public: kernel.TextNoSession,
	}
	// ErrNotOwner reports a valid session without owner scope, or an origin the core
	// doesn't serve the owner on.
	ErrNotOwner error = &kernel.RefusalError{
		Text:   "only the owner may sell what a fief holds",
		Public: kernel.TextNotOwner,
	}
	// ErrUnknown reports a fief or an order there isn't.
	ErrUnknown error = &kernel.RefusalError{
		Text:   "no such fief or order",
		Public: "There is no such fief or order, so nothing was done.",
	}
	// ErrInvalidPercent reports a percentage that no limit price can be worked out from.
	ErrInvalidPercent error = &kernel.RefusalError{
		Text:   "the percentage is not one a sale can have",
		Public: "Give a percentage above 0 and below 100. Nothing was sold.",
	}
	// ErrTradingOff reports a core that trades nowhere.
	ErrTradingOff error = &kernel.RefusalError{
		Text:   "trading is off",
		Public: "Trading is off, so OpenFief can't sell anything. Nothing was sold.",
	}
	// ErrNoPasskey reports an owner without a passkey on the origin's host.
	ErrNoPasskey error = &kernel.RefusalError{
		Text:   "no passkey on this host",
		Public: "You have no passkey on this host, so nothing was sold. Open OpenFief where you have one.",
	}
	// ErrNotSigned reports a signature that isn't one of the sale by a passkey the
	// owner has now.
	ErrNotSigned error = &kernel.RefusalError{
		Text:   "the passkey did not confirm the sale",
		Public: "Your passkey didn't confirm this, so nothing was sold. Start again.",
	}
	// ErrCeremonyOver reports a ceremony that is used, expired or another session's.
	ErrCeremonyOver error = &kernel.RefusalError{
		Text:   "the sale was begun too long ago, or used already",
		Public: "This was started too long ago or used already, so this attempt sold nothing. Start again.",
	}
	// ErrNotASale reports an order to cancel that isn't the owner's own sale.
	ErrNotASale error = &kernel.RefusalError{
		Text:   "the order is not a sale of the owner's",
		Public: "This order isn't a sale you ordered, so nothing was cancelled.",
	}
	// ErrCancelUnconfirmed reports a cancel that is asked for and that the broker hasn't confirmed. The
	// core goes on with it.
	ErrCancelUnconfirmed error = &kernel.RefusalError{
		Text:   "the broker has not confirmed the cancel",
		Public: "The broker hasn't confirmed the cancel yet. OpenFief goes on asking. Look at the fief again in a moment.",
	}
	// ErrPlacedByHand reports a cancel of an order that the owner places at the broker by hand.
	ErrPlacedByHand error = &kernel.RefusalError{
		Text:   "the order is placed by hand",
		Public: "You place this order at your broker yourself, so nothing was cancelled. Cancel it there.",
	}
	// ErrTransactionHeld reports a cancel of an order that a transaction may be, which the owner hasn't
	// said yet.
	ErrTransactionHeld error = &kernel.RefusalError{
		Text:   "a transaction may be the order",
		Public: "An imported transaction may be this order, so nothing was cancelled. Only you can say whether it is.",
	}
	// ErrSaleMovedOn reports a cancel of an order that changed meanwhile, so that there was nothing to
	// cancel any more.
	ErrSaleMovedOn error = &kernel.RefusalError{
		Text:   "the sale moved on meanwhile",
		Public: "This sale changed just as you cancelled it, so nothing was cancelled. Look at the fief as it is now.",
	}
)

// Caller is who asks: the session's token and the origin it came from.
type Caller struct {
	Origin, SessionToken string
}

// Ceremony is a sale that waits for the owner's signature: the options for the
// browser, and what names it in Sell.
type Ceremony struct {
	ID        string
	Options   []byte
	ExpiresAt time.Time
}

// Owners checks that a session is the owner's (D-66, D-79); the identity context
// answers it in cmd/core, with errors wrapping ErrNoSession or ErrNotOwner.
type Owners interface {
	CheckOwner(ctx context.Context, origin, sessionToken string) error
}

// Core is what the other contexts do for a sale.
type Core interface {
	// Preview returns what a sale of everything of would sell now, below percent under the latest
	// prices, or at the percentage a sale has unless the owner changes it for nil.
	Preview(ctx context.Context, of *views.SaleOf, below *kernel.Decimal) (views.SalePreview, error)
	// Begin asks for the owner's signature of the sale. It checks the session itself,
	// and fails with ErrNoPasskey when there is none to sign with.
	Begin(ctx context.Context, by Caller, order *views.SaleOrder) (Ceremony, error)
	// Sell verifies the signature and orders the sale of each fief. It checks the session itself. With
	// an error nothing was sold; whatever fails of one fief is in the result.
	Sell(ctx context.Context, by Caller, ceremony string, credential []byte) (views.SaleResult, error)
	// Cancel cancels the owner's own sale order. It checks the session itself.
	Cancel(ctx context.Context, by Caller, order string) error
}

// Sales are the use cases.
type Sales struct {
	owners Owners
	core   Core
}

// New returns the use cases over their ports.
func New(owners Owners, core Core) *Sales { return &Sales{owners: owners, core: core} }

// Preview returns what a sale of everything of would sell now, below percent under the latest prices.
func (s *Sales) Preview(ctx context.Context, by Caller, of *views.SaleOf, below *kernel.Decimal) (views.SalePreview, error) {
	if err := s.checkOwner(ctx, by); err != nil {
		return views.SalePreview{}, err
	}
	if err := of.Validate(); err != nil {
		return views.SalePreview{}, fmt.Errorf("previewing a sale: %w", err)
	}
	got, err := s.core.Preview(ctx, of, below)
	if err != nil {
		return views.SalePreview{}, fmt.Errorf("previewing a sale: %w", err)
	}
	return got, nil
}

// Begin asks for the owner's signature of the sale.
func (s *Sales) Begin(ctx context.Context, by Caller, order *views.SaleOrder) (Ceremony, error) {
	if err := s.checkOwner(ctx, by); err != nil {
		return Ceremony{}, err
	}
	if err := order.Validate(); err != nil {
		return Ceremony{}, fmt.Errorf("beginning a sale: %w", err)
	}
	got, err := s.core.Begin(ctx, by, order)
	if err != nil {
		return Ceremony{}, fmt.Errorf("beginning a sale: %w", err)
	}
	return got, nil
}

// Sell sells what the credential, the owner's signature, is of. The caller hanging up doesn't
// stop it, so that no fief is left out of a sale half made.
func (s *Sales) Sell(ctx context.Context, by Caller, ceremony string, credential []byte) (views.SaleResult, error) {
	got, err := s.core.Sell(context.WithoutCancel(ctx), by, ceremony, credential)
	if err != nil {
		return views.SaleResult{}, fmt.Errorf("selling: %w", err)
	}
	return got, nil
}

// Cancel cancels the owner's own sale order.
func (s *Sales) Cancel(ctx context.Context, by Caller, order string) error {
	if err := s.checkOwner(ctx, by); err != nil {
		return err
	}
	if err := s.core.Cancel(ctx, by, order); err != nil {
		return fmt.Errorf("cancelling a sale: %w", err)
	}
	return nil
}

func (s *Sales) checkOwner(ctx context.Context, by Caller) error {
	if err := s.owners.CheckOwner(ctx, by.Origin, by.SessionToken); err != nil {
		return fmt.Errorf("checking the owner: %w", err)
	}
	return nil
}

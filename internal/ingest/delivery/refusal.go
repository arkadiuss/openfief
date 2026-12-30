package delivery

import (
	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// textUnavailable is what a connector says when it couldn't do its work.
const textUnavailable kernel.PublicText = "The connector couldn't finish this. Try again later." //nolint:errname // a text to show (kernel.PublicText)

// Refusal is the Connect error with code a connector answers err with. The
// core shows its message to the owner, so it is the text written for err
// (kernel.PublicTextOr), never err's own, which holds the chain of what
// wrapped it and may quote the file. An input nobody wrote a text for is
// refused with general, one or two sentences of the connector's own.
func Refusal(code connect.Code, err error, general kernel.PublicText) *connect.Error {
	if code != connect.CodeInvalidArgument {
		general = textUnavailable
	}
	return connect.NewError(code, kernel.PublicTextOr(err, general))
}

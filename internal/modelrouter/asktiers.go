package modelrouter

import (
	"errors"
	"fmt"
)

// ErrUnknownAskToolCall reports a tool result of the Ask box's conversation
// that answers no tool call the core handed out in the question: the core
// can't say where its data came from, so the call is refused.
var ErrUnknownAskToolCall = errors.New("a tool result answers no tool call of the question")

// AskToolTiers is the core's own catalog of the Ask box's read-only tools
// (D-203): each tool's name and the tier of the data it reads, or
// DataTierInstructions for a tool that reads none, such as the calculator.
type AskToolTiers map[string]DataTier

// AskRequestTiers returns the data tiers of a call of the Ask box's door,
// each piece's from where it came, never from the tier a caller labelled it
// with (D-206, D-231):
//
//   - the question is the person's own words, which may carry amounts or
//     holdings (T0), and every call holds it, so T0 always;
//   - a system message is the role's fixed instructions and carries no tier;
//   - a user or assistant message is the person's words or the model's,
//     written from what the conversation already holds: T0, which the
//     question adds anyway;
//   - a tool result carries the tier of the tool that made it, by the name the
//     core recorded for its call when the model asked for it (t.HandedCalls):
//     a tool the core's catalog lists has the catalog's tier, a tool the
//     catalog doesn't list is T2 as well (it fails closed: the route must also
//     allow public data), and a tool the call did not offer ran nothing and
//     adds no tier. A result whose call the core never handed out is refused
//     (ErrUnknownAskToolCall);
//   - a question asked with opinions on may hold the thesis a model writes
//     (T1).
func AskRequestTiers(t *AskTicket, msgs []Message, tools AskToolTiers, opinions bool) (DataTierSet, error) {
	tags := []DataTier{DataTierT0}
	if opinions {
		tags = append(tags, DataTierT1)
	}
	for i := range msgs {
		if msgs[i].Role != MessageTool {
			continue
		}
		name, handed := t.HandedCalls[msgs[i].ToolCallID]
		if !handed {
			return nil, ErrUnknownAskToolCall
		}
		tags = append(tags, toolTier(name, tools))
	}
	set, err := NewDataTierSet(tags)
	if err != nil {
		return nil, fmt.Errorf("the Ask box's tiers: %w", err)
	}
	return set, nil
}

// toolTier is the tier a result of the tool name adds: none for a tool that
// was not offered or reads no data, the catalog's, or T2 for a tool the
// catalog doesn't list.
func toolTier(name string, tools AskToolTiers) DataTier {
	if name == "" {
		return DataTierInstructions
	}
	tier, known := tools[name]
	if !known {
		return DataTierT2
	}
	return tier
}

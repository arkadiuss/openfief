package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/plugins/model-openai/openaichat"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
)

// sameIDServer is an OpenAI-compatible server, as some local ones are, that
// gives every tool call the same ID: it answers each request with the next of
// tools, one call of it under id, then with text. It checks that each tool
// result it is sent follows the assistant message holding its call, and
// records a request that breaks that.
type sameIDServer struct {
	id    string
	tools []string

	mu       sync.Mutex
	turn     int
	mismatch string
}

func (s *sameIDServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	var body struct {
		Messages []map[string]json.RawMessage `json:"messages"`
	}
	if err != nil || json.Unmarshal(raw, &body) != nil {
		http.Error(w, "unreadable request", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if bad := unmatchedResult(body.Messages); bad != "" && s.mismatch == "" {
		s.mismatch = bad
	}
	reply := `{"choices":[{"message":{"content":"synthetic answer"},"finish_reason":"stop"}]}`
	if s.turn < len(s.tools) {
		reply = fmt.Sprintf(`{"choices":[{"message":{"content":null,"tool_calls":[{"id":%q,"type":"function",`+
			`"function":{"name":%q,"arguments":"{}"}}]},"finish_reason":"tool_calls"}]}`, s.id, s.tools[s.turn])
	}
	s.turn++
	w.Header().Set("Content-Type", "application/json")
	if _, err := io.WriteString(w, reply); err != nil {
		return // the client went away; the test sees its own error
	}
}

// unmatchedResult describes the first tool message of msgs whose tool_call_id
// no tool call of the assistant message before its run of tool messages
// holds, "" when every result matches a call.
func unmatchedResult(msgs []map[string]json.RawMessage) string {
	calls := map[string]bool{}
	for i, m := range msgs {
		var role string
		if json.Unmarshal(m["role"], &role) != nil {
			return fmt.Sprintf("message %d has no role", i)
		}
		if role != "tool" {
			calls = callIDsOf(m)
			continue
		}
		var id string
		if json.Unmarshal(m["tool_call_id"], &id) != nil || !calls[id] {
			return fmt.Sprintf("message %d answers a call the assistant's message before it does not hold", i)
		}
	}
	return ""
}

// callIDsOf returns the IDs of the tool calls of the message m, none for a
// message without them.
func callIDsOf(m map[string]json.RawMessage) map[string]bool {
	var tcs []struct {
		ID string `json:"id"`
	}
	ids := map[string]bool{}
	if json.Unmarshal(m["tool_calls"], &tcs) == nil {
		for _, tc := range tcs {
			ids[tc.ID] = true
		}
	}
	return ids
}

// askWithTools asks p a question as the core's Ask door does, for at most
// three model calls: each answer's calls go back as the assistant's message
// and their results as tool messages under the calls' IDs. It fails t when an
// answer would not pass the core's check (modelrouter.AskTicket.Settle): a call
// without an ID or with one the question already holds. It adds the IDs of
// the calls handed out to held and returns the last answer.
func askWithTools(t *testing.T, p *provider, held map[string]bool) *modelsv1.GenerateResponse {
	t.Helper()
	msgs := []*modelsv1.Message{{Role: modelsv1.MessageRole_MESSAGE_ROLE_SYSTEM, Content: "s"}, userMessage("u")}
	var answer *modelsv1.GenerateResponse
	for round := 1; round <= 3; round++ {
		resp, err := p.Generate(t.Context(), connect.NewRequest(&modelsv1.GenerateRequest{
			Model: "capable", Messages: msgs, Tools: []*modelsv1.Tool{
				{Name: "show", ParametersSchemaJson: `{"type":"object"}`},
				{Name: "quote", ParametersSchemaJson: `{"type":"object"}`},
			},
		}))
		if err != nil {
			t.Fatalf("round %d: Generate: %v", round, err)
		}
		answer = resp.Msg
		if len(answer.GetToolCalls()) == 0 {
			break
		}
		msgs = append(msgs, &modelsv1.Message{Role: modelsv1.MessageRole_MESSAGE_ROLE_ASSISTANT, ToolCalls: answer.GetToolCalls()})
		for _, tc := range answer.GetToolCalls() {
			if tc.GetId() == "" || held[tc.GetId()] {
				t.Fatalf("round %d: a call's ID %q is empty or held: the core would refuse the answer", round, tc.GetId())
			}
			held[tc.GetId()] = true
			msgs = append(msgs, &modelsv1.Message{Role: modelsv1.MessageRole_MESSAGE_ROLE_TOOL, ToolCallId: tc.GetId(), Content: "result"})
		}
	}
	return answer
}

// TestAQuestionRoundTripsOnAServerThatReusesToolCallIDs asks a two-round
// tool-using question through Generate, as the core's Ask door does, of a
// server that gives every tool call the same ID, or none: every answer passes
// the core's check, the question ends in text, and every tool result the
// server is sent follows its call.
func TestAQuestionRoundTripsOnAServerThatReusesToolCallIDs(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"call_0", "0", ""} {
		t.Run(fmt.Sprintf("id %q", id), func(t *testing.T) {
			t.Parallel()
			srv := &sameIDServer{id: id, tools: []string{"show", "quote"}}
			hs := httptest.NewServer(srv)
			t.Cleanup(hs.Close)
			_, p := newProvider(t, textReply)
			p.chat = &openaichat.Client{HTTP: hs.Client(), BaseURL: hs.URL + "/v1", Key: func() (string, error) { return fakeKey, nil }}
			held := map[string]bool{}
			answer := askWithTools(t, p, held)
			srv.mu.Lock()
			defer srv.mu.Unlock()
			if answer.GetContent() != "synthetic answer" || srv.turn != 3 || len(held) != 2 {
				t.Errorf("after %d calls the answer is %v, with %d calls handed out; want the text after two tool rounds", srv.turn, answer, len(held))
			}
			if srv.mismatch != "" {
				t.Errorf("the provider was sent a tool result without its call: %s", srv.mismatch)
			}
		})
	}
}

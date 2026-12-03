package harness

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// The ids the fake session and its block answer to, in the shape Rex gives them.
const (
	FakeSession = "session:01a23c23-23a5-76d2-b90c-926606ea1cc1"
	FakeBlock   = "block:01a23c23-23a5-7747-ad30-0ddf4a833b2d"
)

// Rex is the fake rex CLI, answering in the JSON shapes the live server answered in, so a
// regression is caught without a run that reaches the server and leaves a session in Tim's
// app. A refusal comes back the way the real CLI gives one: a line of text and a non-zero
// exit, which the runner hands on as an error.
//
// Calls is every argv as it was given. Events is the same calls named for what they do
// to the on-call session — `status`, `esc`, `paste <text>`, `new <argv>` — with a write's
// JSON decoded, since that is what a test asks about and a prompt quoted inside JSON is
// not the prompt.
type Rex struct {
	Calls       []string
	Events      []string
	HasSession  bool
	Unreachable bool

	// The agent waiting on a question, and a write the server refuses.
	BlockedSend bool
	SendFails   bool

	// A session there is nothing left of, an esc the server refuses outright, and an agent
	// that took the esc and stayed on its question anyway.
	SessionGone bool
	EscRefused  bool
	EscIgnored  bool

	// The terminal after its Claude Code exited: the wrapper's login shell in front, and no
	// status from anything. StaleStatus is the same terminal after a Claude Code that was
	// killed and so never took its status back: the record stays, its owner gone.
	ShellOnly   bool
	StaleStatus bool

	// An agent goes on reporting `blocked` for a moment after the esc, because the key
	// arriving is not the agent acting on it. EscLag is how many status reads that takes
	// here; the real one was measured taking one.
	EscLag  int
	escSent bool
}

func (r *Rex) status() string {
	if r.BlockedSend {
		return "blocked"
	}
	return "working"
}

func (r *Rex) live() bool { return r.HasSession && !r.SessionGone }

func (r *Rex) event(e string) { r.Events = append(r.Events, e) }

// The ids are the real ones' shape and nothing more; a test reads the label.
func (r *Rex) Run(args ...string) ([]byte, error) {
	line := strings.Join(args, " ")
	r.Calls = append(r.Calls, line)

	if r.Unreachable {
		return nil, fmt.Errorf("rex %s failed: exit status 1: Error: no server is listening", line)
	}
	notFound := fmt.Errorf("rex %s failed: exit status 3: Error: block target %q not found", line, FakeBlock)

	switch {
	case line == "ls --json":
		r.event("ls")
		sessions := `{"session_id":"session:01a23ba3-2044-7488-977f-07e05feba1ff","label":"repeek"}`
		if r.live() {
			sessions += `,{"session_id":"` + FakeSession + `","label":"oncall-disk"}`
		}
		return []byte(`{"sessions":[` + sessions + `]}`), nil

	case strings.HasPrefix(line, "block ls -s "+FakeSession):
		r.event("blocks oncall-disk")
		if !r.live() {
			return nil, notFound
		}
		return []byte(`{"blocks":[{"block_id":"` + FakeBlock + `","label":"shell","creator_name":"com.superlogical.terminal","flavor":"com.superlogical.terminal.shell","host_id":"58a7dbdc-416f-48d8-ae30-4369b3344421","placement":"placed","window_id":"window:01a23c23-23af-7bc3-9de6-4a2e2652ee77"}]}`), nil

	case strings.HasPrefix(line, "block call -s "+FakeSession+" -b "+FakeBlock+" "):
		if !r.live() {
			return nil, notFound
		}
		return r.call(args[6], args[7:])

	case len(args) > 0 && args[0] == "new":
		r.event("new " + strings.Join(args[1:], " "))
		r.HasSession, r.SessionGone = true, false
		return []byte(`{"session_id":"` + FakeSession + `","initial_windows":[{"window_id":"window:01a23c23-23af-7bc3-9de6-4a2e2652ee77","block_ids":["` + FakeBlock + `"],"revision":1}]}`), nil
	}

	return nil, fmt.Errorf("the fake rex was asked something it does not answer: %s", line)
}

func (r *Rex) call(method string, rest []string) ([]byte, error) {
	switch method {
	case "program_status":
		r.event("status oncall-disk")
		if r.ShellOnly {
			return []byte(`{"records":[]}`), nil
		}
		// Read before the lag is counted down, so EscLag of one is one read that still says
		// blocked rather than none.
		status := r.status()
		if r.escSent && !r.EscIgnored && r.EscLag > 0 {
			r.EscLag--
			if r.EscLag == 0 {
				r.BlockedSend = false
			}
		}
		kind := ""
		if status == "blocked" {
			kind = `"kind":"question","msg":"answer: Which option? (Clear the cache · Leave it)",`
		}
		return []byte(fmt.Sprintf(`{"records":[{"state":%q,%s"app":"claude-code","effective_app":"claude-code","updated_at":"2026-12-03T13:41:07.456792Z","owner":{"pid":95740,"name":"bash"}}]}`,
			status, kind)), nil

	case "process":
		r.event("process oncall-disk")
		// The wrapper's sh leads the foreground group while Claude Code runs in it, which is
		// why the owner of its status is the sh and not Claude Code; the login shell after it
		// leads a group of its own.
		if r.ShellOnly || r.StaleStatus {
			return []byte(`{"last_exit":null,"child":{"pid":95740,"user_id":501,"user":"x","name":"bash","path":"/bin/bash","invoked_path":"/bin/bash","argv0":"/bin/sh","cwd":"/Users/x/.mac-mini"},"foreground":{"pid":8106,"user_id":501,"user":"x","name":"zsh","path":"/bin/zsh","invoked_path":"/bin/zsh","argv0":"/bin/zsh","cwd":"/Users/x/.mac-mini"},"ancestors":[{"pid":95740,"user_id":501,"user":"x","name":"bash","path":"/bin/bash","invoked_path":"/bin/bash","argv0":"/bin/sh","cwd":"/Users/x/.mac-mini"}],"home":"/Users/x"}`), nil
		}
		return []byte(`{"last_exit":null,"child":{"pid":95740,"user_id":501,"user":"x","name":"bash","path":"/bin/bash","invoked_path":"/bin/bash","argv0":"/bin/sh","cwd":"/Users/x/.mac-mini"},"foreground":{"pid":95740,"user_id":501,"user":"x","name":"bash","path":"/bin/bash","invoked_path":"/bin/bash","argv0":"/bin/sh","cwd":"/Users/x/.mac-mini"},"home":"/Users/x"}`), nil

	case "write":
		var in struct{ Data string }
		if len(rest) != 1 || json.Unmarshal([]byte(rest[0]), &in) != nil {
			return nil, fmt.Errorf("rex block call write failed: exit status 2: Error: invalid arguments %v", rest)
		}
		if in.Data == "\x1b" {
			r.event("esc oncall-disk")
			if r.EscRefused {
				return nil, fmt.Errorf("rex block call write failed: exit status 1: Error: the terminal has exited")
			}
			r.escSent = true
			if !r.EscIgnored && r.EscLag == 0 {
				r.BlockedSend = false
			}
			return []byte(`{"bytes_written":1}`), nil
		}

		text, ok := strings.CutPrefix(in.Data, "\x1b[200~")
		text, closed := strings.CutSuffix(text, "\x1b[201~\r")
		if !ok || !closed {
			r.event("typed oncall-disk " + in.Data)
		} else {
			r.event("paste oncall-disk " + text)
		}
		if r.SendFails {
			return nil, fmt.Errorf("rex block call write failed: exit status 1: Error: the terminal has exited")
		}
		return []byte(fmt.Sprintf(`{"bytes_written":%d}`, len(in.Data))), nil
	}
	return nil, fmt.Errorf("the fake rex was asked for a method it does not answer: %s", method)
}

func (r *Rex) Said(substring string) bool {
	for _, e := range r.Events {
		if strings.Contains(e, substring) {
			return true
		}
	}
	return false
}

// Whether rex was asked to do this at all, by the event it starts with: a prompt's own
// text quotes words like "paste" and "new", so a substring is no test of that.
func (r *Rex) Ran(event string) bool {
	for _, e := range r.Events {
		if e == event || strings.HasPrefix(e, event+" ") {
			return true
		}
	}
	return false
}

func (r *Rex) Count(substring string) int {
	n := 0
	for _, e := range r.Events {
		n += strings.Count(e, substring)
	}
	return n
}

// The last call that carried a prompt, which is a paste for a session that was already
// open and the new session itself for one this call started: the first task is the
// program's own argument rather than typed.
func (r *Rex) Prompt() string {
	for i := len(r.Events) - 1; i >= 0; i-- {
		if strings.HasPrefix(r.Events[i], "paste ") || strings.HasPrefix(r.Events[i], "new ") {
			return r.Events[i]
		}
	}
	return ""
}

func AssertOrder(t *testing.T, r *Rex, want ...string) {
	t.Helper()

	at := -1
	for _, event := range want {
		found := -1
		for i := at + 1; i < len(r.Events); i++ {
			if strings.Contains(r.Events[i], event) {
				found = i
				break
			}
		}
		if found < 0 {
			t.Fatalf("%q did not come after the event before it: %v", event, r.Events)
		}
		at = found
	}
}

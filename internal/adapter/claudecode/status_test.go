package claudecode

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// hook builds a hook record received at clock time hms on the test day.
func hook(t *testing.T, hms, event, tool, note string) hookRecord {
	t.Helper()
	return hookRecord{ReceivedAt: at(t, "2026-10-17T"+hms+"Z"), Event: event, SessionID: "s", ToolName: tool, NotificationType: note}
}

// reg builds a registry entry whose status changed at clock time hms.
func reg(t *testing.T, status, waitingFor, hms string) registryEntry {
	t.Helper()
	return registryEntry{SessionID: "s", Status: status, WaitingFor: waitingFor, StatusUpdatedAt: at(t, "2026-10-17T"+hms+"Z").UnixMilli()}
}

// TestStatusRules is AC2: every ADR 0008 state and precedence case.
func TestStatusRules(t *testing.T) {
	question := &toolCall{ID: "q", Name: askUserQuestionTool, At: at(t, "2026-10-17T10:00:01Z")}
	permBash := hook(t, "10:00:01", "PermissionRequest", "Bash", "")
	for _, c := range []struct {
		name      string
		reg       registryEntry
		question  *toolCall
		hooks     []hookRecord
		want      string
		wantFacts []string // checked when set
	}{
		{
			name:  "question beats permission",
			reg:   reg(t, "busy", "", "10:00:00"),
			hooks: []hookRecord{permBash, hook(t, "10:00:02", "PreToolUse", askUserQuestionTool, "")},
			want:  session.StatusWaitingQuestion,
			wantFacts: []string{
				"hook: PreToolUse for AskUserQuestion at 2026-10-17T10:00:02Z",
			},
		},
		{
			name: "AskUserQuestion fires PreToolUse, PermissionRequest, permission_prompt",
			reg:  reg(t, "busy", "", "10:00:00"),
			hooks: []hookRecord{
				hook(t, "10:00:01", "PreToolUse", askUserQuestionTool, ""),
				hook(t, "10:00:01", "PermissionRequest", askUserQuestionTool, ""),
				hook(t, "10:00:07", "Notification", "", "permission_prompt"),
			},
			want:      session.StatusWaitingQuestion,
			wantFacts: []string{"hook: PreToolUse for AskUserQuestion at 2026-10-17T10:00:01Z"},
		},
		{
			name:     "question from the transcript only, registry waiting",
			reg:      reg(t, "waiting", "input needed", "10:00:02"),
			question: question,
			want:     session.StatusWaitingQuestion,
			wantFacts: []string{
				"transcript: AskUserQuestion at 2026-10-17T10:00:01Z has no tool_result",
				`registry: status "waiting", waitingFor "input needed" since 2026-10-17T10:00:02Z`,
			},
		},
		{
			name:     "transcript question stands after a newer busy registry status",
			reg:      reg(t, "busy", "", "10:00:05"),
			question: question,
			want:     session.StatusWaitingQuestion,
		},
		{
			name:  "tool PermissionRequest beats busy",
			reg:   reg(t, "busy", "", "10:00:00"),
			hooks: []hookRecord{permBash},
			want:  session.StatusWaitingPermission,
			wantFacts: []string{
				"hook: PermissionRequest for Bash at 2026-10-17T10:00:01Z",
			},
		},
		{
			name: "registry-only permission",
			reg:  reg(t, "waiting", "permission prompt", "10:00:00"),
			want: session.StatusWaitingPermission,
			wantFacts: []string{
				`registry: status "waiting", waitingFor "permission prompt" since 2026-10-17T10:00:00Z`,
			},
		},
		{
			name:  "permission from hook and registry",
			reg:   reg(t, "waiting", "permission prompt", "10:00:02"),
			hooks: []hookRecord{permBash, hook(t, "10:00:07", "Notification", "", "permission_prompt")},
			want:  session.StatusWaitingPermission,
			wantFacts: []string{
				"hook: PermissionRequest for Bash at 2026-10-17T10:00:01Z",
				`registry: status "waiting", waitingFor "permission prompt" since 2026-10-17T10:00:02Z`,
			},
		},
		{
			name:      "permission_prompt Notification only",
			reg:       reg(t, "busy", "", "10:00:00"),
			hooks:     []hookRecord{hook(t, "10:00:07", "Notification", "", "permission_prompt")},
			want:      session.StatusWaitingPermission,
			wantFacts: []string{"hook: Notification permission_prompt at 2026-10-17T10:00:07Z"},
		},
		{
			name: "input needed passes through",
			reg:  reg(t, "waiting", "input needed", "10:00:00"),
			want: "waiting: input needed",
			wantFacts: []string{
				`registry: status "waiting", waitingFor "input needed" since 2026-10-17T10:00:00Z`,
			},
		},
		{
			name:      "working",
			reg:       reg(t, "busy", "", "10:00:00"),
			want:      session.StatusWorking,
			wantFacts: []string{`registry: status "busy" since 2026-10-17T10:00:00Z`},
		},
		{
			name:      "idle",
			reg:       reg(t, "idle", "", "10:00:00"),
			want:      session.StatusIdle,
			wantFacts: []string{`registry: status "idle" since 2026-10-17T10:00:00Z`},
		},
		{
			name:  "idle_prompt after the registry status change",
			reg:   reg(t, "idle", "", "10:00:00"),
			hooks: []hookRecord{hook(t, "10:01:00", "Notification", "", "idle_prompt")},
			want:  session.StatusIdleLong,
			wantFacts: []string{
				`registry: status "idle" since 2026-10-17T10:00:00Z`,
				"hook: Notification idle_prompt at 2026-10-17T10:01:00Z",
			},
		},
		{
			name:  "idle_prompt before the registry status change",
			reg:   reg(t, "idle", "", "10:02:00"),
			hooks: []hookRecord{hook(t, "10:01:00", "Notification", "", "idle_prompt")},
			want:  session.StatusIdle,
		},
		{
			name:  "PostToolUse clears a permission",
			reg:   reg(t, "busy", "", "10:00:00"),
			hooks: []hookRecord{permBash, hook(t, "10:00:09", "PostToolUse", "Bash", "")},
			want:  session.StatusWorking,
		},
		{
			name:  "PostToolUseFailure clears a permission",
			reg:   reg(t, "busy", "", "10:00:00"),
			hooks: []hookRecord{permBash, hook(t, "10:00:09", "PostToolUseFailure", "Bash", "")},
			want:  session.StatusWorking,
		},
		{
			name:  "Stop clears a permission",
			reg:   reg(t, "busy", "", "10:00:00"),
			hooks: []hookRecord{permBash, hook(t, "10:00:09", "Stop", "", "")},
			want:  session.StatusWorking,
		},
		{
			name:  "UserPromptSubmit clears a permission",
			reg:   reg(t, "busy", "", "10:00:00"),
			hooks: []hookRecord{permBash, hook(t, "10:00:09", "UserPromptSubmit", "", "")},
			want:  session.StatusWorking,
		},
		{
			name: "PostToolUse for AskUserQuestion clears the question",
			reg:  reg(t, "busy", "", "10:00:00"),
			hooks: []hookRecord{
				hook(t, "10:00:01", "PreToolUse", askUserQuestionTool, ""),
				hook(t, "10:00:09", "PostToolUse", askUserQuestionTool, ""),
			},
			want: session.StatusWorking,
		},
		{
			name:  "Stop clears an idle_prompt",
			reg:   reg(t, "idle", "", "10:00:00"),
			hooks: []hookRecord{hook(t, "10:01:00", "Notification", "", "idle_prompt"), hook(t, "10:01:05", "Stop", "", "")},
			want:  session.StatusIdle,
		},
		{
			name:      "newer busy registry status clears a permission",
			reg:       reg(t, "busy", "", "10:00:05"),
			hooks:     []hookRecord{permBash},
			want:      session.StatusWorking,
			wantFacts: []string{`registry: status "busy" since 2026-10-17T10:00:05Z`},
		},
		{
			name:  "newer idle registry status clears a question hook",
			reg:   reg(t, "idle", "", "10:00:05"),
			hooks: []hookRecord{hook(t, "10:00:01", "PreToolUse", askUserQuestionTool, "")},
			want:  session.StatusIdle,
		},
		{
			name:  "newer waiting registry status does not clear a permission",
			reg:   reg(t, "waiting", "input needed", "10:00:05"),
			hooks: []hookRecord{permBash},
			want:  session.StatusWaitingPermission,
		},
		{
			name:      "agent_needs_input changes nothing",
			reg:       reg(t, "idle", "", "10:00:00"),
			hooks:     []hookRecord{hook(t, "10:00:30", "Notification", "", "agent_needs_input")},
			want:      session.StatusIdle,
			wantFacts: []string{`registry: status "idle" since 2026-10-17T10:00:00Z`},
		},
		{
			name:      "no registry status",
			reg:       registryEntry{SessionID: "s"},
			want:      statusUnknown,
			wantFacts: []string{"registry: no status field"},
		},
		{
			name: "waiting with no waitingFor passes through",
			reg:  reg(t, "waiting", "", "10:00:00"),
			want: "waiting",
		},
		{
			name:      "unrecognised registry status passes through",
			reg:       reg(t, "compacting", "", "10:00:00"),
			want:      "compacting",
			wantFacts: []string{`registry: status "compacting" since 2026-10-17T10:00:00Z`},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, facts := statusOf(c.reg, c.question, hookFactsOf(c.hooks, msTime(clearedAt(registryEntry{}, c.reg))))
			if got != c.want {
				t.Errorf("status %q, want %q (facts %q)", got, c.want, facts)
			}
			if c.wantFacts != nil && !slices.Equal(facts, c.wantFacts) {
				t.Errorf("facts\n got %q\nwant %q", facts, c.wantFacts)
			}
			checkFacts(t, facts)
		})
	}
}

// checkFacts is AC4 for one status: the facts are non-empty and each names
// its source.
func checkFacts(t *testing.T, facts []string) {
	t.Helper()
	if len(facts) == 0 {
		t.Error("no status facts")
	}
	for _, f := range facts {
		if !strings.HasPrefix(f, "registry: ") && !strings.HasPrefix(f, "transcript: ") && !strings.HasPrefix(f, "hook: ") {
			t.Errorf("fact %q names no source", f)
		}
	}
}

// TestAgentNeedsInputChangesNothing: for every state, adding an
// agent_needs_input Notification leaves status and facts as they were (owner
// decision 8).
func TestAgentNeedsInputChangesNothing(t *testing.T) {
	needs := hook(t, "10:00:30", "Notification", "", "agent_needs_input")
	for _, r := range []registryEntry{
		reg(t, "idle", "", "10:00:00"), reg(t, "busy", "", "10:00:00"),
		reg(t, "waiting", "input needed", "10:00:00"), reg(t, "waiting", "permission prompt", "10:00:00"),
	} {
		s1, f1 := statusOf(r, nil, hookFactsOf(nil, time.Time{}))
		s2, f2 := statusOf(r, nil, hookFactsOf([]hookRecord{needs}, time.Time{}))
		if s1 != s2 || !slices.Equal(f1, f2) {
			t.Errorf("%s: %q %q became %q %q", r.Status, s1, f1, s2, f2)
		}
	}
}

func TestExitedStatus(t *testing.T) {
	written := at(t, "2026-10-17T18:11:40Z")
	e := &registryEntry{PID: 4410}
	for _, c := range []struct {
		e       *registryEntry
		present bool
		want    string
	}{
		{nil, false, "registry: no entry names this session"},
		{e, true, "registry: entry for pid 4410 has no live process"},
		{e, false, "registry: entry for pid 4410 removed"},
	} {
		status, facts := exitedStatus(c.e, c.present, written)
		want := []string{c.want, "transcript: last written 2026-10-17T18:11:40Z"}
		if status != session.StatusExited || !slices.Equal(facts, want) {
			t.Errorf("got %q %q, want exited %q", status, facts, want)
		}
		checkFacts(t, facts)
	}
}

// TestStatusRulesTakeNoClock is part of AC10: no parameter of the rules is a
// time, a duration or a function that could supply one.
func TestStatusRulesTakeNoClock(t *testing.T) {
	typ := reflect.TypeOf(statusOf)
	for i := range typ.NumIn() {
		in := typ.In(i)
		if in == reflect.TypeFor[time.Time]() || in == reflect.TypeFor[time.Duration]() || in.Kind() == reflect.Func {
			t.Errorf("statusOf parameter %d is %v", i, in)
		}
	}
}

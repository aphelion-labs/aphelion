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

// fct builds a fact whose source recorded clock time hms on the test day, or
// no time when hms is empty.
func fct(t *testing.T, text, hms string) session.Fact {
	t.Helper()
	if hms == "" {
		return session.Fact{Text: text}
	}
	return session.Fact{Text: text, At: at(t, "2026-10-17T"+hms+"Z")}
}

// TestStatusRules is AC2: every ADR 0008 state and precedence case. The facts
// cover each row of the table in design.md of issue #72, "Status and facts",
// that a live session can produce.
func TestStatusRules(t *testing.T) {
	question := &toolCall{ID: "q", Name: askUserQuestionTool, At: at(t, "2026-10-17T10:00:01Z")}
	permBash := hook(t, "10:00:01", "PermissionRequest", "Bash", "")
	for _, c := range []struct {
		name      string
		reg       registryEntry
		question  *toolCall
		hooks     []hookRecord
		want      string
		wantFacts []session.Fact // checked when set
	}{
		{
			name:      "question beats permission",
			reg:       reg(t, "busy", "", "10:00:00"),
			hooks:     []hookRecord{permBash, hook(t, "10:00:02", "PreToolUse", askUserQuestionTool, "")},
			want:      session.StatusWaitingQuestion,
			wantFacts: []session.Fact{fct(t, "Asked a question (hook)", "10:00:02")},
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
			wantFacts: []session.Fact{fct(t, "Asked a question (hook)", "10:00:01")},
		},
		{
			name:      "question from a PermissionRequest for AskUserQuestion",
			reg:       reg(t, "busy", "", "10:00:00"),
			hooks:     []hookRecord{hook(t, "10:00:03", "PermissionRequest", askUserQuestionTool, "")},
			want:      session.StatusWaitingQuestion,
			wantFacts: []session.Fact{fct(t, "Asked a question (hook)", "10:00:03")},
		},
		{
			name:     "question from the transcript only, registry waiting",
			reg:      reg(t, "waiting", "input needed", "10:00:02"),
			question: question,
			want:     session.StatusWaitingQuestion,
			wantFacts: []session.Fact{
				fct(t, "Asked a question, no answer yet (transcript)", "10:00:01"),
				fct(t, "Waiting for input needed (registry)", "10:00:02"),
			},
		},
		{
			name:     "transcript question stands after a newer busy registry status",
			reg:      reg(t, "busy", "", "10:00:05"),
			question: question,
			want:     session.StatusWaitingQuestion,
		},
		{
			name:      "tool PermissionRequest beats busy",
			reg:       reg(t, "busy", "", "10:00:00"),
			hooks:     []hookRecord{permBash},
			want:      session.StatusWaitingPermission,
			wantFacts: []session.Fact{fct(t, "Asked to use Bash (hook)", "10:00:01")},
		},
		{
			name:      "PermissionRequest with no tool recorded",
			reg:       reg(t, "busy", "", "10:00:00"),
			hooks:     []hookRecord{hook(t, "10:00:04", "PermissionRequest", "", "")},
			want:      session.StatusWaitingPermission,
			wantFacts: []session.Fact{fct(t, "Asked for permission (hook)", "10:00:04")},
		},
		{
			name:      "registry-only permission",
			reg:       reg(t, "waiting", "permission prompt", "10:00:00"),
			want:      session.StatusWaitingPermission,
			wantFacts: []session.Fact{fct(t, "Waiting for permission prompt (registry)", "10:00:00")},
		},
		{
			name:  "permission from hook and registry",
			reg:   reg(t, "waiting", "permission prompt", "10:00:02"),
			hooks: []hookRecord{permBash, hook(t, "10:00:07", "Notification", "", "permission_prompt")},
			want:  session.StatusWaitingPermission,
			wantFacts: []session.Fact{
				fct(t, "Asked to use Bash (hook)", "10:00:01"),
				fct(t, "Waiting for permission prompt (registry)", "10:00:02"),
			},
		},
		{
			name:      "permission_prompt Notification only",
			reg:       reg(t, "busy", "", "10:00:00"),
			hooks:     []hookRecord{hook(t, "10:00:07", "Notification", "", "permission_prompt")},
			want:      session.StatusWaitingPermission,
			wantFacts: []session.Fact{fct(t, "Asked for permission (hook)", "10:00:07")},
		},
		{
			name:      "input needed passes through",
			reg:       reg(t, "waiting", "input needed", "10:00:00"),
			want:      "waiting: input needed",
			wantFacts: []session.Fact{fct(t, "Waiting for input needed (registry)", "10:00:00")},
		},
		{
			name:      "working",
			reg:       reg(t, "busy", "", "10:00:00"),
			want:      session.StatusWorking,
			wantFacts: []session.Fact{fct(t, "Busy (registry)", "10:00:00")},
		},
		{
			name:      "a waitingFor on a status other than waiting",
			reg:       reg(t, "busy", "input needed", "10:00:00"),
			want:      session.StatusWorking,
			wantFacts: []session.Fact{fct(t, "Busy, waiting for input needed (registry)", "10:00:00")},
		},
		{
			name:      "idle",
			reg:       reg(t, "idle", "", "10:00:00"),
			want:      session.StatusIdle,
			wantFacts: []session.Fact{fct(t, "Idle (registry)", "10:00:00")},
		},
		{
			name:  "idle_prompt after the registry status change",
			reg:   reg(t, "idle", "", "10:00:00"),
			hooks: []hookRecord{hook(t, "10:01:00", "Notification", "", "idle_prompt")},
			want:  session.StatusIdleLong,
			wantFacts: []session.Fact{
				fct(t, "Idle (registry)", "10:00:00"),
				fct(t, "Reported idle (hook)", "10:01:00"),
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
			wantFacts: []session.Fact{fct(t, "Busy (registry)", "10:00:05")},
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
			wantFacts: []session.Fact{fct(t, "Idle (registry)", "10:00:00")},
		},
		{
			name:      "no registry status",
			reg:       registryEntry{SessionID: "s"},
			want:      statusUnknown,
			wantFacts: []session.Fact{fct(t, "No status (registry)", "")},
		},
		{
			name:      "waiting with no waitingFor passes through",
			reg:       reg(t, "waiting", "", "10:00:00"),
			want:      "waiting",
			wantFacts: []session.Fact{fct(t, "Waiting (registry)", "10:00:00")},
		},
		{
			name:      "unrecognised registry status passes through",
			reg:       reg(t, "compacting", "", "10:00:00"),
			want:      "compacting",
			wantFacts: []session.Fact{fct(t, "Compacting (registry)", "10:00:00")},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, facts := statusOf(c.reg, c.question, hookFactsOf(c.hooks, msTime(clearedAt(registryEntry{}, c.reg))))
			if got != c.want {
				t.Errorf("status %q, want %q (facts %v)", got, c.want, facts)
			}
			if c.wantFacts != nil && !slices.EqualFunc(facts, c.wantFacts, session.Fact.Equal) {
				t.Errorf("facts\n got %v\nwant %v", facts, c.wantFacts)
			}
			checkFacts(t, facts)
		})
	}
}

// checkFacts is AC4 for one status: the facts are non-empty and each text
// ends with its source in brackets.
func checkFacts(t *testing.T, facts []session.Fact) {
	t.Helper()
	if len(facts) == 0 {
		t.Error("no status facts")
	}
	for _, f := range facts {
		if !strings.HasSuffix(f.Text, " ("+sourceRegistry+")") && !strings.HasSuffix(f.Text, " ("+sourceTranscript+")") &&
			!strings.HasSuffix(f.Text, " ("+sourceHook+")") {
			t.Errorf("fact %q names no source", f.Text)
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
		if s1 != s2 || !slices.EqualFunc(f1, f2, session.Fact.Equal) {
			t.Errorf("%s: %q %v became %q %v", r.Status, s1, f1, s2, f2)
		}
	}
}

func TestExitedStatus(t *testing.T) {
	written := at(t, "2026-10-17T18:11:40Z")
	e := &registryEntry{PID: 4410}
	wroteFact := fct(t, "Last written (transcript)", "18:11:40")
	for _, c := range []struct {
		e                *registryEntry
		present, renamed bool
		written          time.Time
		want             []session.Fact
	}{
		{nil, false, false, written, []session.Fact{fct(t, "No entry for this session (registry)", ""), wroteFact}},
		{e, true, false, written, []session.Fact{fct(t, "Process 4410 is not live (registry)", ""), wroteFact}},
		{e, false, false, written, []session.Fact{fct(t, "Entry for process 4410 was removed (registry)", ""), wroteFact}},
		{e, false, true, written, []session.Fact{fct(t, "Entry for process 4410 now names another session (registry)", ""), wroteFact}},
		{e, false, false, time.Time{}, []session.Fact{
			fct(t, "Entry for process 4410 was removed (registry)", ""), fct(t, "None found (transcript)", ""),
		}},
	} {
		status, facts := exitedStatus(c.e, c.present, c.renamed, c.written)
		if status != session.StatusExited || !slices.EqualFunc(facts, c.want, session.Fact.Equal) {
			t.Errorf("got %q %v, want exited %v", status, facts, c.want)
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

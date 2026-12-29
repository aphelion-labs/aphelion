package window

import (
	"slices"
	"strings"
	"testing"
)

// The columns share what the list leaves evenly, a line left of each, the
// left ones one column more where it does not divide (side-by-side
// requirements "The sessions on screen share the width evenly", scenarios
// "Two sessions" and "Not divided evenly", and "One more session fits when
// each Neovim keeps its need", scenarios "Room for a second session" and
// "No room for a third"; task 2.1 of change 81).
func TestWidths(t *testing.T) {
	for _, c := range []struct {
		width, listW, n int
		want            []int
	}{
		{160, 40, 2, []int{59, 59}},
		{161, 40, 2, []int{60, 59}},
		{120, 40, 1, []int{79}},
		{120, 40, 2, []int{39, 39}},
		{120, 40, 3, []int{26, 26, 25}},
		{120, 40, 0, nil},
	} {
		if got := Widths(c.width, c.listW, c.n); !slices.Equal(got, c.want) {
			t.Errorf("%d columns beside a list %d wide in %d: %v, want %v", c.n, c.listW, c.width, got, c.want)
		}
	}
}

// alt-g goes from the list to the agent of the session used last that shows
// one, whatever its place, and nowhere without one (agents requirement
// "alt-g stays in its column").
func TestAltG(t *testing.T) {
	cols := []Column{{Code: "%1", Agent: "%2", ID: "a"}, {Code: "%3", ID: "b"}, {Agent: "%4", ID: "c"}}
	for _, c := range []struct {
		used []int
		want string
	}{{[]int{0, 1, 2}, "a"}, {[]int{1, 2, 0}, "c"}, {[]int{2, 0, 1}, "c"}, {[]int{1}, ""}, {nil, ""}} {
		got, ok := Screen{Columns: cols, Used: c.used}.AltG()
		if got.ID != c.want || ok != (c.want != "") {
			t.Errorf("with %v used alt-g goes to %q (%v), want %q", c.used, got.ID, ok, c.want)
		}
	}
}

// The heir of each pane on screen is the upper area of the column on its
// left, or the list; an agent's is the code above it (tui requirement "An
// editor the user ends leaves its place"; task 7.4 of change 81).
func TestHeirs(t *testing.T) {
	sc := Screen{List: "%0", Columns: []Column{{Code: "%1", Agent: "%2"}, {Code: "%12"}, {Agent: "%3"}}}
	if got, want := sc.heirs(), " %1=%0 %2=%1 %12=%1 %3=%12 "; got != want {
		t.Errorf("heirs %q, want %q", got, want)
	}
	if got := (Screen{List: "%0"}).heirs(); got != " " {
		t.Errorf("heirs %q with nothing on screen, want none", got)
	}
}

// The columns come from tmux's layout text as tmux 3.6 and 3.2a write it,
// also one with a cell beside a pane inside a column (task 2.2 of change 81).
func TestLayoutColumns(t *testing.T) {
	for _, c := range []struct {
		layout string
		want   [][]string
	}{
		{"b25d,80x24,0,0,0", [][]string{{"%0"}}},
		{"9c63,160x40,0,0{40x40,0,0,0,119x40,41,0[119x20,41,0,1,119x19,41,21,2]}", [][]string{{"%0"}, {"%1", "%2"}}},
		{"5f29,160x40,0,0{40x40,0,0,0,59x40,41,0[59x20,41,0,1,59x19,41,21,2],59x40,101,0,3}", [][]string{{"%0"}, {"%1", "%2"}, {"%3"}}},
		{"c137,160x40,0,0{40x40,0,0,0,119x40,41,0[119x20,41,0,1,119x19,41,21{59x19,41,21,2,59x19,101,21,3}]}", [][]string{{"%0"}, {"%1", "%2", "%3"}}},
		// The list split again over the whole height left of two columns.
		{"0000,160x40,0,0{40x40,0,0,9,119x40,41,0{59x40,41,0[59x20,41,0,1,59x19,41,21,2],59x40,101,0,3}}", [][]string{{"%9"}, {"%1", "%2"}, {"%3"}}},
	} {
		got, err := layoutColumns(c.layout)
		if err != nil || !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("%s: %q, %v; want %q", c.layout, got, err, c.want)
		}
	}
	for _, bad := range []string{"", "80x24", "b25d,80x24,0,0{40x24,0,0,0", "b25d,80x24,0,0[x]"} {
		if got, err := layoutColumns(bad); err == nil {
			t.Errorf("%q gives %q and no error", bad, got)
		}
	}
}

// The layout text is the one tmux 3.6 took for two columns, the first with
// code above an agent, at 160 by 40 (task 2.1 of change 81).
func TestLayoutText(t *testing.T) {
	sc := Screen{Width: 160, Height: 40, List: "%0"}
	got := sc.layout([]Column{{Code: "%1", Agent: "%2"}, {Code: "%3"}}, 40)
	if want := "5f29,160x40,0,0{40x40,0,0,0,59x40,41,0[59x20,41,0,1,59x19,41,21,2],59x40,101,0,3}"; got != want {
		t.Errorf("the layout is\n%s\nwant\n%s", got, want)
	}
}

// Each pane joins next to the pane before it, so that the window's order of
// panes is the order of the layout's cells: beside the list, right of the
// session used last, in its place, and into the column of a session on
// screen, also from another column, which then closes (side-by-side
// requirements "A session on screen is never shown twice", "ctrl-v opens a
// session beside the one used last" and "The session used last"; tasks 2.2,
// 3.1 and 3.3 of change 81; issue #155).
func TestPlace(t *testing.T) {
	ab := []Column{{Code: "%1", Agent: "%2"}, {Code: "%3"}}
	for _, c := range []struct {
		name        string
		cols        []Column
		last        int
		code, agent string
		beside      bool
		cmds        string
		want        []Column
	}{
		{
			"beside the list", nil, -1, "%5", "%6", false,
			"join-pane -d -h -s %5 -t %0 ; join-pane -d -v -s %6 -t %5 ;",
			[]Column{{Code: "%5", Agent: "%6"}},
		},
		{
			"beside, right of the one used last with an agent", ab, 0, "%5", "", true,
			"join-pane -d -h -s %5 -t %2 ;",
			[]Column{{Code: "%1", Agent: "%2"}, {Code: "%5"}, {Code: "%3"}},
		},
		{
			"beside the rightmost", ab, 1, "%5", "%6", true,
			"join-pane -d -h -s %5 -t %3 ; join-pane -d -v -s %6 -t %5 ;",
			[]Column{{Code: "%1", Agent: "%2"}, {Code: "%3"}, {Code: "%5", Agent: "%6"}},
		},
		{
			"in place of code and agent, code alone", ab, 0, "%5", "", false,
			"swap-pane -d -s %5 -t %1 ; join-pane -d -v -s %2 -t %1 ;",
			[]Column{{Code: "%5"}, {Code: "%3"}},
		},
		{
			"in place of code alone, code and agent", ab, 1, "%5", "%6", false,
			"swap-pane -d -s %5 -t %3 ; join-pane -d -v -s %6 -t %5 ;",
			[]Column{{Code: "%1", Agent: "%2"}, {Code: "%5", Agent: "%6"}},
		},
		{
			"in place of code and agent, code and agent", ab, 0, "%5", "%6", false,
			"swap-pane -d -s %5 -t %1 ; swap-pane -d -s %6 -t %2 ;",
			[]Column{{Code: "%5", Agent: "%6"}, {Code: "%3"}},
		},
		{
			"on screen already", ab, 0, "%3", "", true,
			"",
			ab,
		},
		{
			"its hidden agent back below its code", ab, 0, "%3", "%7", false,
			"join-pane -d -v -s %7 -t %3 ;",
			[]Column{{Code: "%1", Agent: "%2"}, {Code: "%3", Agent: "%7"}},
		},
		{
			"its code back above its agent",
			[]Column{{Agent: "%2"}},
			0, "%8", "%2", false,
			"join-pane -d -v -b -s %8 -t %2 ;",
			[]Column{{Code: "%8", Agent: "%2"}},
		},
		{
			"its code from the next column above its agent, whose column the code left closes",
			[]Column{{Agent: "%2"}, {Code: "%3"}, {Code: "%4", Agent: "%5"}},
			1, "%3", "%2", false,
			"join-pane -d -v -b -s %3 -t %2 ;",
			[]Column{{Code: "%3", Agent: "%2"}, {Code: "%4", Agent: "%5"}},
		},
		{
			"its agent from a column further right below its code",
			[]Column{{Code: "%3"}, {Code: "%4", Agent: "%5"}, {Agent: "%2"}},
			2, "%3", "%2", false,
			"join-pane -d -v -s %2 -t %3 ;",
			[]Column{{Code: "%3", Agent: "%2"}, {Code: "%4", Agent: "%5"}},
		},
	} {
		sc := Screen{List: "%0", Columns: c.cols, Last: c.last}
		cmds, cols := sc.place(c.code, c.agent, c.beside)
		if got := strings.Join(cmds, " "); got != c.cmds {
			t.Errorf("%s: the commands are %q, want %q", c.name, got, c.cmds)
		}
		if !slices.Equal(cols, c.want) {
			t.Errorf("%s: the columns are %v, want %v", c.name, cols, c.want)
		}
	}
}

// The list's pane and every column but the last get their widths, the last
// takes the rest, and an agent below code its height (requirement "The
// widths follow the list and the window"; agents requirement "Each session on
// screen keeps its agent below its code", scenario "Two sessions with
// agents": 18 lines of code and 19 of agent at 160 by 40; task 2.1 of change 81).
func TestFitAndHeights(t *testing.T) {
	sc := Screen{Width: 161, Height: 39, List: "%0", Columns: []Column{{Code: "%1", Agent: "%2"}, {Agent: "%3"}}}
	if got, want := sc.fit(40), "resize-pane -t %0 -x 40 ; resize-pane -t %1 -x 60"; got != want {
		t.Errorf("fit is %q, want %q", got, want)
	}
	if got := agentHeight(sc.Height); got != 19 || sc.Height-titles-got != 18 {
		t.Errorf("in 39 lines the agent has %d and the code %d, want 19 and 18", got, sc.Height-titles-got)
	}
}

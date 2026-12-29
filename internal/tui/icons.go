package tui

import "github.com/aphelion-labs/aphelion/internal/session"

// The icons of the window, from the Material Design set of the Nerd Fonts,
// each followed by iconGap (ADR 0053, "Icons"; ADR 0052;
// window-look requirements "Each state has an icon beside its word", "Places
// and areas have icons" and "Each icon takes one cell and a space").
const (
	iconPermission = "\U000F033E" // waiting: permission
	iconQuestion   = "\U000F0186" // waiting: question; the questions' chip
	iconWaiting    = "\U000F009A" // any other waiting status
	iconWorking    = "\U000F0493" // working
	iconBusy       = "\U000F051F" // a status aphelion does not know
	iconIdleLong   = "\U000F0904" // idle 60s+
	iconIdle       = "\U000F03E4" // idle
	iconExited     = "\U000F0156" // exited, an ended agent
	iconCode       = "\U000F0174" // open code without its session; the code's chip
	iconAgent      = "\U000F06A9" // an agent of the window without its session; the agent's chip
	iconFolder     = "\U000F024B" // a folder
	iconBranch     = "\U000F062C" // a branch
	iconFact       = "\U000F02FD" // a fact
	iconAction     = "\U000F08EA" // the latest action, whatever it is (ADR 0009)
	iconList       = "\U000F0572" // the list's chip
	iconHelp       = "\U000F030C" // the key help's chip
	iconLoss       = "\U000F0026" // what goes wrong or gets lost
	iconUnsaved    = "\U000F0F43" // an unsaved file
	// iconOnScreen marks the row of a session on screen (side-by-side
	// requirement "The list marks the sessions on screen"; draft ADR 0061,
	// OD 13).
	iconOnScreen = "\U000F0208"
)

// icons are the icons of the window, in the order of ADR 0053's table, then
// those that later ADRs added.
var icons = []string{
	iconPermission, iconQuestion, iconWaiting, iconWorking, iconBusy, iconIdleLong, iconIdle, iconExited,
	iconCode, iconAgent, iconFolder, iconBranch, iconFact, iconAction, iconList, iconHelp, iconLoss, iconUnsaved,
	iconOnScreen,
}

// iconGap follows every icon, so that an icon that a font draws wider than
// its cell overlaps only its own space (owner, OD 7 of change 125's
// design.md).
const iconGap = " "

// stateIcon is the icon of row r's state.
func stateIcon(r row) string {
	switch r.need {
	case needWaiting:
		switch r.status {
		case session.StatusWaitingPermission:
			return iconPermission
		case session.StatusWaitingQuestion:
			return iconQuestion
		}
		return iconWaiting
	case needWorking:
		return iconWorking
	case needCustom:
		return iconBusy
	case needIdleLong:
		return iconIdleLong
	case needIdle:
		return iconIdle
	case needExited:
		return iconExited
	}
	switch r.status { // the rows of the window's own (needCode)
	case statusAgentEnded:
		return iconExited
	case statusAgentOpen:
		return iconAgent
	}
	return iconCode
}

package examples

import (
	fsm "github.com/noru/strata"
)

// BuildBuggyTracker returns an intentionally flawed FSM that exercises every
// topology check at once:
//
//   - Shadow transition : (open, "assign") is registered twice; the second
//     never fires.
//   - Trap state        : "blocked" has no outgoing transitions and is not
//     final — the machine gets stuck there.
//   - Unreachable state : "archived" has no incoming path from the initial
//     state, so it can never be entered.
//   - No-exit cycle     : "needs_info" ↔ "waiting_for_user" loop forever
//     with no way out to a final state.
//   - Cycle             : "in_progress" ↔ "in_review" can bounce back and
//     forth (though an escape to finals still exists).
func BuildBuggyTracker() *fsm.Machine {
	m, err := fsm.NewBuilder("bug-tracker", fsm.WithHistorySize(50)).
		// ── main flow ──────────────────────────────────────────────────────
		State("open", fsm.AsInitial()).
		State("in_progress").
		State("in_review").
		State("resolved", fsm.AsFinal()).
		State("closed", fsm.AsFinal()).
		State("wont_fix", fsm.AsFinal()).
		// ── problem states ────────────────────────────────────────────────
		State("blocked").           // trap: non-final, no outgoing transitions
		State("archived").          // unreachable: nothing points here from initial
		State("needs_info").        // no-exit cycle member
		State("waiting_for_user").  // no-exit cycle member
		// ── main flow transitions ─────────────────────────────────────────
		Transition("open", "in_progress", "assign").   // active transition
		Transition("open", "in_review", "assign").     // SHADOW: same (open,"assign") key
		Transition("open", "blocked", "block").
		Transition("open", "needs_info", "request_info").
		Transition("in_progress", "in_review", "submit").
		Transition("in_progress", "blocked", "block").
		Transition("in_review", "resolved", "approve").
		Transition("in_review", "in_progress", "reject"). // back-edge: creates cycle
		Transition("in_review", "wont_fix", "close").
		Transition("resolved", "closed", "verify").
		// ── no-exit cycle ─────────────────────────────────────────────────
		Transition("needs_info", "waiting_for_user", "ping").
		Transition("waiting_for_user", "needs_info", "respond").
		// ── unreachable state has a transition, but nothing leads to it ───
		Transition("archived", "in_progress", "reopen").
		Build()
	if err != nil {
		panic(err)
	}
	_ = m.Start()
	return m
}

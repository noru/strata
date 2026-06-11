package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	fsm "github.com/noru/strata"
	"github.com/noru/strata/demo/examples"
	"github.com/noru/strata/dsl"
	"github.com/noru/strata/topology"
)

var machines = map[string]*fsm.Machine{}

// mermaidSources preserves the original Mermaid text for imported machines so
// the editor shows the user's diagram unchanged after Apply.
var mermaidSources = map[string]string{}

var builders = map[string]func() *fsm.Machine{
	"traffic":  examples.BuildTrafficLight,
	"order":    examples.BuildOrderFSM,
	"workflow": examples.BuildBuggyTracker,
	"onramp":   examples.BuildOnRamp,
}

func main() {
	for id, build := range builders {
		machines[id] = build()
	}

	http.HandleFunc("/api/machines", listMachines)
	http.HandleFunc("/api/send", sendEvent)
	http.HandleFunc("/api/reset", resetMachine)
	http.HandleFunc("/api/history", getHistory)
	http.HandleFunc("/api/mermaid", getMermaid)
	http.HandleFunc("/api/import", importMachine)
	http.HandleFunc("/api/topology", getTopology)
	http.Handle("/", http.FileServer(http.Dir("static")))

	fmt.Println("Demo running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func listMachines(w http.ResponseWriter, r *http.Request) {
	type stateInfo struct {
		ID         string   `json:"id"`
		Current    string   `json:"current"`
		Done       bool     `json:"done"`
		SubCurrent string   `json:"subCurrent,omitempty"`
		Events     []string `json:"events"`
	}
	result := map[string]stateInfo{}
	for id, m := range machines {
		current := m.Current()
		eventSet := map[string]struct{}{}
		var events []string
		for _, t := range m.Transitions() {
			if t.From == current {
				if _, seen := eventSet[t.Event]; !seen {
					eventSet[t.Event] = struct{}{}
					events = append(events, t.Event)
				}
			}
		}
		if sub := m.SubMachine(); sub != nil {
			subCurrent := sub.Current()
			for _, t := range sub.Transitions() {
				if t.From == subCurrent {
					if _, seen := eventSet[t.Event]; !seen {
						eventSet[t.Event] = struct{}{}
						events = append(events, t.Event)
					}
				}
			}
		}
		if events == nil {
			events = []string{}
		}
		info := stateInfo{ID: id, Current: current, Done: m.IsFinished(), Events: events}
		if sub := m.SubMachine(); sub != nil {
			info.SubCurrent = sub.Current()
		}
		result[id] = info
	}
	writeJSON(w, result)
}

func sendEvent(w http.ResponseWriter, r *http.Request) {
	machineID := r.URL.Query().Get("machine")
	eventName := r.URL.Query().Get("event")
	m, ok := machines[machineID]
	if !ok {
		http.Error(w, "machine not found", http.StatusNotFound)
		return
	}
	err := m.Send(fsm.Event{Name: eventName})
	if (err == fsm.ErrTransitionNotFound || err == fsm.ErrUnknownEvent) && m.SubMachine() != nil {
		err = m.SendToSub(fsm.Event{Name: eventName})
	}
	resp := map[string]any{"current": m.Current(), "done": m.IsFinished()}
	if sub := m.SubMachine(); sub != nil {
		resp["subCurrent"] = sub.Current()
	}
	if err != nil {
		resp["error"] = err.Error()
	}
	writeJSON(w, resp)
}

func resetMachine(w http.ResponseWriter, r *http.Request) {
	machineID := r.URL.Query().Get("machine")
	build, ok := builders[machineID]
	if !ok {
		http.Error(w, "machine not found", http.StatusNotFound)
		return
	}
	machines[machineID] = build()
	delete(mermaidSources, machineID)
	writeJSON(w, map[string]any{"ok": true})
}

func getHistory(w http.ResponseWriter, r *http.Request) {
	machineID := r.URL.Query().Get("machine")
	m, ok := machines[machineID]
	if !ok {
		http.Error(w, "machine not found", http.StatusNotFound)
		return
	}
	h := m.History()
	if h == nil {
		writeJSON(w, []any{})
		return
	}
	writeJSON(w, h.Entries())
}

func getMermaid(w http.ResponseWriter, r *http.Request) {
	machineID := r.URL.Query().Get("machine")
	m, ok := machines[machineID]
	if !ok {
		http.Error(w, "machine not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	if src, ok := mermaidSources[machineID]; ok {
		fmt.Fprint(w, src)
		return
	}
	fmt.Fprint(w, dsl.ToMermaid(m))
}

func importMachine(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID      string `json:"id"`
		Mermaid string `json:"mermaid"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	if body.ID == "" {
		body.ID = "custom"
	}
	m, err := dsl.FromMermaidAs(body.Mermaid, body.ID, fsm.WithHistorySize(50))
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if err := m.Start(); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	machines[body.ID] = m
	mermaidSources[body.ID] = body.Mermaid
	writeJSON(w, map[string]any{"ok": true})
}

func getTopology(w http.ResponseWriter, r *http.Request) {
	machineID := r.URL.Query().Get("machine")
	m, ok := machines[machineID]
	if !ok {
		http.Error(w, "machine not found", http.StatusNotFound)
		return
	}
	report := topology.Analyze(m)
	type response struct {
		*topology.Report
		Issues bool `json:"Issues"`
	}
	writeJSON(w, response{Report: report, Issues: report.Issues()})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

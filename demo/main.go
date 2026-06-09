package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	fsm "github.com/dxiu/strata"
	"github.com/dxiu/strata/demo/examples"
	"github.com/dxiu/strata/dsl"
)

var machines = map[string]*fsm.Machine{}

var builders = map[string]func() *fsm.Machine{
	"traffic": examples.BuildTrafficLight,
	"order":   examples.BuildOrderFSM,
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
	http.Handle("/", http.FileServer(http.Dir("static")))

	fmt.Println("Demo running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func listMachines(w http.ResponseWriter, r *http.Request) {
	type stateInfo struct {
		ID         string `json:"id"`
		Current    string `json:"current"`
		Done       bool   `json:"done"`
		SubCurrent string `json:"subCurrent,omitempty"`
	}
	result := map[string]stateInfo{}
	for id, m := range machines {
		info := stateInfo{ID: id, Current: m.Current(), Done: m.IsFinished()}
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
	if err == fsm.ErrTransitionNotFound && m.SubMachine() != nil {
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
	fmt.Fprint(w, dsl.ToMermaid(m))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

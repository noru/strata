# strata

A Go finite state machine library. Hierarchical states, lifecycle hooks, history recording, Mermaid DSL, and JSON serialization.

## Install

```bash
go get github.com/noru/strata
```

## Quick Start

```go
import fsm "github.com/noru/strata"

m, _ := fsm.NewBuilder("traffic", fsm.WithHistorySize(20)).
    State("red", fsm.AsInitial()).
    State("green").
    State("yellow").
    Transition("red", "green", "go").
    Transition("green", "yellow", "slow").
    Transition("yellow", "red", "stop").
    Build()

_ = m.Start()
_ = m.Send(fsm.Event{Name: "go"})
fmt.Println(m.Current()) // green
```

## Features

- Fluent builder API
- Guards and Actions on transitions
- Entry/Exit actions on states
- Nested (hierarchical) state machines via `WithSubMachine`
- Lifecycle hooks: `BeforeTransition`, `AfterTransition`, `OnEnterState`, `OnExitState`, `OnFinalState`, `OnError`
- Bounded history recording with event-sequence playback
- JSON serialization/deserialization (`serial` package)
- Mermaid `stateDiagram-v2` export and import (`dsl` package) — supports composite states, notes, aliases, eventless transitions
- Thread-safe via `sync.RWMutex`

## Mermaid DSL

```go
import "github.com/noru/strata/dsl"

// Import from Mermaid text
m, err := dsl.FromMermaid(input, fsm.WithHistorySize(50))

// Export to Mermaid text
text := dsl.ToMermaid(m)
```

Supported syntax: composite states (`state NAME { }`), initial/final markers (`[*]`), eventless transitions, state aliases, note blocks, and comments.

## Topology Analysis

```go
import "github.com/noru/strata/topology"

report := topology.Analyze(m)
// Detects: cycles, unreachable states, trap states, shadowed transitions, no-exit states
```

## Demo

An interactive web demo with a live Mermaid editor, topology analyzer, and transition history:

```bash
cd demo && go run main.go
# open http://localhost:8080
```

## Testing

```bash
go test ./... -race
```

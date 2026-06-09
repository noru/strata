# strata

A Go finite state machine library. Hierarchical states, lifecycle hooks, history recording, Mermaid DSL, and JSON serialization.

## Quick Start

```go
import fsm "github.com/dxiu/strata"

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
- Nested (hierarchical) state machines
- Lifecycle hooks: `BeforeTransition`, `AfterTransition`, `OnEnterState`, `OnExitState`, `OnFinalState`, `OnError`
- Bounded history recording with event-sequence playback
- JSON serialization/deserialization (`serial` package)
- Mermaid `stateDiagram-v2` export and import (`dsl` package)
- Thread-safe via `sync.RWMutex`

## Demo

```bash
cd demo && go run main.go
# open http://localhost:8080
```

## Testing

```bash
go test ./... -race
```

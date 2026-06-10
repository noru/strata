package examples

import (
	"log"

	fsm "github.com/noru/strata"
)

func BuildTrafficLight() *fsm.Machine {
	m, err := fsm.NewBuilder("traffic-light", fsm.WithHistorySize(50)).
		State("red", fsm.AsInitial()).
		State("green").
		State("yellow").
		Transition("red", "green", "go").
		Transition("green", "yellow", "slow").
		Transition("yellow", "red", "stop").
		WithHooks(&fsm.Hooks{
			OnEnterState: func(s *fsm.State, ctx *fsm.Context) {
				log.Printf("[traffic-light] entered state: %s", s.ID)
			},
		}).
		Build()
	if err != nil {
		panic(err)
	}
	_ = m.Start()
	return m
}

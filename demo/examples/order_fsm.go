package examples

import (
	"fmt"
	"log"

	fsm "github.com/noru/strata"
)

func BuildOrderFSM() *fsm.Machine {
	payment, _ := fsm.NewBuilder("payment-sub").
		State("pending", fsm.AsInitial()).
		State("verified", fsm.AsFinal()).
		State("rejected", fsm.AsFinal()).
		State("timeout", fsm.AsFinal()).
		Transition("pending", "verified", "verify").
		Transition("pending", "rejected", "reject").
		Transition("pending", "timeout", "timeout").
		Build()

	logPayload := func(label string) fsm.Action {
		return func(ctx *fsm.Context) error {
			if ctx.Event.Payload != nil {
				log.Printf("[order] %s: payload=%v", label, ctx.Event.Payload)
			}
			return nil
		}
	}

	checkStock := func(ctx *fsm.Context) error {
		items, _ := ctx.Data["items"].(float64)
		if items <= 0 {
			return fmt.Errorf("items must be > 0")
		}
		return nil
	}

	order, _ := fsm.NewBuilder("order-process", fsm.WithHistorySize(50)).
		State("new", fsm.AsInitial()).
		State("payment", fsm.WithSubMachine(payment)).
		State("shipping").
		State("delivered", fsm.AsFinal()).
		State("cancelled", fsm.AsFinal()).
		TransitionWithActions("new", "payment", "checkout", []fsm.Action{checkStock, logPayload("checkout")}).
		TransitionWithActions("payment", "shipping", "sub_verified", []fsm.Action{logPayload("payment verified")}).
		Transition("payment", "cancelled", "sub_rejected").
		Transition("payment", "cancelled", "sub_timeout").
		TransitionWithActions("shipping", "delivered", "deliver", []fsm.Action{logPayload("deliver")}).
		Build()

	_ = order.Start()
	return order
}

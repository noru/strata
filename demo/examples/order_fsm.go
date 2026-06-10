package examples

import (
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

	order, _ := fsm.NewBuilder("order-process", fsm.WithHistorySize(50)).
		State("new", fsm.AsInitial()).
		State("payment", fsm.WithSubMachine(payment)).
		State("shipping").
		State("delivered", fsm.AsFinal()).
		State("cancelled", fsm.AsFinal()).
		Transition("new", "payment", "checkout").
		Transition("payment", "shipping", "sub_verified").
		Transition("payment", "cancelled", "sub_rejected").
		Transition("payment", "cancelled", "sub_timeout").
		Transition("shipping", "delivered", "deliver").
		Build()

	_ = order.Start()
	return order
}

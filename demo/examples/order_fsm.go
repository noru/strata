package examples

import (
	fsm "github.com/dxiu/strata"
)

func BuildOrderFSM() *fsm.Machine {
	payment, _ := fsm.NewBuilder("payment-sub").
		State("pending", fsm.AsInitial()).
		State("verified", fsm.AsFinal()).
		Transition("pending", "verified", "verify").
		Build()

	order, _ := fsm.NewBuilder("order-process", fsm.WithHistorySize(50)).
		State("new", fsm.AsInitial()).
		State("payment", fsm.WithSubMachine(payment)).
		State("shipping").
		State("delivered", fsm.AsFinal()).
		Transition("new", "payment", "checkout").
		Transition("payment", "shipping", "sub_done").
		Transition("shipping", "delivered", "deliver").
		Build()

	_ = order.Start()
	return order
}

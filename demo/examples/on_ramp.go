package examples

import (
	fsm "github.com/dxiu/strata"
)

func BuildOnRamp() *fsm.Machine {
	fiat, _ := fsm.NewBuilder("onramp_fiat").
		State("fiat_internal", fsm.AsInitial()).
		Build()

	hedge, _ := fsm.NewBuilder("onramp_hedge").
		State("hedge_internal", fsm.AsInitial()).
		Build()

	crypto, _ := fsm.NewBuilder("onramp_crypto").
		State("crypto_internal", fsm.AsInitial()).
		Build()

	m, _ := fsm.NewBuilder("onramp", fsm.WithHistorySize(100)).
		State("INIT", fsm.AsInitial()).
		State("PENDING_FIAT_DEPOSIT").
		State("FIAT", fsm.WithSubMachine(fiat)).
		State("PENDING_FIAT_EXPIRED").
		State("PENDING_FIAT_REFUND").
		State("PENDING_FIAT_DEPOSITED").
		State("PENDING_FIAT_DEPOSIT_FAILED").
		State("HEDGE", fsm.WithSubMachine(hedge)).
		State("PENDING_HEDGE_REQUOTE").
		State("PENDING_HEDGE_EXECUTED").
		State("PENDING_HEDGE_FAILED").
		State("PENDING_HEDGE_UNWIND").
		State("PENDING_CRYPTO_WITHDRAW").
		State("CRYPTO", fsm.WithSubMachine(crypto)).
		State("PENDING_CRYPTO_WITHDRAW_FAILED").
		State("PENDING_CRYPTO_WITHDRAWN").
		State("SUCCESS", fsm.AsFinal()).
		State("FAILED", fsm.AsFinal()).
		State("REFUNDED", fsm.AsFinal()).
		State("EXPIRED", fsm.AsFinal()).
		// FIAT stage
		Transition("INIT", "PENDING_FIAT_DEPOSIT", "created").
		Transition("PENDING_FIAT_DEPOSIT", "FIAT", "fiat_initiated").
		Transition("FIAT", "PENDING_FIAT_EXPIRED", "overdue").
		Transition("FIAT", "PENDING_FIAT_REFUND", "manual_refund").
		Transition("FIAT", "PENDING_FIAT_DEPOSITED", "deposit_received").
		Transition("FIAT", "PENDING_FIAT_DEPOSIT_FAILED", "failed").
		Transition("PENDING_FIAT_EXPIRED", "EXPIRED", "expire").
		Transition("PENDING_FIAT_REFUND", "REFUNDED", "refund").
		Transition("PENDING_FIAT_DEPOSIT_FAILED", "FAILED", "fail").
		// HEDGE stage
		Transition("PENDING_FIAT_DEPOSITED", "HEDGE", "hedge_requested").
		Transition("PENDING_HEDGE_REQUOTE", "HEDGE", "requote").
		Transition("HEDGE", "PENDING_HEDGE_EXECUTED", "executed").
		Transition("HEDGE", "PENDING_HEDGE_FAILED", "failed").
		Transition("PENDING_HEDGE_FAILED", "PENDING_HEDGE_REQUOTE", "schedule_requote").
		Transition("PENDING_HEDGE_EXECUTED", "PENDING_HEDGE_UNWIND", "revert_unwind").
		Transition("PENDING_HEDGE_UNWIND", "PENDING_HEDGE_REQUOTE", "rehedge").
		Transition("PENDING_HEDGE_UNWIND", "PENDING_FIAT_REFUND", "cancel_trade").
		Transition("PENDING_HEDGE_EXECUTED", "PENDING_CRYPTO_WITHDRAW", "crypto_initiated").
		// CRYPTO stage
		Transition("PENDING_CRYPTO_WITHDRAW", "CRYPTO", "withdrawal_started").
		Transition("CRYPTO", "PENDING_CRYPTO_WITHDRAW_FAILED", "failed").
		Transition("CRYPTO", "PENDING_CRYPTO_WITHDRAWN", "crypto_withdrawn").
		Transition("PENDING_CRYPTO_WITHDRAW_FAILED", "CRYPTO", "retry").
		Transition("PENDING_CRYPTO_WITHDRAW_FAILED", "PENDING_HEDGE_UNWIND", "unwind").
		Transition("PENDING_CRYPTO_WITHDRAWN", "SUCCESS", "complete").
		Build()

	_ = m.Start()
	return m
}

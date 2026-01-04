package protocols

import "testing"

func TestResolveWithActionsRespondsToBuys(t *testing.T) {
	base := ResolveWithActions(1, []Outcome{{Name: "DriftSwap", Pool: 10000, Share: 2.5}}, nil)
	withBuy := ResolveWithActions(1, []Outcome{{Name: "DriftSwap", Pool: 10000, Share: 2.5}}, []Action{
		{Protocol: "DriftSwap", Kind: "buy", Amount: 200},
	})

	if base["DriftSwap"] == withBuy["DriftSwap"] {
		t.Fatalf("expected DriftSwap outcome to change with buy actions")
	}
}

func TestResolveWithActionsRespondsToBridgePressure(t *testing.T) {
	base := ResolveWithActions(2, []Outcome{{Name: "HopGate", Pool: 9000, Share: 1.1}}, nil)
	withBridge := ResolveWithActions(2, []Outcome{{Name: "HopGate", Pool: 9000, Share: 1.1}}, []Action{
		{Protocol: "HopGate", Kind: "bridge", Amount: 500},
	})

	if base["HopGate"] == withBridge["HopGate"] {
		t.Fatalf("expected HopGate outcome to change with bridge actions")
	}
}

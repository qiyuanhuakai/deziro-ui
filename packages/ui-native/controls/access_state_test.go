// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestButtonAccessibleState(t *testing.T) {
	for _, o := range []ButtonOptions{{Label: "busy", Busy: true}, {Label: "invalid", Invalid: true}, {Label: "both", Busy: true, Invalid: true}, {Label: "off", Disabled: true}, {Label: "ready"}} {
		t.Run(o.Label, func(t *testing.T) {
			calls := 0
			v := ui.NewTester(func() { Kit{}.Button(ui.Current(), o).OnClick(func() { calls++ }) }, 200, 70)
			a, ok := v.AccessNamed(o.Label)
			disabled := o.Disabled || o.Busy
			if !ok || a.Busy != o.Busy || a.Disabled != disabled || a.Invalid != o.Invalid {
				t.Errorf("access state: busy %t disabled %t invalid %t", a.Busy, a.Disabled, a.Invalid)
			}
			_ = v.Click(o.Label)
			if (calls == 1) == disabled {
				t.Fatalf("delivered %d clicks", calls)
			}
		})
	}
}
func TestLiveConfirmationState(t *testing.T) {
	open, busy := ui.NewSignal(true), ui.NewSignal(false)
	v := ui.NewTester(func() {
		Kit{}.Confirmation(ui.Current(), open, ConfirmationOptions{
			DialogOptions: DialogOptions{Title: "Confirm", Busy: busy.Get},
			CancelLabel:   "Cancel", ConfirmLabel: "Send", Message: "Proceed?", OnConfirm: func() { busy.Set(true) },
		})
	}, 480, 280)
	defer v.Close()
	if err := v.Click("Send"); err != nil {
		t.Fatal(err)
	}
	v.Frame()
	for _, label := range []string{"Confirm", "Send", "Cancel"} {
		a, ok := v.AccessNamed(label)
		if !ok || a.Busy != (label != "Cancel") || label != "Confirm" && !a.Disabled {
			t.Errorf("%s found=%t disabled=%t busy=%t", label, ok, a.Disabled, a.Busy)
		}
	}
	v.Key(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("dismissed in flight")
	}
	busy.Set(false)
	v.Frame()
	if a, _ := v.AccessNamed("Send"); a.Busy || a.Disabled {
		t.Fatal("stale busy state")
	}
	v.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("still locked")
	}
}

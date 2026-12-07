package uikit

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestSettingsToggleFieldDoesNotChangeTheValueWhenHelpOpens(t *testing.T) {
	enabled, changes := ui.NewSignal(true), 0
	const label = "Move pasted entries to top"
	const help = "Setting help: " + label
	const description = "After pasting, move the item to the top of the list."
	tester := ui.NewTester(func() {
		(Kit{}).SettingsToggleField(ui.Current(), enabled, label, help, description, nil).
			OnChange(func() { changes++ })
	}, 350, 120)
	if tester.HasText(description) {
		t.Fatal("description opened without interaction")
	}
	if err := tester.Click(help); err != nil || !tester.HasText(description) || !enabled.Peek() || changes != 0 {
		t.Fatalf("opening help changed the switch: enabled=%t changes=%d err=%v", enabled.Peek(), changes, err)
	}
	if err := tester.Click(help); err != nil || tester.HasText(description) || !enabled.Peek() || changes != 0 {
		t.Fatalf("closing help changed the switch: enabled=%t changes=%d err=%v", enabled.Peek(), changes, err)
	}
	tester.ClickAt(ui.Point{X: 315, Y: 18})
	if enabled.Peek() || changes != 1 {
		t.Fatalf("switch click set enabled=%t changes=%d", enabled.Peek(), changes)
	}
}

func TestNarrowSettingsToggleLetsTheLabelAndHelpUseTheWholeRow(t *testing.T) {
	enabled := ui.NewSignal(true)
	const label = "Move pasted entries to top"
	const help = "Setting help: " + label
	const description = "After pasting, move the item to the top of the list."
	tester := ui.NewTester(func() {
		(Kit{}).SettingsToggleField(ui.Current(), enabled, label, help, description, nil)
	}, 150, 180)
	bounds, visible := tester.Find(label)
	if !visible || bounds.W < 149 {
		t.Fatalf("the switch squeezed the label in the narrow field: %+v", bounds)
	}
	if err := tester.Click(help); err != nil {
		t.Fatal(err)
	}
	descriptionBounds, visible := tester.Find(description)
	if !visible || descriptionBounds.W < 149 || !enabled.Peek() {
		t.Fatalf("expanding help squeezed the description or changed the switch: %+v, enabled=%t", descriptionBounds, enabled.Peek())
	}
}

func TestSettingsCardUsesItsContentRowSpacing(t *testing.T) {
	for _, gap := range []float32{0, 6} {
		kit := Kit{widgets: map[string]theme.WidgetStyle{
			"settingsGroupContent": {Opacity: 1, RowGap: gap},
		}}
		tester := ui.NewTester(func() {
			c := ui.Current()
			kit.SettingsSectionCard(c, "General settings", nil, func() {
				kit.SettingsToggleField(c, ui.NewSignal(true), "Start hidden", "", "", nil)
				kit.SettingsToggleField(c, ui.NewSignal(false), "Open near pointer", "", "", nil)
			})
		}, 330, 200)
		first, foundFirst := tester.Find("Start hidden")
		second, foundSecond := tester.Find("Open near pointer")
		want := kit.style("settingsToggleRow").Height + gap
		if distance := second.Y - first.Y; !foundFirst || !foundSecond || distance < want-0.5 || distance > want+0.5 {
			t.Errorf("row gap %.0f: labels at %.1f and %.1f, want %.1f apart", gap, first.Y, second.Y, want)
		}
	}
}

func TestSettingsCardExposesItsDisclosureStateAndContent(t *testing.T) {
	open, enabled := ui.NewSignal(false), ui.NewSignal(true)
	const title, setting = "Review preferences", "Show review history"
	tester := ui.NewTester(func() {
		c := ui.Current()
		(Kit{}).SettingsSectionCard(c, title, open, func() {
			(Kit{}).SettingsToggleField(c, enabled, setting, "", "", nil)
		})
	}, 320, 180)
	closed, found := tester.AccessByRole(ui.RoleDisclosure, title)
	if !found || !closed.Focusable || closed.Expanded || len(closed.Controls) != 0 {
		t.Fatalf("closed card accessibility: %+v", closed)
	}
	if _, found := tester.AccessNamed(setting); found {
		t.Fatal("collapsed settings content is still accessible")
	}
	if err := tester.Click(title); err != nil {
		t.Fatal(err)
	}
	expanded, found := tester.AccessByRole(ui.RoleDisclosure, title)
	if !found || !expanded.Expanded || len(expanded.Controls) != 1 || expanded.Controls[0] != title {
		t.Fatalf("open card accessibility: %+v", expanded)
	}
	if _, found := tester.AccessByRole(ui.RoleGroup, title); !found {
		t.Fatal("expanded settings panel has no accessible group")
	}
	if _, found := tester.AccessNamed(setting); !found {
		t.Fatal("expanded settings content is missing")
	}
	if err := tester.Click(title); err != nil {
		t.Fatal(err)
	}
	closed, found = tester.AccessByRole(ui.RoleDisclosure, title)
	if !found || open.Peek() || closed.Expanded || len(closed.Controls) != 0 {
		t.Fatalf("second activation did not close the settings card: %+v", closed)
	}
	if _, found := tester.AccessNamed(setting); found {
		t.Fatal("closed settings content is still accessible")
	}
}

func TestPrivacyDetectionSwitchesKeepTheirValuesWhenWrapping(t *testing.T) {
	phoneChecked, identityChecked := ui.NewSignal(true), ui.NewSignal(false)
	options := []PrivacyDetectionOption{
		{Value: "phone", Label: "Phone numbers", Checked: phoneChecked},
		{Value: "identity", Label: "Identity numbers", Checked: identityChecked},
	}
	var got string
	changes := 0
	tester := ui.NewTester(func() {
		(Kit{}).PrivacyDetectionOptions(ui.Current(), options, false, func(value string, checked bool) {
			changes++
			if checked {
				got = value
			}
		})
	}, 150, 110)
	phone, foundPhone := tester.Find(options[0].Label)
	identity, foundIdentity := tester.Find(options[1].Label)
	if !foundPhone || !foundIdentity || identity.Y <= phone.Y {
		t.Fatalf("privacy detection controls did not wrap: %+v %+v", phone, identity)
	}
	if err := tester.Click(options[1].Label); err != nil || !identityChecked.Get() || !phoneChecked.Get() || got != "identity" || changes != 1 {
		t.Fatalf("wrapped control did not toggle only its setting: phone=%t identity=%t changed=%q count=%d, %v",
			phoneChecked.Get(), identityChecked.Get(), got, changes, err)
	}
}

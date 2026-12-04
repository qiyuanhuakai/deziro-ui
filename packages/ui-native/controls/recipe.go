package controls

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"

	"github.com/egoist/mygo/ui"
)

type paintRoles struct {
	Fill   string
	Text   string
	Border string
}

type paint struct {
	fill   ui.Color
	text   ui.Color
	border ui.Color
}

type recipeBook struct {
	colors      map[string]ui.Color
	components  map[string]map[string]paintRoles
	borderWidth float32
}

// CompiledTheme holds the validated palettes and paint rules from a recipe.
type CompiledTheme struct {
	modes map[string]Kit
}

type compiledMode struct {
	ID     string
	Mode   string
	Colors map[string]string
	Tokens struct {
		Background, Surface, Popup, Text, Muted   string
		Accent, OnAccent, Border, Focus, Selected string
		Success, Warning, Danger                  string
		Radius, Blur, BorderWidth                 *float32
	}
	Recipes map[string]map[string]paintRoles
}

var recipeColor = regexp.MustCompile(`^#[[:xdigit:]]{6}([[:xdigit:]]{2})?$`)

// ReadCompiledTheme resolves both modes before returning a theme for use.
func ReadCompiledTheme(input io.Reader) (CompiledTheme, error) {
	var data struct {
		Format, ID, Revision, Name, Author, License string
		SchemaVersion                               int
		Modes                                       map[string]compiledMode
	}
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		return CompiledTheme{}, err
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return CompiledTheme{}, fmt.Errorf("expected one compiled theme document")
	}
	if data.Format != "deziro-compiled-theme" || data.SchemaVersion != 1 || data.ID == "" || len(data.Modes) != 2 {
		return CompiledTheme{}, fmt.Errorf("unsupported compiled theme format")
	}
	kits := make(map[string]Kit, 2)
	for _, mode := range []string{"light", "dark"} {
		resolved, ok := data.Modes[mode]
		if !ok || resolved.Mode != mode || resolved.ID != data.ID {
			return CompiledTheme{}, fmt.Errorf("missing or inconsistent compiled theme mode %q", mode)
		}
		kit, err := resolved.kit()
		if err != nil {
			return CompiledTheme{}, fmt.Errorf("compiled theme mode %s: %w", mode, err)
		}
		kits[mode] = kit
	}
	return CompiledTheme{modes: kits}, nil
}

func (theme CompiledTheme) Kit(mode string) (Kit, error) {
	kit, ok := theme.modes[mode]
	if !ok {
		return Kit{}, fmt.Errorf("unknown compiled theme mode %q", mode)
	}
	appearance := *kit.appearance
	kit.appearance = &appearance
	return kit, nil
}

func (m compiledMode) kit() (Kit, error) {
	t := m.Tokens
	for name, length := range map[string]*float32{"radius": t.Radius, "blur": t.Blur, "borderWidth": t.BorderWidth} {
		if length == nil || *length < 0 || *length > 64 {
			return Kit{}, fmt.Errorf("missing or invalid logical-pixel length %q", name)
		}
	}
	colors := make(map[string]ui.Color, len(m.Colors))
	for role, value := range m.Colors {
		if !recipeColor.MatchString(value) {
			return Kit{}, fmt.Errorf("invalid color %q", role)
		}
		colors[role] = ui.Hex(value)
	}
	for role, value := range map[string]string{
		"background": t.Background, "surface": t.Surface, "popup": t.Popup, "text": t.Text,
		"muted": t.Muted, "accent": t.Accent, "onAccent": t.OnAccent, "border": t.Border,
		"focus": t.Focus, "selected": t.Selected, "success": t.Success, "warning": t.Warning, "danger": t.Danger,
	} {
		if value == "" || value != m.Colors[role] {
			return Kit{}, fmt.Errorf("missing or inconsistent color %q", role)
		}
	}
	for component, states := range m.Recipes {
		switch component {
		case "button", "primaryButton", "field":
		default:
			return Kit{}, fmt.Errorf("unknown component %q", component)
		}
		for state, roles := range states {
			switch state {
			case "default", "hover", "pressed", "invalid", "disabled":
			default:
				return Kit{}, fmt.Errorf("unknown state %q", state)
			}
			for _, role := range []string{roles.Fill, roles.Text, roles.Border} {
				if _, ok := colors[role]; role != "" && !ok {
					return Kit{}, fmt.Errorf("unknown color %q in %s.%s", role, component, state)
				}
			}
		}
	}
	appearance := ui.LightTheme()
	if m.Mode == "dark" {
		appearance = ui.DarkTheme()
	}
	appearance.Background, appearance.Surface = colors["background"], colors["surface"]
	appearance.Text, appearance.TextMuted = colors["text"], colors["muted"]
	appearance.Accent, appearance.AccentText = colors["accent"], colors["onAccent"]
	appearance.Selection, appearance.Border, appearance.Focus = colors["selected"], colors["border"], colors["focus"]
	appearance.Success, appearance.Warning, appearance.Danger = colors["success"], colors["warning"], colors["danger"]
	appearance.Radius = *t.Radius
	return Kit{appearance: appearance, recipes: &recipeBook{
		colors: colors, components: m.Recipes, borderWidth: *t.BorderWidth,
	}}, nil
}

func (book *recipeBook) paint(component string, value paint, hovered, pressed, invalid, disabled bool) paint {
	recipe := book.components[component]
	apply := func(roles paintRoles) {
		if color, ok := book.colors[roles.Fill]; ok {
			value.fill = color
		}
		if color, ok := book.colors[roles.Text]; ok {
			value.text = color
		}
		if color, ok := book.colors[roles.Border]; ok {
			value.border = color
		}
	}
	apply(recipe["default"])
	if hovered && !disabled {
		apply(recipe["hover"])
	}
	if pressed && !disabled {
		apply(recipe["pressed"])
	}
	if invalid {
		apply(recipe["invalid"])
	}
	if disabled {
		apply(recipe["disabled"])
	}
	return value
}

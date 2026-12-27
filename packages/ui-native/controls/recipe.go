package controls

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktoprecipe"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/strictjson"
)

type paintRoles struct {
	Fill               string
	Text               string
	Border             string
	Radius             *float32
	Size               *float32
	Gradient           *gradientRoles
	Shadow             *shadowRoles
	BackdropBlur       *float32
	BackdropSaturation *float32
	OpaqueFill         string
	Typography         *typographyRoles
}

type typographyRoles struct {
	Weight     int
	LineHeight float32
}

type gradientRoles struct {
	From, To string
	Angle    *float32
}

type shadowRoles struct {
	X, Y, Blur *float32
	Color      string
}

type paint struct {
	fill     style.Color
	fillRole string
	text     style.Color
	border   style.Color
	gradient *gradientRoles
	shadow   *shadowRoles
}

func (p paint) applyDecoration(element ui.Element, book *recipeBook) ui.Element {
	return element.Style(p.decoration(book))
}

func (p paint) attributes(book *recipeBook, width float32) style.Attr {
	return style.Of(p.decoration(book), style.BorderWidth(width), style.BorderColor(p.border), style.TextColor(p.text))
}

func (p paint) decoration(book *recipeBook) style.Attr {
	background := style.Of(style.Background(p.fill), ui.GradientFill(nil))
	if p.gradient != nil {
		background = ui.GradientFill(ui.LinearGradient{
			From: book.colors[p.gradient.From], To: book.colors[p.gradient.To], Angle: *p.gradient.Angle,
		})
	}
	if p.shadow == nil {
		return background
	}
	return style.Of(background, style.Shadow(p.boxShadow(book)))
}

func (p paint) boxShadow(book *recipeBook) style.BoxShadow {
	return style.BoxShadow{
		X: *p.shadow.X, Y: *p.shadow.Y, Blur: *p.shadow.Blur, Color: book.colors[p.shadow.Color],
	}
}

type recipeBook struct {
	desktopID, mode, windowFont   string
	colors                        map[string]style.Color
	components                    map[string]map[string]paintRoles
	borderWidth                   float32
	blur                          float32
	blurStrength                  float32
	backdropSaturation            float32
	popupFallback                 style.Color
	controlHeight, controlPadding float32
	tabHeight, tabBorderWidth     float32
	letterSpacing                 float32
	tabSurfaceOpacityReference    int
}

type controlState struct {
	selected, hovered, pressed, focused, invalid, disabled bool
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
		PopupFallback                             string
		Radius, Blur, BorderWidth                 *float32
		BlurStrength                              *float32
		BackdropSaturation                        *float32
		ControlHeight, ControlPadding, FontSize   *float32
		LetterSpacing                             *float32
		FontFamilies, MonospaceFontFamilies       json.RawMessage
		TabHeight, TabBorderWidth                 *float32
		TabSurfaceOpacityReference                *int
	}
	Recipes map[string]map[string]paintRoles
}

var recipeColor = regexp.MustCompile(`^#[[:xdigit:]]{6}([[:xdigit:]]{2})?$`)
var recipeFontFamily = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ._'-]{0,95}$`)

func readFontStack(field string, raw json.RawMessage) (string, error) {
	if raw == nil {
		return "", nil
	}
	var families []string
	if err := json.Unmarshal(raw, &families); err != nil || len(families) < 1 || len(families) > 8 {
		return "", fmt.Errorf("%s must contain one to eight names", field)
	}
	seen := make(map[string]bool, len(families))
	for _, family := range families {
		if seen[family] || !recipeFontFamily.MatchString(family) || strings.TrimSpace(family) != family {
			return "", fmt.Errorf("invalid %s family %q", field, family)
		}
		seen[family] = true
	}
	return strings.Join(families, ", "), nil
}

// ReadCompiledTheme resolves both modes before returning a theme for use.
func ReadCompiledTheme(input io.Reader) (CompiledTheme, error) {
	var data struct {
		Format, ID, Revision, Name, Author, License string
		SchemaVersion                               int
		Modes                                       map[string]compiledMode
	}
	const maxRecipe = 256 << 10
	raw, err := io.ReadAll(io.LimitReader(input, maxRecipe+1))
	if err != nil {
		return CompiledTheme{}, err
	}
	if len(raw) > maxRecipe {
		return CompiledTheme{}, fmt.Errorf("compiled recipe exceeds 256 KiB")
	}
	if err := strictjson.Decode(raw, &data); err != nil {
		return CompiledTheme{}, err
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
	if original := matchingDesktopRecipe(data.Modes); original != "" {
		for mode, kit := range kits {
			kit.recipes.desktopID, kit.recipes.mode = original, mode
			if design := desktoprecipe.Resolve(original, mode, ""); design != nil {
				// The original window selects its first family. Components and
				// nested scopes inherit the complete fallback stack.
				kit.recipes.windowFont, _, _ = strings.Cut(kit.appearance.Font, ", ")
				design.Window(kit.appearance)
			}
		}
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
	colors := make(map[string]style.Color, len(m.Colors))
	for role, value := range m.Colors {
		if !recipeColor.MatchString(value) {
			return Kit{}, fmt.Errorf("invalid color %q", role)
		}
		colors[role] = style.Hex(value)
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
	parts := 0
	for component, states := range m.Recipes {
		extension := false
		switch component {
		case "button", "primaryButton", "tab", "field", "dialog", "menu", "menuItem", "card", "window":
		default:
			if !partName.MatchString(component) {
				return Kit{}, fmt.Errorf("unknown component %q", component)
			}
			parts++
			if _, ok := states["default"]; !ok || parts > 64 {
				return Kit{}, fmt.Errorf("missing default or too many parts at %q", component)
			}
			extension = true
		}
		for state, roles := range states {
			switch state {
			case "default", "hover", "pressed", "invalid", "disabled", "selected":
			default:
				if !extension || state != "focus" {
					return Kit{}, fmt.Errorf("unknown state %q", state)
				}
			}
			if roles.Size != nil && (!extension || state != "default" || *roles.Size < 8 || *roles.Size > 64) {
				return Kit{}, fmt.Errorf("invalid size in %s.%s", component, state)
			}
			if extension && (roles.Shadow != nil || roles == (paintRoles{})) {
				return Kit{}, fmt.Errorf("invalid or empty paint in %s.%s", component, state)
			}
			if roles.Radius != nil && (state != "default" || *roles.Radius < 0 || *roles.Radius > 64) {
				return Kit{}, fmt.Errorf("invalid radius in %s.%s", component, state)
			}
			for _, role := range []string{roles.Fill, roles.Text, roles.Border} {
				if _, ok := colors[role]; role != "" && !ok {
					return Kit{}, fmt.Errorf("unknown color %q in %s.%s", role, component, state)
				}
			}
			if gradient := roles.Gradient; gradient != nil {
				switch component {
				case "button", "primaryButton", "tab", "menuItem", "card", "window":
				default:
					return Kit{}, fmt.Errorf("unsupported gradient in %s.%s", component, state)
				}
				_, hasFrom := colors[gradient.From]
				_, hasTo := colors[gradient.To]
				if roles.Fill != "" || !hasFrom || !hasTo || gradient.Angle == nil || *gradient.Angle < 0 || *gradient.Angle > 360 {
					return Kit{}, fmt.Errorf("invalid gradient in %s.%s", component, state)
				}
			}
			if shadow := roles.Shadow; shadow != nil {
				_, hasColor := colors[shadow.Color]
				if component == "menuItem" || !hasColor || shadow.X == nil || shadow.Y == nil || shadow.Blur == nil ||
					*shadow.X < -64 || *shadow.X > 64 || *shadow.Y < -64 || *shadow.Y > 64 ||
					*shadow.Blur < 0 || *shadow.Blur > 64 {
					return Kit{}, fmt.Errorf("invalid shadow in %s.%s", component, state)
				}
			}
			material := component == "dialog" || component == "menu" || component == "window"
			if blur := roles.BackdropBlur; blur != nil && (state != "default" || !material || *blur < 0 || *blur > 64) {
				return Kit{}, fmt.Errorf("invalid backdrop blur in %s.%s", component, state)
			}
			if saturation := roles.BackdropSaturation; saturation != nil && (state != "default" || !material || *saturation < 0 || *saturation > 3) {
				return Kit{}, fmt.Errorf("invalid backdrop saturation in %s.%s", component, state)
			}
			if roles.OpaqueFill != "" && (state != "default" || !material || colors[roles.OpaqueFill].A != 255) {
				return Kit{}, fmt.Errorf("invalid opaque fill in %s.%s", component, state)
			}
			if text := roles.Typography; text != nil {
				switch component {
				case "button", "primaryButton", "tab", "field", "dialog", "menuItem":
				default:
					return Kit{}, fmt.Errorf("%s has no library-owned text role", component)
				}
				if state != "default" || text.Weight < 100 || text.Weight > 900 || text.Weight%100 != 0 ||
					text.LineHeight < 1 || text.LineHeight > 2 {
					return Kit{}, fmt.Errorf("invalid typography in %s.%s", component, state)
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
	family, err := readFontStack("fontFamilies", t.FontFamilies)
	if err != nil {
		return Kit{}, err
	}
	if family != "" {
		appearance.Font = family
	}
	monospace, err := readFontStack("monospaceFontFamilies", t.MonospaceFontFamilies)
	if err != nil {
		return Kit{}, err
	}
	book := recipeBook{
		colors: colors, components: m.Recipes, borderWidth: *t.BorderWidth, blur: *t.Blur,
		blurStrength: 1, backdropSaturation: 1, controlHeight: 34, controlPadding: 12,
		tabBorderWidth: *t.BorderWidth,
	}
	if t.TabSurfaceOpacityReference != nil {
		reference := *t.TabSurfaceOpacityReference
		if reference < 1 || reference > 100 || m.Recipes["tab"]["default"].Fill == "" {
			return Kit{}, fmt.Errorf("invalid tab surface opacity reference")
		}
		book.tabSurfaceOpacityReference = reference
	}
	if t.BlurStrength != nil {
		if *t.BlurStrength < 0 || *t.BlurStrength > 1 {
			return Kit{}, fmt.Errorf("invalid blur strength")
		}
		book.blurStrength = *t.BlurStrength
	}
	if t.BackdropSaturation != nil {
		if *t.BackdropSaturation < 0 || *t.BackdropSaturation > 3 {
			return Kit{}, fmt.Errorf("invalid backdrop saturation")
		}
		book.backdropSaturation = *t.BackdropSaturation
	}
	for _, role := range []struct {
		name             string
		value, target    *float32
		minimum, maximum float32
	}{
		{"controlHeight", t.ControlHeight, &book.controlHeight, 24, 64},
		{"controlPadding", t.ControlPadding, &book.controlPadding, 0, 32},
		{"fontSize", t.FontSize, &appearance.FontSize, 8, 32},
		{"letterSpacing", t.LetterSpacing, &book.letterSpacing, 0, 4},
		{"tabHeight", t.TabHeight, &book.tabHeight, 24, 64},
		{"tabBorderWidth", t.TabBorderWidth, &book.tabBorderWidth, 0, 8},
	} {
		if role.value == nil {
			continue
		}
		if *role.value < role.minimum || *role.value > role.maximum {
			return Kit{}, fmt.Errorf("invalid logical-pixel length %q", role.name)
		}
		*role.target = *role.value
	}
	fallback := appearance.Surface
	if t.PopupFallback != "" {
		if !recipeColor.MatchString(t.PopupFallback) {
			return Kit{}, fmt.Errorf("invalid popup fallback color")
		}
		fallback = style.Hex(t.PopupFallback)
	}
	if fallback.A != 255 {
		return Kit{}, fmt.Errorf("popup fallback color must be opaque")
	}
	book.popupFallback = fallback
	// MyGo's drawn menus also use the authored highlight instead of a
	// separate platform accent. Native menu fills are solid colors only.
	highlight := book.paint("menuItem", paint{fill: appearance.Selection, text: appearance.Text}, controlState{hovered: true})
	if highlight.fill.A > 0 && highlight.gradient == nil {
		appearance.MenuHighlight, appearance.MenuHighlightText = highlight.fill, highlight.text
	}
	return Kit{appearance: appearance, monospaceFont: monospace, recipes: &book}, nil
}

func (k Kit) componentRadius(component string, fallback float32) float32 {
	if k.recipes != nil {
		if radius := k.recipes.components[component]["default"].Radius; radius != nil {
			return *radius
		}
	}
	return fallback
}

func (book *recipeBook) paint(component string, value paint, state controlState) paint {
	recipe := book.components[component]
	apply := func(roles paintRoles) {
		if color, ok := book.colors[roles.Fill]; ok {
			value.fill = color
			value.fillRole = roles.Fill
			value.gradient = nil
		}
		if roles.Gradient != nil {
			value.gradient = roles.Gradient
		}
		if roles.Shadow != nil {
			value.shadow = roles.Shadow
		}
		if color, ok := book.colors[roles.Text]; ok {
			value.text = color
		}
		if color, ok := book.colors[roles.Border]; ok {
			value.border = color
		}
	}
	apply(recipe["default"])
	if state.selected {
		apply(recipe["selected"])
	}
	if state.hovered && !state.disabled {
		apply(recipe["hover"])
	}
	if state.pressed && !state.disabled {
		apply(recipe["pressed"])
	}
	if state.focused && !state.disabled {
		apply(recipe["focus"])
	}
	if state.invalid {
		apply(recipe["invalid"])
	}
	if state.disabled {
		apply(recipe["disabled"])
	}
	return value
}

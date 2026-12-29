package theme

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"

type Shadow struct {
	Color  [4]uint8
	Values [4]float32
	Inset  bool
}

type Outline struct {
	Offset float32
	Width  float32
	Color  [4]uint8
}

type Gradient struct {
	Angle float32
	From  [4]uint8
	To    [4]uint8
}

type ColorRange struct {
	Clear [4]uint8
	Full  [4]uint8
	Stops []ColorStop
}

// ColorStop stores a material color at a position on the surface-opacity slider.
type ColorStop struct {
	Percent int
	RGBA    [4]uint8
}

// NumberFieldAppearance holds the numeric editor's resting and focused paint.
type NumberFieldAppearance struct {
	Normal, Focused WidgetStyle
	TransitionMs    int
}

// MenuLevelAppearance holds one menu panel and its resting and active rows.
type MenuLevelAppearance struct {
	Panel, Item, ActiveItem WidgetStyle
}

// ContextMenuAppearance holds the two menu levels and their color transition.
type ContextMenuAppearance struct {
	Root, Submenu MenuLevelAppearance
	TransitionMs  int
}

// TagSuggestionsAppearance holds the individual parts of a tag suggestion popup.
type TagSuggestionsAppearance struct {
	Panel, Heading, Count, Row, Option, ActiveOption, Dot, Status, Retry WidgetStyle
	TransitionMs                                                         int
}

// CardActionButtonAppearance holds the interaction states of one toolbar button.
type CardActionButtonAppearance struct {
	Normal, Hover, Pressed WidgetStyle
}

// CardActionToolbarAppearance holds one layout and its regular and selected buttons.
type CardActionToolbarAppearance struct {
	Toolbar, Icon    WidgetStyle
	Action, Selected CardActionButtonAppearance
}

// CardActionsAppearance holds both layouts of the history card action toolbar.
type CardActionsAppearance struct {
	Ordinary, Compact CardActionToolbarAppearance
	CompactAnchor     WidgetStyle
	TransitionMs      int
}

// Chamfer cuts the top-right and bottom-left corners of a frame. Color
// paints the registration marks independently of the frame's outline.
type Chamfer struct {
	Size  float32
	Color [4]uint8
}

type WidgetStyle struct {
	Program       *paint.Program `json:"-"`
	LiquidGlass   bool           `json:"-"` // Use MyGo lensing for this surface instead of the generic blur.
	BackdropBlur  float32
	BorderWidths  *[4]float32
	CornerRadii   *[4]float32
	Chamfer       *Chamfer `json:",omitempty"`
	Outline       *Outline
	Gradient      *Gradient
	LetterSpacing float32
	LineHeight    float32
	MinHeightEm   float32
	MinWidth      float32
	MinHeight     float32
	MaxHeight     float32
	MaxLines      int
	ColumnGap     float32
	RowGap        float32
	Top           float32
	Left          float32
	Right         float32
	TranslateX    float32
	TranslateY    float32
	Caption       string
	Margin        [4]float32
	Fill          [4]uint8
	Text          [4]uint8
	Border        [4]uint8
	FillRange     *ColorRange
	BorderRange   *ColorRange
	BorderWidth   float32
	Radius        float32
	Width         float32
	Height        float32
	MarginTop     float32
	MarginBottom  float32
	Padding       [4]float32
	Font          string
	UsesMonoFont  bool
	Size          float32
	Weight        int
	Uppercase     bool
	Opacity       float32
	Dashed        bool
	Shadows       []Shadow

	MaxWidthPercent float32
	Bottom          float32

	// A nil opacity preserves the full blur used by older theme data.
	BackdropBlurOpacity *float32
	Enter               *WidgetEntrance
	materialOpacity     func() int
	TransparentCanvas   func() bool `json:"-"` // Live, window-local glass sampling policy.
}

// WithMaterialOpacity associates a rendered style with the current window opacity.
// The binding belongs to this copy of the style and leaves the shared catalog intact.
func (style WidgetStyle) WithMaterialOpacity(read func() int) WidgetStyle {
	style.materialOpacity = read
	return style
}

// MaterialOpacity returns the live opacity reader, if one is bound.
func (style WidgetStyle) MaterialOpacity() func() int { return style.materialOpacity }

// WidgetEntrance is the opening frame and timing of the WebView component.
type WidgetEntrance struct {
	DurationMs int
	Y          float32
	ScaleY     float32
	Opacity    float32
	Ease       *[4]float32
}

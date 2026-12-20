// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// QueryAppearance keeps an input, its placeholder and inline icon together.
type QueryAppearance struct {
	Field, Placeholder, Icon WidgetStyle
}

// ToolbarAppearance describes a toolbar with optional search and navigation
// slots. A nil interaction style leaves the base button paint unchanged.
type ToolbarAppearance struct {
	Console                                                                           bool `json:",omitempty"`
	Navigation, NavigationButton, NavigationSelected, NavigationTitle, NavigationIcon WidgetStyle
	PickerTrigger, RailItem, RailSelected, Empty                                      WidgetStyle
	OptionRadius                                                                      float32
	Menu                                                                              ContextMenuAppearance
	Batch, BatchSelect, BatchCount, BatchAction                                       WidgetStyle
	Frame, Row, Title, Button, Selected                                               WidgetStyle
	Hover, Pressed, SelectedHover, SelectedPressed                                    *WidgetStyle
	Search, Filters, Filter, SelectedFilter                                           WidgetStyle
	Panel, Jump, JumpHover, Clear, ClearIcon                                          WidgetStyle
	Query, PanelQuery, ContentQuery, RailQuery, PopupQuery                            QueryAppearance
	TransitionMs                                                                      int
}

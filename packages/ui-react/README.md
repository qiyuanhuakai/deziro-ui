# Deziro React components

The package contains the Web styles and themes used by DezirClip. Components receive their state and actions through props, so an application can supply its own host bindings and data.

Import the shared styles and then load a theme before displaying the interface.

    import "@deziro/ui-react/styles/base.css";
    import "@deziro/ui-react/styles/components/index.css";
    import { loadBuiltinTheme } from "@deziro/ui-react/themes";

    await loadBuiltinTheme("mica");

Apply the corresponding theme and color-mode classes to the HTML and body elements. The available themes are Retro, Mica, Acrylic, Liquid Glass, macOS, and Sci-Fi.

For scoped controls, the package includes authored light and dark recipes for
Retro, Mica, Acrylic, FlatWhite, Liquid Glass and Sci-Fi.

```tsx
import "@deziro/ui-react/styles/core.css";
import { Button } from "@deziro/ui-react/controls";
import { ThemeRoot } from "@deziro/ui-react/theme";
import liquidGlass from "@deziro/ui-react/recipes/liquid-glass.json";

<ThemeRoot theme={{ ...liquidGlass.modes.dark, mode: "dark" }}>
  <Button tone="primary">Save</Button>
</ThemeRoot>;
```

The recipe export IDs are `retro`, `mica`, `acrylic`, `macos` (FlatWhite),
`liquid-glass` and `scifi`.

The gallery under showcase uses synthetic data. Run the development server and open the gallery path with theme, mode, fixture and state query parameters to see one component state.

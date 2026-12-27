# Reading list for React

Copy this directory into an empty folder, including `src/theme.json` and
both pnpm YAML files. Use Node 22.13 or newer and pnpm 11.0.9. From the
new directory run the following commands.

```sh
pnpm install --frozen-lockfile
pnpm run build
pnpm dev
```

Open the loopback URL printed by Vite. Enter a title, switch to dark mode
and add the book. In **List actions**, reverse the list, then try clearing
it with Escape and with the confirmation button. Changes live in memory.

The lockfile installs React 19 and the public `@deziro/ui-react` v0.10.2
archive. The project has no repository aliases. `src/main.tsx` owns the
data. `src/style.css` handles page layout. Replace `src/theme.json` with
the compiled output of the [theme guide](https://github.com/qiyuanhuakai/deziro-ui/blob/main/docs/authoring.md)
to try your own theme. The bundled Harbor data is available under MITNC-1.0 or GPL-3.0-only. The example UI
and React package are GPL-3.0-only.

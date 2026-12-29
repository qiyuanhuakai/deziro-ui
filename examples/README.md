# Reading list starters

[React](react) and [MyGo Native](native) implement the same small reading
list with a form, a menu, a confirmation and a light/dark switch. Copy
either directory by itself. Both lock the published 0.10.5 library.
Start with the instructions in the directory you chose. The [Native mixer](native/cmd/knob)
also reads Harbor's custom part recipes. [Explorer](../docs/explorer.md) shows the full catalog.

[Harbor](harbor.json) is the shared theme source. The two compiled copies
are checked into the starters so each works on its own. To regenerate
both after changing the author file, run these commands in the repository
root after `pnpm install --frozen-lockfile`.

```sh
node scripts/compile-theme.mjs examples/harbor.json examples/react/src/theme.json
node scripts/compile-theme.mjs examples/harbor.json examples/native/theme.json
pnpm run verify:consumers
```

The consumer check verifies both copies against the compiler. It stages
the example sources in temporary projects with the candidate archive
and Go checkout. This is separate from running each starter against
its pinned public release.

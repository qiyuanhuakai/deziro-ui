# Reading list for MyGo Native

Copy this directory into an empty folder with `theme.json`, `go.mod` and
`go.sum`. Install Go 1.27.3 or newer. Linux desktop sessions also need
GTK 4.14 or newer to open the window. Run the following commands from
the copied directory.

```sh
go mod download
go mod verify
go test -mod=readonly ./...
go run -mod=readonly .
```

Type a title, switch to dark mode and add the book. Open **List actions**,
reverse the order and try the clear dialog. Escape keeps the books.
Changes live in memory. The test uses MyGo's software renderer and
requires no desktop session.

Try `go run ./cmd/knob` from the same directory for a third-party volume
control with keyboard input, a replaceable pointer and a custom part recipe.
The [extension guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.0/docs/extensions.md) explains the contract.

This standalone example uses `ui-native` v0.10.0 and MyGo v1.0.0-beta.17.
The UI stores signals outside the theme branch. It uses a compiled dual-licensed
theme and requires no preset module or CSS. To change the theme, follow
the [theme guide](https://github.com/qiyuanhuakai/deziro-ui/blob/main/docs/authoring.md),
replace `theme.json` and rebuild. Go embeds the file in the executable.

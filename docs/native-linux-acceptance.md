# Live Native input and accessibility on Linux

The [GTK fixture](../scripts/fixtures/native-live/linux-gtk) opens an independent
window with a Deziro field, a sibling theme scope, a nested action menu and a
dialog. It consumes the published Native and Presets modules at `v0.6.1` with
MyGO `v1.0.0-beta.2`. Its standard input accepts `theme` to switch the field's
palette, `value` to read its committed signal, and `quit` to close the fixture.
All editing and overlay navigation use the desktop's normal input path.

From a Linux checkout, build and inspect the fixture's module identity with
Go 1.27.3. Run it on a GTK 4.14 or later desktop with AT-SPI available.

```sh
cd scripts/fixtures/native-live/linux-gtk
evidence=$(mktemp -d)
GOWORK=off go build -mod=readonly -trimpath -o "$evidence/probe" .
go version -m "$evidence/probe"
mkfifo "$evidence/commands"
exec 3<>"$evidence/commands"
GTK_A11Y=atspi GTK_IM_MODULE=simple "$evidence/probe" <&3 >"$evidence/events.log" &
```

Write each command with `printf '%s\n' theme >&3`. Use a helper that leaves
focus in the fixture. For manual reproduction, start the command in a
background shell after a short delay, then return focus to the fixture.

1. Focus **Filter records**, then select `seed` with Ctrl+A. Send `theme`
   through the command pipe. Use an AT-SPI client to verify that the
   field is still focused and its selection remains the range `[0, 4]`.
2. In the field, use Ctrl+Shift+U followed by `4f60`. Send `value`, then
   `theme` while the sequence is still unconfirmed. The scope changes palette
   and the committed signal stays at its pre-switch value. Press Enter and
   verify that AT-SPI and the fixture both read `你`.
3. Open **Actions**. The first menu item is disabled. Open **More actions**
   with the right arrow and choose **Open details**. AT-SPI should expose
   the nested menu item and the **Details note** field. Press Escape and
   verify that focus returns to **Actions**.
4. On X11, start Orca before opening the fixture. Its debug trace should
   show the frame announcement, the field's focus, its selection and caret
   events, and the composed text in the braille presentation.

The 2026-12-07 run passed steps 1–3 on private Xvfb/Openbox and Sway
sessions on Ubuntu 24.04 with GTK 4.14.5. The X11 driver used XTest. The Sway
driver used a standard US XKB map with the virtual keyboard protocol and a
private compositor seat. The X11 Orca 46.1 trace recorded the fixture's frame,
keystroke announcements through a silent Speech Dispatcher backend, and
the braille presentation `Filter records 你`.

The Wayland run covers the AT-SPI provider and GTK compose. Orca 46.1 in
this headless Sway session required `DISPLAY` during startup. The IBus
Pinyin candidate panel and Orca presentation on a Wayland desktop remain
separate acceptance cases. GTK/MyGO clears a selected draft from the signal
when preedit starts. The palette change preserves that in-progress edit
through confirmation. The MyGO GTK provider exposes virtual children for
reading via AT-SPI. Focus and activation of these controls use the desktop's
keyboard or pointer.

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

The Wayland run covers the AT-SPI provider and GTK compose. Orca 46.1's
`refresh_orca_modifiers` reads `DISPLAY` during startup and raised
`KeyError: 'DISPLAY'` in the pure headless Sway session. A separate run
provided a private Xvfb display to Orca alone. Sway kept XWayland disabled,
and the same fixture remained an `xdg_shell` surface with no `DISPLAY`.
Orca received the native GTK AT-SPI events for **Filter records** and
**Actions**, presented `Filter records 你` in braille, and sent a frame
announcement to the private silent Speech Dispatcher backend. Orca 48.1
also attempted to read `DISPLAY` on this Sway setup. Orca 50.0 with AT-SPI
2.56.2 skipped that XKB step and exited in `Atspi.Device.new_full` before
presenting the controls on Sway 1.9.

GTK/MyGO clears a selected draft from the signal when preedit starts. The
palette change preserves that in-progress edit through confirmation. The
MyGO GTK provider exposes virtual children for reading via AT-SPI. Focus
and activation of these controls use the desktop's keyboard or pointer.

## Orca speech on native GNOME Wayland

The standalone Native consumer passed on Debian 13 with GNOME Shell and
Mutter 48.7, GTK 4.18.6, AT-SPI 2.56.2, and upstream Orca 50.0 at
`52537ecdb1413505bf223f5047ec6c3f16ef25fb`. A disposable container ran the
stock compositor headless with `--no-x11` and a virtual monitor. `DISPLAY`
was unset and the container had no Xorg, XWayland or Xvfb process. It used
private session and system buses and private XDG directories. Orca took
ownership of `org.gnome.Orca.KeyboardMonitor` on the private session bus.

The fixture used `AutoFocus` on **Filter records** at startup and the same
published v0.6.1 Native and Presets modules. It retained the field focus and
selected text after switching the theme. A Tab key sent through Mutter's
isolated Remote Desktop input moved focus to **Actions**. Orca sent
both `Filter records` and `Actions` to Speech Dispatcher during the run.
Its eSpeak NG module produced 584,298 bytes of PCM, including nonzero
samples, through the private ALSA file output. The fixture binary SHA-256 was
`825e0c567037d702c536622dfc59e4531ff8c91ed4e523a5299016ca798add51`.

## IBus Pinyin on X11

The same published Native and Presets `v0.6.1` fixture with MyGO
`v1.0.0-beta.2` passed a separate X11 candidate-window run on 2026-12-07.
The run used Xvfb and Openbox with a private D-Bus session and temporary XDG
config, cache, data and runtime directories. Ubuntu's `ibus-libpinyin`
1.15.7-1build2 and its data and libraries were extracted into a private
directory and made available through a user and mount namespace.

Start the normal IBus configuration component and GTK panel in the private
desktop. Launch the fixture above with `GTK_IM_MODULE=ibus`, select the
`libpinyin` engine, and read it back with `ibus engine`. The earlier setup
disabled the configuration component. In that setup the engine reported
`IBus config component is not ready!` and selection timed out.

With **Filter records** focused, type `nihao`. The IBus GTK panel displayed
candidate rows and AT-SPI read `你好`, `你好吗`, `你`, `尼` and `呢`.
Send `theme` while the panel is open. The field retains focus and pressing
`1` commits `你好` to both the application signal and the AT-SPI text.
The same run verified the nested menu, dialog and Escape focus return.
The fixture binary SHA-256 was
`63db8af15def8c14803731147d7ef3bffd85546615f1a0641d1157bf8662991b`.
## IBus Pinyin on Wayland

The same published modules passed on Sway 1.9 with a private headless output,
XWayland disabled and `DISPLAY` unset. Sway reported the fixture as
`xdg_shell`. It used GTK 4.14.5, the IBus 1.5.29 GTK panel and `ibus-libpinyin`
1.15.7-1build2. The session bus, `HOME`, and XDG configuration, data, cache
and runtime directories were assigned to the private profile before starting
the desktop and its services. The fixture binary SHA-256 was
`03683cbac11353c16beaf1e62b84c4a0e34af6cdd0fc0f3535b122bb4db3b06c`.

Start IBus with its configuration component and GTK panel enabled, select
`libpinyin`, and launch the fixture with `GDK_BACKEND=wayland` and
`GTK_IM_MODULE=ibus`. Type the complete `nihao` preedit through one Wayland
keyboard connection. Send `theme` while the GTK panel is showing its
candidates, and then press `1` through the same connection. Using a new
virtual keyboard connection for each letter disrupted composition in this
fixture.

AT-SPI reported `你好`, `你好吗`, `你`, `尼` and `呢` in the GTK panel. The
first candidate remained showing when the scope switched from dark to light,
and focus stayed in **Filter records**. Pressing `1` committed `你好` to the
fixture signal and AT-SPI text. The same run exercised the nested menu and
dialog and confirmed Escape returned focus to **Actions**.

## Published v0.6.2 repeat

Both native Wayland checks passed again using one independent binary linked
to published Native and Presets `v0.6.2`, with no Go module replacements.
GNOME Orca announced both controls and synthesized 584,298 bytes of PCM.
Sway showed the five Pinyin candidates, retained preedit and focus through
the theme change, and committed `你好`. The same Sway run exercised the
nested menu and dialog and verified focus restoration. The fixture SHA-256
was `cefdf66f459226ae6dffda39ec5d2316901b1b8803bf4e1edfaf7a6dee1634fc`.

## Direct AT-SPI editing probe

An isolated Sway session on GTK 4.14.5 compared DezirClip's existing
`mygo-v1.0.0-beta.2-native-v4` toolkit stack to a temporary copy with an
accessibility-only `GtkEntry` for eligible single-line fields. Both consumers
used the published Native and Presets `v0.6.2` modules. The baseline field
exposed `Accessible`, `Component` and `Text`. The candidate exposed a single
field with the same label and added `EditableText`.

Real AT-SPI calls set `你好😀`, inserted `界`, and removed the final two
characters. AT-SPI Text and the app signal agreed after each call and after
a theme change. Direct setting of the read-only field returned false. The
password field remained masked and the multiline field retained its virtual
reading path. The same candidate field kept its keyboard focus and selection
behavior, and a real GTK compose sequence committed `你` through another theme
change. The acceptance log SHA-256 was
`eaac8ec5ca01d693663ecaa1257f337519ecd2707b31eb163a135a85b6221222`.

The prototype remains isolated. GTK exposes `EditableText` through widget
capabilities. Its `PasteText` handler starts an asynchronous clipboard read
with a borrowed widget pointer and supplies no cancellation to the virtual
provider. MyGO can retire the detached widget while that read is pending.
Safe release of this approach requires a GTK lifetime guarantee for the
pending operation or a public editable interface for virtual accessibles.
[GTK 4.14.5 AT-SPI editable-text dispatcher](https://github.com/GNOME/gtk/blob/4.14.5/gtk/a11y/gtkatspieditabletext.c#L143-L162)

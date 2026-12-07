# Live WebKitGTK input and nested dialogs

On 2026-12-07 the published React 0.6.1 package ran inside WebKitGTK
2.52.6 with GTK 3 on private Xvfb/Openbox and Sway sessions. The standalone
page used `ThemeRoot`, `Field`, and `DialogView`. It had two sibling
FlatWhite scopes and a pair of nested dialogs. AT-SPI read the field's
entry role and accessible name. XTest drove X11 input. The Sway input
driver provided a full standard US XKB keymap through the compositor's
virtual keyboard protocol.

| Case | Published React 0.6.1 | Same package with the revised modal source |
| --- | --- | --- |
| Change the theme of a focused field with `seed` selected | Both sessions retain focus, selection `[0, 4]`, and the sibling's value | Passed again in both sessions |
| Change the theme during GTK Unicode preedit | Both retain the focused field and live DOM composition for `u4f60`. Enter commits `你` and the sibling retains its value | Passed again in both sessions |
| Close the inner dialog with Escape | Both dialogs dismiss and focus leaves the opening button | The inner dialog alone dismisses. Focus returns to its opener. A second Escape dismisses the outer dialog and restores its opener |

The real IME run used `GTK_IM_MODULE=gtk-im-context-simple`. The GTK
input context reported the marked `u4f60` sequence, then a committed
`你`. The page received composition and input events across the palette
change. IBus Pinyin's candidate panel remains a separate case.

React delivers a child dialog's cancel event to its ancestors. The modal
surface now filters cancel events by their original target. The
[React consumer fixture](../scripts/fixtures/react-controls/main.tsx)
replays this sequence using **Add revision** and **Review revision limits**.
It checks focus, the parent form's draft, and the separate behavior of a
busy dialog. Run `pnpm run verify:react-consumer` to verify the packed
candidate in its independent browser consumer.

The WebKitGTK replay above used the official 0.6.1 package with only the
modal source replaced for the candidate column. It covers GTK input and
WebKit focus behavior for these controls. The DezirClip packaged application
has its own acceptance evidence.

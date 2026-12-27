# Historical theme package

`cove-0.9.1.dezirotheme` is a frozen output from the released
`github.com/qiyuanhuakai/deziro-ui/packages/ui-native@v0.9.1` module with no
local replacement. It contains the original Cove design under
`LicenseRef-MITNC-1.0 OR GPL-3.0-only`. The test pins the exact archive
bytes. Do not regenerate the fixture with a new writer.

The producer ran in a temporary Go module with `GOWORK=off`. Its inputs were

```go
recipe, err := themes.Read("cove")
if err != nil { panic(err) }
native, err := themes.ReadSkin("cove")
if err != nil { panic(err) }
archive, err := themefile.Pack(themefile.Document{
    Format: "deziro-native-theme", Version: 3,
    ID: "reader-091", Name: "Cove 0.9.1", Author: "Deziro UI",
    Recipe: recipe, Native: native,
}, nil, nil)
if err != nil { panic(err) }
```

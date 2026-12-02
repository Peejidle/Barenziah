# Barenziah

A small TUI note taking app that I made to keep track of project ideas.

As I continue learning to program I keep coming up with ideas for things I want to build but cannot possibly remember all of them all the time. Due to that I have let a lot of project ideas slip away. So I decided to just build myself a TUI to specifically fix this.

## Installation

Requires Go 1.27+ and a C compiler (gcc), since the SQLite driver uses cgo.

```
go install github.com/Peejidle/barenziah@latest
```

Make sure `~/go/bin` is in your `PATH`.

## Usage

```
barenziah
```

### Keybinds

**List**

| Key | Action |
| --- | --- |
| `↑`/`k`, `↓`/`j` | Move |
| `enter` | Open note |
| `n` | New note |
| `d` | Delete note |
| `/` | Filter |
| `q` / `esc` | Quit |

**Editing**

| Key | Action |
| --- | --- |
| `enter` | Confirm title |
| `ctrl+s` | Save note |
| `esc` | Discard and go back |

`ctrl+c` quits from anywhere.

## Data

Notes are stored in a SQLite database at `~/.local/share/barenziah/notes.db`.

## Popup on a keybind (Hyprland)

Tested on Hyprland 0.57.2 with the Lua config.

Launch it in its own Ghostty window with a unique class:

```
ghostty --class=barenziah.popup -e ~/go/bin/barenziah
```

Then add a window rule matching `barenziah.popup` to float, size and center it, and bind a key to the command above.

```lua
hl.window_rule({
 name = "barenziah-float",
 match = { class = "^(barenziah\\.popup)$" },
 float = true,
 center = true,
 size = "500 400",
})

local mainMod = "SUPER" -- "Windows" key
local home = os.getenv("HOME")

-- N: Notes (Barenziah in a floating Ghostty window)
hl.bind(mainMod .. " + ALT + N", hl.dsp.exec_cmd("ghostty --class=barenziah.popup -e " .. home .. "/go/bin/barenziah"))
```

## Next Steps

- Add function to copy and paste within notes.
- More to come...

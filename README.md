# zmux

A keyboard-driven terminal UI for managing archives on any Linux distribution.
zmux detects an archive's type, previews its contents, and creates or extracts
archives by driving the standard tools you already have installed (`tar`,
`unzip`, `zip`, `7z`, `unrar`, ...). No archive libraries are linked in.

```
+------------------+-------------------------------------+
| explorer         | preview (archive contents, files)   |
|                  |                                     |
|                  +-------------------------------------+
|                  | info (type, size, format, tool)     |
+------------------+-------------------------------------+
| status bar                                             |
+--------------------------------------------------------+
```

Each pane has its name (Explorer, Preview, Info) in its top border; the
focused pane's name and border use the accent colour. The status bar shows the
most useful keys as bound in your configuration, always ending with the
settings, help and quit keys; on a narrow terminal the hints at the end of the
list are dropped first.

Run `zmux` with no arguments; it starts in the current directory.

## Demo

![zmux demo](assets/demo.gif)

*Browsing, searching, creating and adding to an archive.*

## Screenshots

![Explorer, preview and info panes](assets/explorer.png)

*The explorer, with the preview and info panes and the key hints in the status bar.*

![Searching the explorer](assets/explorer-search.png)

*`/` filters the current folder by name as you type.*

![Searching inside an archive](assets/archive-search.png)

*With the preview focused, the same search works inside an archive's contents.*

![Large archive notice](assets/large-archive.png)

*Large archives are not listed automatically; press `p` to list them.*

![Create archive dialog](assets/create-archive.png)

*Creating an archive from the marked files: pick a name, format and destination.*

![Create a password-protected zip](assets/create-password.png)

*Zip and 7z archives can be protected with a password.*

![Create progress](assets/progress.png)

*Progress, speed and the current entry while an archive is being written.*

![Add to an existing archive](assets/append.png)

*`A` adds the marked files to an existing archive.*

![Password-protected archive](assets/password-protected.png)

*A protected archive asks for its password before listing.*

![Password prompt](assets/password-prompt.png)

*The password prompt.*

## Default keys

| Key | Action |
|---|---|
| `j` / `k` (`down` / `up`) | move down / up |
| `h` / `l` (`left` / `right`, `enter`) | parent directory / enter directory |
| `g` / `G` (`home` / `end`) | first / last entry |
| `ctrl+d` / `ctrl+u` | half page down / up |
| `space` | mark / unmark entry |
| `a` | create an archive from the marked entries (or the entry under the cursor) |
| `A` | add the marked entries (or the one under the cursor) to the top level of an existing archive; type or confirm the archive in the prompt (it defaults to the archive under the cursor when files are marked) |
| `x` | extract the archive under the cursor |
| `d` | move the marked entries (or the one under the cursor) to the trash, after a Yes/No dialog (`y`/`n`, `h`/`l` to switch, `enter` to confirm; No is the default) |
| `D` | delete the marked entries (or the one under the cursor) permanently, after a Yes/No dialog that says it cannot be undone. A folder's contents are named in the dialog |
| `p` / `e` | focus the preview pane / the explorer. On an archive, `p` opens its contents as a tree (see below); elsewhere `j`/`k`/`ctrl+d`/`ctrl+u`/`g`/`G` scroll the preview. The focused pane has an accent border |
| `/` | search the focused pane by name: the explorer's current folder, or (preview focused) the archive tree |
| `.` | show or hide hidden files (shown by default) |
| `s` / `S` | cycle the sort (name, size, time) / reverse the order |
| `~` | go to a path |
| `m` / `'` | bookmark the current folder / open the bookmark list |
| `ctrl+o` / `tab` | previous / next folder in the session history |
| `ctrl+c` | cancel the running operation (partial output is removed) |
| `,` | open the settings menu (theme, background, key bindings) |
| `?` | help (shows effective keys and config warnings) |
| `q` | quit |

Create, extract and delete run in a modal dialog with a spinner that blocks the
explorer and preview until the operation finishes. Creating an archive also
shows progress in the theme's colours: a bar with a percentage, the entries
added out of the total and how many are left, the entry being added, and the
amount written with the speed and the time left (store-only) or elapsed
(compressed). For a store-only archive the percentage follows bytes; for a
compressed one it follows entries added, so it is approximate. 7z names files
but not folders, so its entries are files only. Then the dialog shows the result
("Archive created", "Extracted", "Moved to trash") with an OK button (`enter`/`esc`).
`ctrl+c` cancels while it runs. Failures (for example missing permissions) use
the same kind of dialog and stay until acknowledged. Short messages in the
status bar disappear on the next key press.

`d` uses the freedesktop trash (`$XDG_DATA_HOME/Trash`, default
`~/.local/share/Trash`), so a deleted file can be restored from your file
manager. Files on another filesystem are moved with `gio trash` or `trash-put`
when one is installed; otherwise the dialog reports the error and nothing is
removed.

File names and text are shown as they are, except where a terminal counts the
width of the characters differently from the layout (some Thai and Devanagari
text, some emoji sequences). Those lines show the non-ASCII characters as
`\uXXXX` escapes so that the screen cannot break. Control characters are
always shown as `^X` (for example `^[` for ESC).

Zip and 7z archives can be created compressed (the default) or with
**Compress** set to off. Store-only archives are written without compression,
which is much faster for large folders but gives a larger file.

Adding to an existing archive (`A`) works for zip, 7z and tar, including
tar.gz, tar.bz2, tar.xz and tar.zst; rar and single-file `.gz`/`.xz`/... cannot
be modified. The work is done on a temporary copy that replaces the archive only
on success, so a failure or cancel leaves it unchanged (it needs free space equal
to the archive's size). If an entry with the same name is already at the top
level, zmux asks before replacing it; in a tar the newer copy is appended and wins
when extracting. Compressed tars are decompressed and recompressed, so large ones
are slow. Encrypted zip and 7z archives ask for the password.

Extraction goes into a new folder next to the archive, named after it with the
archive extensions removed (`a.tar.zst` -> `a/`). If that folder exists, zmux
uses `a_N` where `N` is one more than the highest existing `a_N` (or `1`).

A source that is a symlink to a folder is archived with the folder's contents
under the link's name (links found inside folders are kept as links).

## Searching the explorer

Press `/` with the explorer focused to filter the current folder by name
(case-insensitive substring) as you type. Letters go into the search box, not
to actions. `up`/`down` move, `enter` keeps the filter, `esc` clears it. The
filter also clears when you change folder or the listing reloads; marks on
hidden entries are kept. To search inside an archive, press `p` first, then `/`.

## Navigating

- `.` hides or shows entries starting with a dot. They are shown by default;
  the choice lasts for the session. Marked hidden entries stay marked.
- `s` cycles the sort through name, size and modification time (largest and
  newest first), and `S` reverses it. Folders always stay above files. The
  folder line shows the active sort and `no hidden` when they differ from the
  defaults; the choice lasts for the session and applies to every folder.
- `~` opens a path prompt. It accepts absolute paths, `~`, and paths relative
  to the current folder. A path to a file opens its folder with the cursor on
  that file. `esc` cancels.
- `m` bookmarks the current folder and `'` opens the list: `enter` goes there,
  `d` removes the bookmark. Bookmarks are saved in the config file as
  `bookmarks = ["/home/me/src"]` (absolute paths).
- `ctrl+o` goes back to the previous folder (with the cursor where you left
  it) and `tab` goes forward again. Terminals send `ctrl+i` as `tab`, which is
  why forward is `tab`.

## Browsing and searching an archive

Archives of 200 MB or more are not listed when the cursor lands on them,
because listing a compressed archive reads all of it. The preview says so;
press `p` (or `p` then `/`) to list it. While a listing is being read, the preview
pane shows "Loading…" (or "Loading full listing…" for the tree) with an
animated spinner.

Press `p` on an archive to load its whole listing as a collapsible tree in the
preview pane (the explorer keeps showing the disk):

- `j`/`k` move, `l` / `enter` expand a folder, `h` collapses it (or goes to the parent).
- `/` opens a search box. Typing filters the whole archive by file name
  (case-insensitive substring) and shows matches with their folders open.
  `enter` keeps the filter and jumps to the first match, `esc` clears it.
- `x` extracts only the selected file or folder, into a new folder next to the
  archive (`a/`, `a_1/`, ...), keeping its path inside. Names are matched
  literally. A password entered for the preview is reused.
- `e` returns to the explorer; `esc` clears the filter, or leaves the tree.

## Supported formats

| Format | List / extract | Create |
|---|---|---|
| zip | `unzip`, `7z`, `bsdtar` | `zip`, `7z` |
| tar, tar.gz, tar.bz2, tar.xz, tar.zst | `tar` (+ `gzip`/`bzip2`/`xz`/`zstd`), `bsdtar` | `tar` (+ compressor) |
| 7z | `7z`/`7zz`/`7za`, `bsdtar` | `7z` |
| rar | `unrar`, `7z`, `bsdtar` | - |
| gz, bz2, xz, zst (single file) | the matching compressor | - |

Every tool is optional. Formats whose tools are missing are disabled, and zmux
tells you what to install (with a package command for common distributions).

## Passwords

Password-protected **zip** and **7z** archives are supported.

- Extracting or previewing a protected archive opens a masked password
  prompt (3 attempts; `Esc` cancels). 7z archives with encrypted file names
  prompt when you open them; protected zips prompt when you extract.
- When creating a zip or 7z, the create dialog shows `Pass:` / `Again:`
  fields. Leave them empty for no protection. 7z encrypts file names too; zip
  uses AES-256 (via `7z`).
- Passwords are kept in memory only for the operation. `7z` receives them on
  stdin. If `7z` is missing, zmux falls back to `unzip -P`, `zip -P` or
  `unrar -p` and shows a warning: the password is then briefly visible to other
  local users in the process list, and `zip` uses the weaker ZipCrypto.

## Settings menu

Press `,` to change the theme, the background mode and key bindings without
editing files. Navigate with the usual movement keys, `enter` to open or
apply, `esc` to go back.

- **Theme:** moving the cursor previews each theme live; `enter` keeps and
  saves it, `esc` restores the previous one.
- **Appearance:** toggle the transparent background.
- **Key bindings:** `enter` rebinds the selected action (press the new key),
  `a` adds an extra key, `x` removes a key (press it), `r` resets to the
  default. Choosing a key that another action uses asks whether to reassign
  it. The last key of `settings` cannot be removed.

Changes apply immediately and are saved to `config.toml` after each change.
**Saving rewrites the file**: comments, formatting and unknown settings are
not kept (the previous file is copied to `config.toml.bak` the first time you
save in a session). Only bindings that differ from the defaults are written.
If the file cannot be written, the change stays active for the session and an
error says it was not saved.

## Configuration

Settings live in `$XDG_CONFIG_HOME/zmux/config.toml` (default
`~/.config/zmux/config.toml`). Everything is optional; mistakes produce
warnings (shown in the `?` help) and never stop zmux from starting.

```toml
# Built-in themes: rose-pine, catppuccin-mocha (default),
# catppuccin-macchiato, gruvbox
theme = "gruvbox"

# true (default): keep your terminal's own background, so transparency works.
# false: paint the theme's background color.
transparent_background = true

# Override single colors. Roles: background, foreground, muted, border,
# selection, selection_text, directory, archive, marked, error, accent.
[theme_overrides]
accent = "#ff8800"

# Map an action to a key or a list of keys. Listing an action replaces its
# default keys; unlisted actions keep theirs.
[keys]
quit = ["q", "ctrl+q"]
extract = "E"
half_page_down = "ctrl+f"
```

Actions: `move_down`, `move_up`, `parent`, `enter`, `first`, `last`,
`half_page_down`, `half_page_up`, `toggle_mark`, `create`, `append`, `extract`,
`delete`, `delete_permanent`, `focus_explorer`, `focus_preview`, `search`, `toggle_hidden`, `sort`, `sort_reverse`, `goto`, `bookmark_add`,
`bookmarks`, `back`, `forward`, `cancel`, `help`, `settings`, `quit`. An empty list (`extract = []`) leaves an action unbound.

Key syntax: a single character (`j`, `G`, `?`), a named key (`enter`, `space`,
`tab`, `esc`, `up`, `down`, `left`, `right`, `home`, `end`, `pgup`, `pgdown`,
`backspace`, `delete`), or one modifier plus a key (`ctrl+d`, `alt+x`,
`shift+tab`). Multi-key sequences such as `gg` are not supported.

If two actions share a key, the one you configured wins and a warning is shown.

Colors are `#rrggbb`; on terminals without truecolor they are mapped to the
nearest 256- or 16-color values.

## Build

```
make             # host binary and linux/darwin builds into dist/
make build       # host binary only, dist/zmux
make linux       # linux amd64 and arm64
make darwin      # macOS amd64 and arm64
make package     # .tar.gz per binary plus checksums.txt in dist/
make check       # go vet and go test
make screenshots # retake the README screenshots and demo GIF
make help        # list all targets
```

`zmux --version` prints the build version. Every push to `main` runs the tests
(CI workflow) and replaces the **Latest build (main)** pre-release on GitHub with
fresh linux and macOS binaries (amd64 and arm64) and a `checksums.txt`.

### Releasing

Pushing a version tag updates the Homebrew formula in
[`tiberiu-dascal/homebrew-tap`](https://github.com/tiberiu-dascal/homebrew-tap)
(Homebrew workflow), after which `brew upgrade zmux` installs it:

```
git tag v0.2.0 && git push origin v0.2.0
```

The workflow needs a repository secret `TAP_TOKEN`: a token with write access
to the tap repository (contents: read and write). Without a tagged release,
`brew install --HEAD tiberiu-dascal/tap/zmux` builds the current `main`.

Binaries are built with `CGO_ENABLED=0`, as `go build -o dist/zmux ./cmd/zmux`
would. They go in `dist/`, which is git-ignored.

### Screenshots

The screenshots and the demo GIF in `assets/` are generated by
[VHS](https://github.com/charmbracelet/vhs) from `docs/vhs/screenshots.tape`
and `docs/vhs/demo.tape`, in a sample folder built by `docs/vhs/demo.sh`.
`make screenshots` retakes them; it needs `vhs`, `ttyd`, `ffmpeg`, `zip` and `7z`.

## License

MIT, see [LICENSE](LICENSE).

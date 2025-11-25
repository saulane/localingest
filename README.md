# localingest

`localingest` walks a local folder, concatenates the contents of source/text files, and copies the result to your system clipboard. It is useful for quickly sharing the full contents of a project or directory while respecting file-type and exclusion rules.

## Prerequisites

- Go 1.24 or newer (see `go.mod`).
- macOS, Linux, or Windows with clipboard access (provided by [`golang.design/x/clipboard`](https://pkg.go.dev/golang.design/x/clipboard)). macOS already has the prerequisites installed; Linux may require an X11/Wayland clipboard provider.

## Installation

```bash
# Clone the repo
git clone https://github.com/saulane/localingest.git
cd localingest

# Download module dependencies
go mod download
```

## Build

```bash
go build -o localingest
```

This produces a standalone `localingest` binary in the project root.

## Run (without building)

```bash
go run . <path-to-folder>
```

## CLI Usage

```
localingest [--exclude pattern1,pattern2,...] <path>
```

- `<path>`: Required. Root directory to traverse.
- `--exclude`: Optional. Comma-separated list of file or folder names to skip. You can repeat the flag multiple times. The program always ignores `node_modules` and hidden files/folders.

Only files with one of the following extensions are included: `txt`, `md`, `json`, `yaml`, `yml`, `xml`, `csv`, `html`, `css`, `js`, `go`, `py`, `java`, `c`, `cpp`, `h`, `hpp`, `php`, `rb`, `swift`, `ts`, `tsx`, `sql`, `sh`.

## Examples

Copy all relevant files from the current directory:

```bash
./localingest .
```

Exclude build artifacts and git metadata:

```bash
./localingest --exclude dist,build,.git ./my-project
```

Pass the flag multiple times if you prefer:

```bash
./localingest --exclude dist --exclude build ./my-project
```

## Output

On success the program prints `"Folder content copied to clipboard!"` and your clipboard now holds a concatenation of every matching file prefixed by its path, e.g.:

```
=== path/to/file.go ===
<file contents>
```

Paste anywhere (chat, email, editor) to share the combined snapshot.

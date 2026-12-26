# Download Organizer

A small command-line tool, written in Go, that sorts the files in `~/Downloads` into category folders based on their extension. I built it to practice Go.

## Requirements

- Go 1.27.5 or later

## Usage

Run from the project root, so that `config.json` is found.

Preview the moves without changing anything (the default):

```sh
go run ./cmd/organizer
```

Move the files:

```sh
go run ./cmd/organizer -dry-run=false
```

There is no undo, so check the preview first.

## Configuration

`config.json` maps each folder name to a list of extensions:

```json
{
  "Images": [".png", ".jpg"],
  "Documents": [".pdf", ".txt"]
}
```

Each extension needs a leading dot and can belong to only one category. Matching ignores case.

## Behavior

- Files with an extension that isn't listed go to `Other`.
- Hidden files (names starting with `.`) are left alone.
- Folders are skipped, including macOS `.app` bundles.
- Existing files are not overwritten: a duplicate is renamed, for example `photo_1.jpg`.
- If a file can't be moved, the error is reported and the rest are still processed.

## Project layout

```
cmd/organizer/    command-line entry point
internal/config/  loads and validates config.json
config.json       sorting rules
```

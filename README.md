# shgit

A partial Git reimplementation in Go. It stores file contents as Git-format blobs, using only the standard library.

## What it does

- `shgit init` creates a `.shgit/` directory with `objects/`, `refs/heads/`, `HEAD`, `config` and `index`.
- `shgit hash-object <file>...` prints the SHA-1 of each file as a Git blob.
- `shgit add <path>...` writes each file as a compressed object and records it in the index. `shgit add .` walks the tree and skips `.shgit`.

## How it works

- A blob is `blob <size>\0<content>`, hashed with SHA-1. The hash matches what `git hash-object` prints for the same file (checked on a small text file).
- Objects are written zlib-compressed to `.shgit/objects/<first 2 hex chars>/<rest>`, the same layout Git uses. If the object already exists it is left alone.
- The file is read in 1 KiB chunks. Its size is compared before and after the read, and the add fails if it changed in between.
- The index is a plain text file with one line per entry: mode, hash, path. This is not Git's binary index format.
- Commands are a map from name to handler function, dispatched from `os.Args[1]`.

## Running it

```sh
go build -o shgit .
cd some/project
/path/to/shgit init
/path/to/shgit hash-object README.md
/path/to/shgit add .
cat .shgit/index
```

## Status

Early prototype.

- `commit` and `log` are not implemented (the stubs are commented out). There are no trees, commits or branches yet.
- Because objects are Git-format but the index is not, real `git` cannot read a `.shgit` repo.
- If an object already exists, `add` skips it and does not write an index entry for it.
- Running it without a command panics, and error handling is uneven.
- No tests.

# filebrowser: find in this folder

**Why:** folders can hold hundreds of files, and the top search covers every
folder and depends on the search index (rebuilt every 6 hours).

**Design (approved 2026-12-23):** a "Find in this folder" box beside the
breadcrumb; its own full-width row on phones.

- Filters as you type, on names: any part, any case, all words, any order.
- Every file type, plus the names of direct subfolders. List, grid and tracks.
- Combines with the extension Filter. Hidden rows are unselected, and
  "select all" takes only what shows.
- "3 of 344" / "No matches in this folder" underneath. Esc or x clears it;
  opening another folder does too.
- Loop still plays the whole folder.

**Not included:** looking inside subfolders.

**Approaches:** filter the rows already on the page (chosen: instant, never
stale); a "This folder" scope in the top search (uses the index, so new files
are missing, and shows few files per folder).

**Checks:** `folder_find_test.go`, `verify/folder-find.mjs`.

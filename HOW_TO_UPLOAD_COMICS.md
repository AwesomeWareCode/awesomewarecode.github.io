funnywa.rs has a system for automatically uploading/managing comics using a set of internal tools written in the Golang programming language.
After downloading Golang and ensuring its in your path, open the folder in your terminal and run any of the following commands

**List Comics:** `go run ./cmd/comicupload list`

**Add new comic wizard:** `go run ./cmd/comicupload add` (see below on options)

**Remove comic wizard:** `go run ./cmd/comicupload remove`

**Reschedule a comic:** `go run ./cmd/comicupload redate`

All of these modify the `comics.db` file in repo. Once you make the necessary changes, you must then use Git to push the new changes, at which point they should be hosted on Github Pages.

By default, the site looks for assets/bites/<number>.png for the comic and assets/bites/thumbnail_<number>.png for its 64x64 thumbnail. If a comic is wide horizontally (i.e. 2x3 panels) then it needs the "wide" option set so that it'll correctly show up on the page. A comic also might not be a comic, which in case it can be marked as "custom" so you can construct the comic yourself by typing the proper `.md` file in `pages/funnybites`. These .md files are a weird mix between HTML and Markdown, just use any one of them as a template and you'll be fine.

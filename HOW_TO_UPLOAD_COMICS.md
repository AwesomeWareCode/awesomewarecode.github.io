funnywa.rs has a system for automatically uploading/managing comics using a set of internal tools written in the Golang programming language.
After downloading Golang and ensuring its in your path, open the folder in your terminal and run any of the following commands

**List Comics:** `go run ./cmd/comicupload list`
**Add new comic wizard:** `go run ./cmd/comicupload add`
**Remove comic wizard:** `go run ./cmd/comicupload remove`
**Reschedule a comic:** `go run ./cmd/comicupload redate`

All of these modify the `comics.db` file in repo. Once you make the necessary changes, you must then use Git to push the new changes, at which point they should be hosted on Github Pages.

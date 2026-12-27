# iup-go groundwork test project

Spike for deciding whether [`gen2brain/iup-go`](https://github.com/gen2brain/iup-go) is the native-widget backend for a future PLAIN `Forms` module. See [`SPEC.md`](SPEC.md) for the goals, widget matrix, and handoff notes.

Requires Go ≥ 1.25 (local: 1.27.5), `CGO_ENABLED=0` (the Makefile sets this; the default CGo path needs GTK3 `-dev` packages on Linux), and a display (`DISPLAY=:0`, or run under `xvfb-run`).

```sh
make build       # CGO_ENABLED=0 binaries in build/
make smoke       # 32-check zero-interaction harness (requires DISPLAY)
make test        # display-gated Go tests
make showcase    # interactive manual checklist app
make crossbuild  # linux/windows/darwin static-go binaries, no C toolchain
make deps        # runtime library dependency report
```

## Project layout

- `SPEC.md` — specification, findings, risks, PLAIN handoff.
- `pkg/forms` — backend-neutral PLAIN-shaped API (`forms.go`) and IUP adapter (`iup.go`).
- `cmd/smoke` — deterministic harness; no human interaction or modal dialogs.
- `cmd/showcase` — interactive form with all widgets, menubar, and native dialogs.

## Results so far (Linux/amd64, Go 1.27.5, iup-go v0.42.0)

- `CGO_ENABLED=0` builds succeed for linux/amd64, windows/amd64, and darwin/arm64 from Linux (~3.4–3.7 MB binaries, no C compiler needed).
- `make smoke`: 32/32 PASS; `go test ./...`: 6/6 PASS.
- **Runtime caveat:** the embedded Linux `libiup.so` dynamically links GTK3 (and GLib/cairo/pango/X11/Wayland). `CGO_ENABLED=0` removes the *build* toolchain, not the Linux *runtime* GTK3 dependency. Windows/macOS use OS-supplied Win32/Cocoa libraries.
- **Lifecycle caveat:** `iup.Open()` may be called only once per process (re-opening aborts in GLib); forms can be created/destroyed repeatedly within one session.
- **Threading caveat:** whichever OS thread calls `MainLoop()` becomes the UI thread; all attribute calls must happen there, with `PostMessage` as the cross-thread path.

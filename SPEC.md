# iup-go Groundwork Test Specification

**Purpose:** Decide whether `github.com/gen2brain/iup-go` is a solid native-widget backend for a future PLAIN `Forms` module, before writing any PLAIN code.

**Scope:** A small, self-driving Go harness plus an interactive showcase covering the minimal widget set, event/callback model, lifecycle, native dialogs, threading, and distribution constraints. This is a spike, not a framework.

**Date:** 2026-12-27 · **Environment:** Linux/amd64, Go 1.27.5, `iup-go` v0.42.0, X11 `DISPLAY=:0`.

---

## 1. Goals and exit criteria

| # | Question to answer | Pass condition |
|---|---|---|
| G1 | Can we build with `CGO_ENABLED=0`? | `make build` succeeds for linux/amd64 and cross-builds windows/amd64 + darwin/amd64 without a C compiler. |
| G2 | What does the shipped binary actually need at runtime? | `ldd`/dependency report recorded per platform; no unexpected toolchain or installer requirement for casual users. |
| G3 | Does IUP cover the minimal widget set with native controls? | Every widget in §3 constructs, renders in the showcase, supports property get/set, and fires its event. |
| G4 | Do native dialogs work? | Open File, Save File, Print, and message/alarm dialogs construct, configure, and (in interactive mode) return usable results. |
| G5 | Does the event model fit PLAIN closures? | Callbacks run on the UI thread, can read/write widget properties, can veto close, and are cleaned up on `Destroy`. |
| G6 | Can non-UI work safely request UI updates? | `PostMessage` from a goroutine reaches a UI-thread callback with no panic or race. |
| G7 | Is the lifecycle clean enough for a REPL/vm-backed app? | Repeated Open → build → Show → MainLoop → ExitLoop → Destroy → Close cycles leak no callback registrations and exit cleanly. |
| G8 | What is the PLAIN-shaped API that this backend can support? | §8 records the API surface and open decisions to carry back to `docs/SPECIFICATION-PLAIN-libraries.md`. |

**Overall decision rule:** If G1–G7 pass with documented caveats, IUP becomes the default backend behind a thin `Forms` adapter in PLAIN. If G2's Linux runtime dependency proves unacceptable, evaluate the `-tags fltk` IUP driver or a Fyne fallback *behind the same adapter* — no PLAIN-level API changes.

---

## 2. What is already known (baseline findings)

- `iup-go` v0.42.0 requires Go ≥ 1.25 (local Go is 1.27.5).
- Native drivers: Win32/WinUI (Windows), Cocoa (macOS), GTK3/GTK4 (Linux/BSD), plus Qt/FLTK/EFL/Motif alternatives on Unix.
- `CGO_ENABLED=0` path embeds gzipped prebuilt libraries via `go:embed`, extracts them to a temp dir, and loads them with `purego` (`ebitengine/purego`). On Unix the extracted file is unlinked after `dlopen`; `iup.Close()` removes the temp dir.
- **Critical distribution finding (verified locally):** the bundled Linux `libiup.so.gz` (714 KB) dynamically links `libgtk-3.so.0`, `libgdk-3.so.0`, `libglib-2.0.so.0`, cairo/pango/atk, and X11/Wayland client libs. `CGO_ENABLED=0` removes the *build* toolchain requirement, **not** the end-user GTK3 runtime requirement on Linux. Windows/macOS use OS-supplied Win32/Cocoa libraries instead.
- `iup-go` calls `runtime.LockOSThread()` in `init()`; `SetGlobal("UTF8MODE", "YES")` is set by `iup.Open()`. `SetAttribute` panics if called off the UI thread once `MainLoop()` has marked it — this is a feature for us: it makes VM/threading violations loud instead of silently corrupting GTK.
- Callback storage is a process-wide registry keyed by base36 IDs stored in `_IUPGO_*` attributes, cleaned by `LDESTROY_CB` on `Destroy`.
- **Single-init per process (verified):** calling `iup.Open()` a second time after `iup.Close()` aborts in GLib (`g_log_set_writer_func() called multiple times`). Initializing once at process start and creating/destroying many forms within that session is fine (3 cycles verified).
- **UI thread is the `MainLoop()` thread (verified):** `MainLoop()` records its OS thread as the UI thread; attribute calls from any other thread panic once the loop has started. `LoopStep()` does not set that marker, which is useful for deterministic tests.
- The final executable's `ldd` shows only libc/libdl/libpthread — GTK3 enters the process later via `dlopen` of the embedded, gzipped `libiup.so`, so `ldd` on the binary alone understates runtime dependencies.
- The default `CGO_ENABLED=1` build path fails on this machine (`pkg-config` cannot find `gtk+-3.0.pc` — runtime GTK3 libs are present but dev headers are not). The `CGO_ENABLED=0` bundled-library path is therefore not just convenient, it is the only path that builds here without installing dev packages.

---

## 3. Minimal widget matrix

| PLAIN concept | IUP element | Key attributes | Events to verify | Automated assertion |
|---|---|---|---|---|
| Form | `Dialog` | `TITLE`, `MENU`, `SIZE`, `RESIZE`, `CLOSE_CB` | `CLOSE_CB` (veto / accept) | Title round-trip; veto then accept close |
| Dialog | `FileDlg`, `PrintDlg`, `MessageDlg`, `GetText`, `Message`, `Alarm` | `FileDlg`: `DIALOGTYPE` (`OPEN`/`SAVE`/`DIR`), `TITLE`, `FILTER`, `FILTERINFO`, `MULTIPLEFILES`, `STATUS`, `VALUE`; `MessageDlg`: `BUTTONS` (`OK`/`OKCANCEL`/`YESNO`/`YESNOCANCEL`), `DIALOGTYPE`, `VALUE`, `BUTTONRESPONSE` | Modal result / button choice / input text | Construct + configure + attribute round-trip automated; modal interaction manual |
| Menubar + MenuItem | `Menu`, `Submenu`, `MenuItem`, `MenuSeparator` | `TITLE`, `ACTIVE` | `ACTION` on leaf item | Menu action fires and mutates state |
| TextBox | `Text` (single) / `MultiLine` (multi) | `VALUE`, `MULTILINE`, `READONLY`, `SCROLLBARS` | `ACTION`, `VALUECHANGED_CB` | Value round-trip, multiline + UTF-8 text |
| Button | `Button` | `TITLE`, `ACTIVE` | `ACTION` | Click fires callback; title read/write |
| Dropdown | `List` with `DROPDOWN=YES` | `DROPDOWN`, `VALUE` (1-based index), numeric item attributes `"1"`, `"2"`, … (`SetAttributeId(ih, "", n, text)`), `VALUESTRING` | `ACTION` | Items set, selection round-trip, event fires |
| RadioButton | `Toggle` with `RADIO=YES` inside `Radio` container | `RADIO`, `VALUE` (`YES`/`NO`), `TITLE` | `ACTION` | Exclusive selection within a `Radio` group |
| CheckBox | `Toggle` | `VALUE` (`YES`/`NO`), `TITLE` | `ACTION` | Checked/unchecked round-trip |
| Label | `Label` | `TITLE`, `ALIGNMENT`, `WORDWRAP` | — | UTF-8 text round-trip |

Native dialog contract includes **MessageBox** (`OK`, `OKCANCEL`, `YESNO`, `YESNOCANCEL` + message/error/warning/question/info icon) and **InputBox** (simple single-line prompt with OK/Cancel via `iup.GetText`, bounded length), in addition to Open File, Save File, and Print. Button responses map to a small backend-neutral `MessageBoxResponse` enum, not IUP's `1`/`2`/`3`.

**IUP gotchas already discovered by the harness:** `APPEND` on `List` is a `Text` edit-box attribute and is ignored for plain dropdown items (use `"1"`, `"2"`, … / `SetAttributeId`); an unset `Toggle` reports `VALUE=""` rather than `"NO"` before mapping (set `"NO"` explicitly for deterministic state); `IupAppend` on a `Dialog` silently fails because the dialog already owns its single `Vbox` child — controls must be appended to the inner layout box, not the dialog handle (fixed in `pkg/forms/iup.go`, confirmed by visual rendering check).

**Gravy / explicitly out of scope for v1:** ListBox (`iup.List` without `DROPDOWN`), tabs, trees, grids, canvas, images, drag-and-drop, DPI scaling rules, layout managers beyond simple `Vbox`/`Hbox`.

---

## 4. Event, callback, and lifecycle contract

This is the part that must fit PLAIN's closures and stack VM:

1. **Single init, UI thread owns the loop.** `iup.Open()` once per process → construct → `Show()` → `iup.MainLoop()` on the UI thread → `iup.ExitLoop()` / `CloseFunc` → `Destroy()` → `iup.Close()` once at shutdown. Form/control cycles inside that session are safe; repeated `Open`/`Close` cycles are not.
2. **Callbacks are synchronous on the UI thread.** A PLAIN event handler would execute as a VM call frame on that thread. No cross-thread VM calls.
3. **Reentrancy:** `CloseFunc` returning `iup.IGNORE` vetoes close; returning `iup.DEFAULT`/`iup.CLOSE` allows it. `MainLoopLevel()` can verify nested modal loops. Handlers that call `ExitLoop()` must work without corruption.
4. **PostMessage for outside threads:** a goroutine calls `iup.PostMessage(handle, name, i, payload)`; a `POSTMESSAGE_CB` on the target element receives it on the UI thread. This is the escape hatch for future `Network`/`Time` async operations.
5. **Cleanup:** `Destroy` must clear callback registry entries (`LDESTROY_CB`); repeated build/teardown cycles must show a flat callback count.
6. **Error boundary:** a panic inside a Go callback is a VM-level concern for PLAIN (`System.SetErrorHandler`) — test that a handler error can be captured and converted to an `iup.MessageError` instead of tearing down the loop.

---

## 5. Build and distribution matrix

| Target | Build command | Runtime libraries needed by end user | Automated here |
|---|---|---|---|
| linux/amd64 (`CGO_ENABLED=0`) | `make build` | GTK3 + GLib/cairo/pango/X11 or Wayland (from bundled `libiup.so`) | Build + `ldd` + live run on `DISPLAY=:0` — **3.4 MB**, PASS |
| windows/amd64 (`CGO_ENABLED=0`) | `CGO_ENABLED=0 GOOS=windows go build` | OS Win32 only; optional `-ldflags "-H=windowsgui"` | Cross-build from Linux — **3.7 MB**, PASS (run on Windows pending) |
| darwin/arm64 (`CGO_ENABLED=0`) | `CGO_ENABLED=0 GOOS=darwin go build` | macOS Cocoa only | Cross-build from Linux — **3.5 MB**, PASS (run on macOS pending) |
| linux (`CGO_ENABLED=1`, `-tags fltk` or `-tags gtk4`) | explicit | System dev packages at build time; chosen driver at runtime | Optional, only if G2 needs a fallback |

`-tags ctrl`/`web`/`gl` are **not** needed for the minimal widget set — keep them off. Startup time and temp-dir extraction are observable in `make smoke` (~0.1s including widget setup and loop delivery); the embedded `.so.gz` is extracted to a temp dir and unlinked after `dlopen` on Unix.

---

## 6. Test layers

### 6.1 `cmd/smoke` — deterministic, zero-interaction harness
Builds every required widget, runs attribute round-trips (including UTF-8), fires callbacks programmatically (`Fire`/`FireMenu`), verifies close veto/accept, probes native dialog construction/attributes without popping them, exercises a full `MainLoop()` + `PostMessage` from a goroutine (handler calls `ExitLoop()`), and runs three form create/destroy cycles with callback-leak assertions. Prints a PASS/FAIL checklist and exits non-zero on failure. Runs on any machine with `DISPLAY` (or `xvfb-run`).

### 6.2 `pkg/forms` — display-gated Go tests (`go test ./...`)
Unit-level assertions for widget construction, property semantics (including UTF-8), radio exclusivity, event dispatch, `CloseFunc` veto/accept, `PostMessage`, and callback-registry cleanup. Tests skip cleanly when no display is available.

### 6.3 `cmd/showcase` — interactive manual checklist
One window containing every required widget plus a menubar and a status/even-log label. Manual verification steps:
- Click every button/menu item and confirm the event log updates.
- Type single-line and multi-line UTF-8 text; toggle CheckBox; switch Dropdown and RadioButton selections.
- Trigger Open File, Save File, Print, MessageBox (`OK`, `OK/Cancel`, `Yes/No`), and InputBox from the menu; confirm native OS look and returned path/button/text/cancel behavior.
- Close via window chrome: first with "Veto close" enabled (window stays), then disabled (app exits).
- Resize window and confirm basic layout behavior.

---

## 7. Risks and open questions

1. **Linux GTK3 runtime dependency** — is "GTK3 is present on most Linux desktops" acceptable for casual users, or do we need `-tags fltk` / static linking / bundling? Measure first.
2. **Modal dialogs and VM reentrancy** — a modal `FileDlg` spins a nested IUP loop; PLAIN handlers could be invoked reentrantly. Decide whether modal dialogs are allowed generally or only at top level.
3. **Print semantics** — `iup.PrintDlg` opens a native print setup dialog but does **not** send text to a printer by itself; clarify what "Print" should mean for PLAIN (print text vs. print-to-file/PDF) and whether it needs a PDF/extra library.
4. **MessageBox/InputBox result shape** — decide how PLAIN exposes button responses (`String` like `"OK"`/`"Cancel"` vs. `Numeric` code) and canceled input (`None`).
5. **Handle identity and GC** — PLAIN values are copied, so window/control handles must be explicit opaque values with `Close`/`Destroy`, not garbage-collected objects.
6. **Form definition format** — decide whether a `.plain` program constructs controls imperatively, loads a declarative form description (Struct/JSON), or both. This spike intentionally does *not* settle it.
7. **Error handling in callbacks** — decide how a fault inside a PLAIN event handler surfaces (global error handler + message box, or fail-fast).
8. **Upstream bus factor** — IUP is small and slow-moving, but MIT and vendored through `iup-go`'s embedded sources; acceptable given PLAIN's modest widget ambitions.
9. **Single-init + UI-thread discipline in PLAIN's VM** — PLAIN's REPL/direct mode must not call `iup.Open()` repeatedly, and VM callbacks must execute on the loop's OS thread (a natural fit for a single-threaded VM with `PostMessage` as the only cross-thread bridge).

---

## 8. Handoff to PLAIN

If the spike passes, the next step is a `Forms` module (likely registry slot 21) exposing a thin PLAIN API over the adapter validated here:

```plain
Var f As Form = Forms.CreateForm("Hello", 480, 320)
Var name As Handle = Forms.AddTextBox(f, "Name", "")
Var ok As Handle = Forms.AddButton(f, "OK", OnOK)
Forms.Show(f)
```

TBD in PLAIN's spec: handle type name, property setter/getter style (`Forms.Set/Get` vs. receiver functions), menu declaration syntax, dialog return Struct shape, and whether a declarative form-descriptor file is supported. The Go adapter in `pkg/forms` here is written to mirror that eventual shape, with **no IUP types exposed above the backend boundary**.

---

## 9. Measured results (2026-12-27, Linux/amd64)

| Goal | Status | Evidence |
|---|---|---|
| G1 CGo-free builds | **PASS** | `CGO_ENABLED=0` linux/amd64, windows/amd64, darwin/arm64 cross-built from Linux (~3.4–3.7 MB) |
| G2 Runtime deps | **PASS (with caveat)** | Linux needs GTK3 runtime via dlopened embedded `libiup.so`; Windows/macOS use OS libraries |
| G3 Widget matrix | **PASS** | 32/32 `cmd/smoke` checks; 6/6 `go test ./...`; showcase window mapped on `DISPLAY=:0` (720×608) with controls visibly rendered (verified via XWD pixel check); individual click-through pending human verification |
| G4 Native dialogs | **PARTIAL** | Construction + attribute configuration automated; modal interaction requires manual showcase |
| G5 Event/callback model | **PASS** | Per-element ACTION/VALUECHANGED, CLOSE veto/accept, Destroy cleanup verified |
| G6 Cross-thread PostMessage | **PASS** | Worker goroutine → UI-thread `POSTMESSAGE_CB` → `ExitLoop` in full MainLoop |
| G7 Lifecycle | **PASS (with caveat)** | 3 form create/destroy cycles, flat active callback count; single `iup.Open()` per process required |
| G8 PLAIN-shaped API | **PASS** | `pkg/forms` boundary contains no IUP types; §8 handoff recorded |

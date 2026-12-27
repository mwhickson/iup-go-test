package forms

import (
	"fmt"
	"os"
	"testing"
	"time"
)

// IUP/GTK is single-init per process: calling iup.Open() again after Close()
// aborts in GLib ("g_log_set_writer_func() called multiple times"). All
// display tests therefore share one App opened in TestMain.
var sharedApp *App

func TestMain(m *testing.M) {
	app := New(nil)
	if err := app.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "display unavailable, skipping GUI tests: %v\n", err)
		code := m.Run()
		os.Exit(code)
	}
	sharedApp = app
	code := m.Run()
	app.Close()
	os.Exit(code)
}

// withApp skips display-dependent tests when no X/Wayland display is available.
func withApp(t *testing.T) *App {
	t.Helper()
	if sharedApp == nil {
		t.Skip("no display available")
	}
	return sharedApp
}

func TestWidgetMatrixAndProperties(t *testing.T) {
	app := withApp(t)
	form, err := app.CreateForm("Test", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Destroy(form)

	label, err := app.CreateControl(form, ControlSpec{Kind: Label, Title: "Héllo, 世界"})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := app.Get(label, "TITLE"); got != "Héllo, 世界" {
		t.Fatalf("label TITLE = %q", got)
	}

	text, err := app.CreateControl(form, ControlSpec{Kind: TextBox, Value: "abc"})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Set(text, "VALUE", "def\n增益"); err != nil {
		t.Fatal(err)
	}
	if got, _ := app.Get(text, "VALUE"); got != "def\n增益" {
		t.Fatalf("text VALUE = %q", got)
	}

	drop, err := app.CreateControl(form, ControlSpec{Kind: Dropdown, Items: []string{"One", "Two"}, Value: "2"})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := app.Get(drop, "2"); got != "Two" {
		t.Fatalf("dropdown item 2 = %q", got)
	}

	r1, err := app.CreateControl(form, ControlSpec{Kind: RadioButton, Title: "A", Group: "g", Checked: true})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := app.CreateControl(form, ControlSpec{Kind: RadioButton, Title: "B", Group: "g"})
	if err != nil {
		t.Fatal(err)
	}
	v1, _ := app.Get(r1, "VALUE")
	v2, _ := app.Get(r2, "VALUE")
	if v1 != "YES" || v2 != "NO" {
		t.Fatalf("radio values = %q/%q, want YES/NO", v1, v2)
	}
}

func TestEventDispatchAndCloseVeto(t *testing.T) {
	app := withApp(t)
	form, err := app.CreateForm("Test", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Destroy(form)

	btn, err := app.CreateControl(form, ControlSpec{Kind: Button, Title: "Go"})
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	if err := app.On(btn, "ACTION", func(e Event) Action { got = e.Name; return Continue }); err != nil {
		t.Fatal(err)
	}
	if act, err := app.Fire(btn, "ACTION", ""); err != nil || act != Continue || got != "ACTION" {
		t.Fatalf("ACTION dispatch: act=%v err=%v got=%q", act, err, got)
	}

	vetoes := 0
	if err := app.On(form, "CLOSE", func(Event) Action {
		vetoes++
		if vetoes == 1 {
			return Veto
		}
		return Continue
	}); err != nil {
		t.Fatal(err)
	}
	if act, _ := app.Fire(form, "CLOSE", ""); act != Veto {
		t.Fatalf("first CLOSE = %v, want Veto", act)
	}
	if act, _ := app.Fire(form, "CLOSE", ""); act != Continue {
		t.Fatalf("second CLOSE = %v, want Continue", act)
	}
}

func TestPostMessageDeliveredOnUIThread(t *testing.T) {
	app := withApp(t)
	form, err := app.CreateForm("Test", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Destroy(form)

	received := ""
	if err := app.On(form, "POSTMESSAGE", func(e Event) Action {
		received = e.Value
		return Continue
	}); err != nil {
		t.Fatal(err)
	}

	// Step the event loop explicitly instead of MainLoop(): MainLoop() marks
	// whichever goroutine called it as the UI thread, which would invalidate
	// subsequent attribute calls from the test's main goroutine.
	go func() {
		time.Sleep(50 * time.Millisecond)
		app.Post(form, "tick")
	}()
	deadline := time.Now().Add(3 * time.Second)
	for received == "" && time.Now().Before(deadline) {
		app.Step()
		time.Sleep(10 * time.Millisecond)
	}
	if received != "tick" {
		t.Fatalf("received = %q, want tick", received)
	}
}

func TestDialogProbe(t *testing.T) {
	app := withApp(t)
	got, err := app.ProbeDialogs()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("probed %v, want 4 dialogs", got)
	}
}

func TestHandleAndEventValidation(t *testing.T) {
	app := withApp(t)
	form, err := app.CreateForm("Test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Get(Zero, "TITLE"); err == nil {
		t.Fatal("expected error for zero handle")
	}
	if err := app.On(form, "NO_SUCH_EVENT", func(Event) Action { return Continue }); err == nil {
		t.Fatal("expected error for unknown event")
	}
	if _, err := app.CreateControl(form, ControlSpec{Kind: Kind("Unknown")}); err == nil {
		t.Fatal("expected error for unknown control kind")
	}
	app.Destroy(form)
	if _, err := app.Get(form, "TITLE"); err == nil {
		t.Fatal("expected error for destroyed handle")
	}
	if app.Backend().ActiveCallbacks() != 0 {
		t.Fatalf("active callbacks = %d, want 0", app.Backend().ActiveCallbacks())
	}
}

func TestMapButtonResponse(t *testing.T) {
	cases := []struct {
		buttons  MessageBoxButtons
		response int
		want     MessageBoxResponse
		wantErr  bool
	}{
		{OK, 1, ResponseOK, false},
		{OKCancel, 1, ResponseOK, false},
		{OKCancel, 2, ResponseCancel, false},
		{YesNo, 1, ResponseYes, false},
		{YesNo, 2, ResponseNo, false},
		{YesNoCancel, 3, ResponseCancel, false},
		{YesNo, 9, "", true},
		{MessageBoxButtons("BAD"), 1, "", true},
	}
	for _, tc := range cases {
		got, err := mapButtonResponse(tc.buttons, tc.response)
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("mapButtonResponse(%s, %d) = %q, %v; want %q, err=%v", tc.buttons, tc.response, got, err, tc.want, tc.wantErr)
		}
	}
}

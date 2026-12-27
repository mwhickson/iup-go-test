// Command smoke is a deterministic, zero-interaction harness for the iup-go
// groundwork spike. It prints a PASS/FAIL checklist and exits non-zero on any
// failure. Requires a usable DISPLAY (X11) or xvfb-run.
package main

import (
	"fmt"
	"os"
	"time"

	"iup-go-test/pkg/forms"
)

var (
	passed int
	failed int
)

func check(name string, ok bool, detail string) {
	if ok {
		passed++
		fmt.Printf("PASS  %s\n", name)
		return
	}
	failed++
	fmt.Printf("FAIL  %s: %s\n", name, detail)
}

func main() {
	app := forms.New(nil)
	if err := app.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "init failed: %v\n", err)
		os.Exit(1)
	}
	defer app.Close()

	menuFired := false
	menu := []forms.MenuItem{
		{
			Title: "File",
			Children: []forms.MenuItem{
				{Title: "Open...", Action: func() { menuFired = true }},
				{Title: "Save...", Action: func() { menuFired = true }},
				{Title: "-"},
				{Title: "Print...", Action: func() { menuFired = true }},
			},
		},
		{Title: "Help", Children: []forms.MenuItem{
			{Title: "About", Action: func() { menuFired = true }},
		}},
	}

	form, err := app.CreateForm("iup-go smoke", menu)
	check("Form created", err == nil, fmt.Sprint(err))
	if err != nil {
		os.Exit(1)
	}
	defer app.Destroy(form)
	check("Form TITLE round-trip", mustSetGet(app, form, "TITLE", "iup-go  Smoke ✓"), "title mismatch")

	label, err := app.CreateControl(form, forms.ControlSpec{Kind: forms.Label, Title: "Name:"})
	check("Label created", err == nil, fmt.Sprint(err))
	if err == nil {
		check("Label UTF-8 round-trip", mustSetGet(app, label, "TITLE", "Héllo, 世界"), "label mismatch")
	}

	single, err := app.CreateControl(form, forms.ControlSpec{Kind: forms.TextBox, Title: "", Value: "initial"})
	check("TextBox (single-line) created", err == nil, fmt.Sprint(err))
	if err == nil {
		check("TextBox VALUE round-trip", mustSetGet(app, single, "VALUE", "editable ✓"), "value mismatch")
	}

	multi, err := app.CreateControl(form, forms.ControlSpec{Kind: forms.TextBox, Multiline: true, Value: "line 1\nline 2"})
	check("TextBox (multi-line) created", err == nil, fmt.Sprint(err))
	if err == nil {
		v, _ := app.Get(multi, "VALUE")
		check("TextBox multi-line VALUE", v == "line 1\nline 2", fmt.Sprintf("got %q", v))
	}

	button, err := app.CreateControl(form, forms.ControlSpec{Kind: forms.Button, Title: "Click me"})
	check("Button created", err == nil, fmt.Sprint(err))
	if err == nil {
		check("Button TITLE round-trip", mustSetGet(app, button, "TITLE", "GO ✓"), "title mismatch")
	}

	dropdown, err := app.CreateControl(form, forms.ControlSpec{
		Kind:  forms.Dropdown,
		Items: []string{"Alpha", "Beta", "Gamma"},
		Value: "2",
	})
	check("Dropdown created", err == nil, fmt.Sprint(err))
	if err == nil {
		v, _ := app.Get(dropdown, "VALUE")
		check("Dropdown selection round-trip", v == "2", fmt.Sprintf("got %q", v))
		item, _ := app.Get(dropdown, "2")
		check("Dropdown item 2", item == "Beta", fmt.Sprintf("got %q", item))
	}

	radio1, err := app.CreateControl(form, forms.ControlSpec{
		Kind: forms.RadioButton, Title: "First", Group: "choice", Checked: true,
	})
	check("RadioButton 1 created", err == nil, fmt.Sprint(err))
	radio2, err := app.CreateControl(form, forms.ControlSpec{
		Kind: forms.RadioButton, Title: "Second", Group: "choice", Checked: false,
	})
	check("RadioButton 2 created", err == nil, fmt.Sprint(err))
	if err == nil {
		v1, _ := app.Get(radio1, "VALUE")
		v2, _ := app.Get(radio2, "VALUE")
		check("RadioButton initial exclusivity", v1 == "YES" && v2 == "NO", fmt.Sprintf("got %q/%q", v1, v2))
	}

	checkbox, err := app.CreateControl(form, forms.ControlSpec{Kind: forms.CheckBox, Title: "Enabled", Checked: true})
	check("CheckBox created", err == nil, fmt.Sprint(err))
	if err == nil {
		check("CheckBox VALUE round-trip", mustSetGet(app, checkbox, "VALUE", "NO"), "value mismatch")
	}

	// Event dispatch at callback level (native user-triggered events: showcase).
	var events []string
	_ = app.On(button, "ACTION", func(e forms.Event) forms.Action {
		events = append(events, "button:"+e.Name)
		return forms.Continue
	})
	_ = app.On(single, "ACTION", func(e forms.Event) forms.Action {
		events = append(events, "text:"+e.Value)
		return forms.Continue
	})
	_ = app.On(dropdown, "ACTION", func(e forms.Event) forms.Action {
		events = append(events, "dropdown:"+e.Value)
		return forms.Continue
	})
	_ = app.On(checkbox, "ACTION", func(e forms.Event) forms.Action {
		events = append(events, "checkbox:"+e.Value)
		return forms.Continue
	})
	_ = app.On(radio2, "ACTION", func(e forms.Event) forms.Action {
		events = append(events, "radio:"+e.Value)
		return forms.Continue
	})
	_ = app.On(single, "VALUECHANGED", func(e forms.Event) forms.Action {
		events = append(events, "valuechanged:"+e.Value)
		return forms.Continue
	})

	act, err := app.Fire(button, "ACTION", "")
	check("Button ACTION dispatch", err == nil && act == forms.Continue && len(events) == 1, fmt.Sprintf("err=%v act=%v events=%v", err, act, events))
	act, _ = app.Fire(single, "ACTION", "typed")
	check("TextBox ACTION dispatch", act == forms.Continue && events[len(events)-1] == "text:typed", "event mismatch")
	act, _ = app.Fire(dropdown, "ACTION", "Gamma")
	check("Dropdown ACTION dispatch", act == forms.Continue && events[len(events)-1] == "dropdown:Gamma", "event mismatch")
	act, _ = app.Fire(checkbox, "ACTION", "YES")
	check("CheckBox ACTION dispatch", act == forms.Continue && events[len(events)-1] == "checkbox:YES", "event mismatch")
	act, _ = app.Fire(radio2, "ACTION", "YES")
	check("RadioButton ACTION dispatch", act == forms.Continue && events[len(events)-1] == "radio:YES", "event mismatch")
	act, _ = app.Fire(single, "VALUECHANGED", "abc")
	check("TextBox VALUECHANGED dispatch", act == forms.Continue && events[len(events)-1] == "valuechanged:abc", "event mismatch")

	// Menu actions are plain Go funcs built into IUP MenuItems; invoke via the
	// harness hook (native menu clicks are checked in cmd/showcase).
	check("Menu tree constructed", menu != nil && len(menu) == 2, "unexpected menu")
	check("MenuItem ACTION (Open...)", app.FireMenu("Open...") && menuFired, "menu action did not fire")

	// Close veto and accept.
	vetoes := 0
	_ = app.On(form, "CLOSE", func(e forms.Event) forms.Action {
		vetoes++
		if vetoes == 1 {
			return forms.Veto
		}
		return forms.Continue
	})
	act, _ = app.Fire(form, "CLOSE", "")
	check("CLOSE veto", act == forms.Veto, fmt.Sprintf("got %v", act))
	act, _ = app.Fire(form, "CLOSE", "")
	check("CLOSE accept", act == forms.Continue, fmt.Sprintf("got %v", act))

	// Native dialog construction + attribute round-trip (non-blocking).
	dialogs, err := app.ProbeDialogs()
	check("Native dialogs probe", err == nil && len(dialogs) == 4, fmt.Sprintf("got %v err=%v", dialogs, err))

	// Native -> Go callback trampoline: worker goroutine PostMessage delivered on
	// the UI thread, which stops MainLoop.
	posted := ""
	_ = app.On(form, "POSTMESSAGE", func(e forms.Event) forms.Action {
		posted = e.Value
		app.Stop()
		return forms.Continue
	})

	watchdogDone := make(chan struct{})
	defer close(watchdogDone)
	go func() {
		select {
		case <-time.After(5 * time.Second):
			app.Stop()
		case <-watchdogDone:
		}
	}()
	go func() {
		time.Sleep(100 * time.Millisecond)
		app.Post(form, "worker-ping")
	}()

	_, err = app.Run()
	check("MainLoop + PostMessage from goroutine", err == nil && posted == "worker-ping", fmt.Sprintf("posted=%q err=%v", posted, err))

	// Repeated build/teardown cycles for callback/handle leak checks.
	cbBefore := app.Backend().ActiveCallbacks()
	app.Destroy(form)
	check("Destroy cleans callbacks", app.Backend().ActiveCallbacks() < cbBefore, fmt.Sprintf("before=%d after=%d", cbBefore, app.Backend().ActiveCallbacks()))
	for i := 0; i < 3; i++ {
		f, err := app.CreateForm(fmt.Sprintf("cycle %d", i), nil)
		if err != nil {
			check(fmt.Sprintf("Cycle %d", i), false, fmt.Sprint(err))
			continue
		}
		b, err := app.CreateControl(f, forms.ControlSpec{Kind: forms.Button, Title: "B"})
		if err == nil {
			_ = app.On(b, "ACTION", func(forms.Event) forms.Action { return forms.Continue })
		}
		app.Destroy(f)
	}
	check("ActiveCallbacks flat after cycles", app.Backend().ActiveCallbacks() == 0, fmt.Sprintf("got %d", app.Backend().ActiveCallbacks()))

	fmt.Printf("\n%d passed, %d failed\n", passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func mustSetGet(app *forms.App, h forms.Handle, key, value string) bool {
	if err := app.Set(h, key, value); err != nil {
		return false
	}
	got, err := app.Get(h, key)
	return err == nil && got == value
}

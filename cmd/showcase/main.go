// Command showcase is the manual verification app for the iup-go spike.
// It puts every required widget and native dialog on one form and logs events
// so a human can check native look, responsiveness, and callback behavior.
package main

import (
	"fmt"
	"log"
	"os"

	"iup-go-test/pkg/forms"
)

func main() {
	app := forms.New(nil)
	if err := app.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "forms init: %v\n", err)
		os.Exit(1)
	}
	defer app.Close()

	var (
		status    forms.Handle
		events    int
		vetoClose bool
	)

	logLine := func(format string, args ...any) {
		events++
		msg := fmt.Sprintf("#%d  %s", events, fmt.Sprintf(format, args...))
		if status != 0 {
			_ = app.Set(status, "TITLE", msg)
		}
		fmt.Println(msg)
	}

	menu := []forms.MenuItem{
		{
			Title: "File",
			Children: []forms.MenuItem{
				{Title: "Open File...", Action: func() {
					res, err := app.OpenFile()
					if err != nil {
						logLine("OpenFile error: %v", err)
						return
					}
					logLine("OpenFile: accepted=%v path=%q", res.Accepted, res.Path)
				}},
				{Title: "Save File...", Action: func() {
					res, err := app.SaveFile("untitled.txt")
					if err != nil {
						logLine("SaveFile error: %v", err)
						return
					}
					logLine("SaveFile: accepted=%v path=%q", res.Accepted, res.Path)
				}},
				{Title: "-"},
				{Title: "Print...", Action: func() {
					if err := app.Print("PLAIN iup-go print probe"); err != nil {
						logLine("Print error: %v", err)
					} else {
						logLine("Print dialog closed")
					}
				}},
				{Title: "-"},
				{Title: "Exit", Action: func() { app.Stop() }},
			},
		},
		{
			Title: "Dialogs",
			Children: []forms.MenuItem{
				{Title: "Message (OK)", Action: func() {
					app.Message("Message", "Plain native message box.")
					logLine("Message dismissed")
				}},
				{Title: "MessageBox (OK / Cancel)", Action: func() {
					r, err := app.MessageBox("Confirm", "Proceed with action?", forms.OKCancel, forms.IconQuestion)
					logLine("MessageBox OKCancel -> %v (err=%v)", r, err)
				}},
				{Title: "MessageBox (Yes / No)", Action: func() {
					r, err := app.MessageBox("Question", "Save changes?", forms.YesNo, forms.IconWarning)
					logLine("MessageBox YesNo -> %v (err=%v)", r, err)
				}},
				{Title: "InputBox", Action: func() {
					r, err := app.InputBox("Input", "Enter a value:", "default", 128)
					logLine("InputBox -> accepted=%v text=%q err=%v", r.Accepted, r.Text, err)
				}},
			},
		},
		{Title: "Help", Children: []forms.MenuItem{
			{Title: "About", Action: func() { logLine("iup-go groundwork showcase") }},
		}},
	}

	form, err := app.CreateForm("iup-go Showcase — PLAIN groundwork", menu)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Destroy(form)

	_, _ = app.CreateControl(form, forms.ControlSpec{Kind: forms.Label, Title: "Event log:"})
	status, _ = app.CreateControl(form, forms.ControlSpec{Kind: forms.Label, Title: "Interact with the controls below."})

	_, _ = app.CreateControl(form, forms.ControlSpec{Kind: forms.Label, Title: "Single-line TextBox:"})
	single, _ := app.CreateControl(form, forms.ControlSpec{Kind: forms.TextBox, Value: "Type here (UTF-8 ok: héllo, 世界)"})
	_ = app.On(single, "ACTION", func(e forms.Event) forms.Action {
		logLine("TextBox ACTION: %q", e.Value)
		return forms.Continue
	})
	_ = app.On(single, "VALUECHANGED", func(e forms.Event) forms.Action {
		logLine("TextBox VALUECHANGED: %q", e.Value)
		return forms.Continue
	})

	_, _ = app.CreateControl(form, forms.ControlSpec{Kind: forms.Label, Title: "Multi-line TextBox:"})
	multi, _ := app.CreateControl(form, forms.ControlSpec{Kind: forms.TextBox, Multiline: true, Value: "Line 1\nLine 2"})
	_ = app.On(multi, "ACTION", func(e forms.Event) forms.Action {
		logLine("MultiLine ACTION")
		return forms.Continue
	})

	button, _ := app.CreateControl(form, forms.ControlSpec{Kind: forms.Button, Title: "Click Me"})
	_ = app.On(button, "ACTION", func(e forms.Event) forms.Action {
		logLine("Button ACTION")
		return forms.Continue
	})

	_, _ = app.CreateControl(form, forms.ControlSpec{Kind: forms.Label, Title: "Dropdown:"})
	dropdown, _ := app.CreateControl(form, forms.ControlSpec{
		Kind: forms.Dropdown, Items: []string{"Alpha", "Beta", "Gamma"}, Value: "1",
	})
	_ = app.On(dropdown, "ACTION", func(e forms.Event) forms.Action {
		logLine("Dropdown ACTION: %q", e.Value)
		return forms.Continue
	})

	_, _ = app.CreateControl(form, forms.ControlSpec{Kind: forms.Label, Title: "RadioButton group:"})
	radio1, _ := app.CreateControl(form, forms.ControlSpec{Kind: forms.RadioButton, Title: "Option A", Group: "opt", Checked: true})
	radio2, _ := app.CreateControl(form, forms.ControlSpec{Kind: forms.RadioButton, Title: "Option B", Group: "opt"})
	_ = app.On(radio1, "ACTION", func(e forms.Event) forms.Action {
		logLine("Radio A -> %q", e.Value)
		return forms.Continue
	})
	_ = app.On(radio2, "ACTION", func(e forms.Event) forms.Action {
		logLine("Radio B -> %q", e.Value)
		return forms.Continue
	})

	check, _ := app.CreateControl(form, forms.ControlSpec{Kind: forms.CheckBox, Title: "Veto window close (CLOSE_CB)", Checked: false})
	_ = app.On(check, "ACTION", func(e forms.Event) forms.Action {
		vetoClose = e.Value == "YES"
		logLine("Veto close = %v", vetoClose)
		return forms.Continue
	})

	_ = app.On(form, "CLOSE", func(e forms.Event) forms.Action {
		if vetoClose {
			logLine("CLOSE vetoed")
			return forms.Veto
		}
		logLine("CLOSE accepted")
		return forms.Continue
	})

	// Demonstrate safe UI update from a worker goroutine via PostMessage.
	_ = app.On(form, "POSTMESSAGE", func(e forms.Event) forms.Action {
		logLine("POSTMESSAGE from worker: %q", e.Value)
		return forms.Continue
	})

	if err := app.Show(form); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Showcase ready. Use the File and Dialogs menus to test native dialogs.")
	_, _ = app.Run()
	fmt.Println("Showcase exited cleanly.")
}

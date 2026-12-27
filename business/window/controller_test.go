package window

import (
	"slices"
	"sync"
	"testing"
)

type fakeWindow struct {
	visible, minimised bool
	calls              []string
}

func (w *fakeWindow) State() (bool, bool) { return w.visible, w.minimised }
func (w *fakeWindow) Show() {
	w.visible = true
	w.calls = append(w.calls, "show")
}
func (w *fakeWindow) Hide() {
	w.visible = false
	w.calls = append(w.calls, "hide")
}
func (w *fakeWindow) UnMinimise() {
	w.minimised = false
	w.calls = append(w.calls, "restore")
}
func (w *fakeWindow) Focus() { w.calls = append(w.calls, "focus") }

func TestWindowActions(t *testing.T) {
	for _, tt := range []struct {
		name               string
		action             Action
		visible, minimised bool
		want               []string
	}{
		{"show hidden", Show, false, false, []string{"show", "focus"}},
		{"show visible", Show, true, false, []string{"focus"}},
		{"show minimised", Show, true, true, []string{"restore", "focus"}},
		{"hide hidden", Hide, false, false, nil},
		{"hide visible", Hide, true, false, []string{"hide"}},
		{"hide minimised", Hide, true, true, []string{"hide"}},
		{"hide invisible minimised", Hide, false, true, []string{"hide"}},
		{"toggle hidden", Toggle, false, false, []string{"show", "focus"}},
		{"toggle visible", Toggle, true, false, []string{"hide"}},
		{"toggle minimised", Toggle, true, true, []string{"restore", "focus"}},
		{"toggle invisible minimised", Toggle, false, true, []string{"show", "restore", "focus"}},
		{"missing action", "", false, false, nil},
		{"unknown action", "quit", true, false, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := &fakeWindow{visible: tt.visible, minimised: tt.minimised}
			c := New(func(fn func()) { fn() })
			c.Attach(w)
			c.Dispatch(tt.action)
			if !slices.Equal(w.calls, tt.want) {
				t.Fatalf("got %v, want %v", w.calls, tt.want)
			}
		})
	}
}

func TestCommandsDuringStartup(t *testing.T) {
	for _, tt := range []struct {
		name    string
		visible bool
		want    []string
	}{
		{"visible", true, []string{"hide", "show", "focus", "hide"}},
		{"hidden", false, []string{"show", "focus", "focus", "hide"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var tasks []func()
			c := New(func(fn func()) { tasks = append(tasks, fn) })
			c.Toggle()
			c.Dispatch("invalid")
			c.Show()
			if len(tasks) != 0 {
				t.Fatal("scheduled work before window was ready")
			}
			w := &fakeWindow{visible: tt.visible}
			c.Attach(w)
			c.Hide()
			c.Attach(w)
			if len(tasks) != 1 || len(w.calls) != 0 {
				t.Fatal("expected a single pending main-thread callback")
			}
			tasks[0]()
			if !slices.Equal(w.calls, tt.want) {
				t.Fatalf("got %v, want %v", w.calls, tt.want)
			}
		})
	}
}

func TestConcurrentAttach(t *testing.T) {
	const count = 100
	tasks := make(chan func(), count)
	c := New(func(fn func()) { tasks <- fn })
	w := &fakeWindow{visible: true}
	var wg sync.WaitGroup
	wg.Go(func() { c.Attach(w) })
	for range count {
		wg.Go(c.Show)
	}
	wg.Wait()
	close(tasks)
	for fn := range tasks {
		fn()
	}
	if len(w.calls) != count {
		t.Fatalf("received %d of %d commands", len(w.calls), count)
	}
}

// Package window controls the main window from the tray and subsequent launches.
package window

import "sync"

type Action string

const (
	Show   Action = "show"
	Hide   Action = "hide"
	Toggle Action = "toggle"
)

type Window interface {
	State() (visible, minimised bool)
	Show()
	Hide()
	UnMinimise()
	Focus()
}

type Controller struct {
	mu        sync.Mutex
	pending   []Action
	runOnMain func(func())
	window    Window
}

func New(runOnMain func(func())) *Controller {
	return &Controller{runOnMain: runOnMain}
}

// Attach releases commands queued since application.New, including for a hidden window.
func (c *Controller) Attach(w Window) {
	c.mu.Lock()
	if c.window != nil {
		c.mu.Unlock()
		return
	}
	c.window = w
	waiting := len(c.pending) > 0
	c.mu.Unlock()
	if waiting {
		c.runOnMain(c.drain)
	}
}

// Dispatch schedules one main-thread drain for each batch, preserving arrival order.
func (c *Controller) Dispatch(action Action) {
	switch action {
	case Show, Hide, Toggle:
	default:
		return
	}
	c.mu.Lock()
	c.pending = append(c.pending, action)
	schedule := c.window != nil && len(c.pending) == 1
	c.mu.Unlock()
	if schedule {
		c.runOnMain(c.drain)
	}
}

func (c *Controller) Show()   { c.Dispatch(Show) }
func (c *Controller) Hide()   { c.Dispatch(Hide) }
func (c *Controller) Toggle() { c.Dispatch(Toggle) }

func (c *Controller) drain() {
	c.mu.Lock()
	actions := c.pending
	c.pending = nil
	w := c.window
	c.mu.Unlock()

	for _, action := range actions {
		apply(w, action)
	}
}

func apply(w Window, action Action) {
	visible, minimised := w.State()
	if action == Hide || (action == Toggle && visible && !minimised) {
		if visible || minimised {
			w.Hide()
		}
		return
	}
	if !visible {
		w.Show()
	}
	if minimised {
		w.UnMinimise()
	}
	w.Focus()
}

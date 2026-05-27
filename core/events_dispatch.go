package core

// EventChange is dispatched when an input's value changes after a key event
// has been processed against its binding.
const EventChange EventType = "change"

// Stopper is an optional interface that Targets can implement to report
// whether event propagation should stop after handling an event.
// This is necessary because Target.HandleEvent receives Event by value,
// so the internal stopped flag cannot be communicated back through the
// Event struct alone.
type Stopper interface {
	PropagationStopped() bool
}

// Preventer is an optional interface that Targets can implement to report
// whether the default platform action should be suppressed.
// Analogous to Stopper, this works around Event being passed by value.
type Preventer interface {
	DefaultPrevented() bool
}

// Dispatcher routes events through the target tree. It manages parent-child
// relationships for bubbling, provides a pre-dispatch hook for input binding
// updates, and supports a default handler for built-in key processing.
type Dispatcher struct {
	parents map[Target]Target

	// onKey is called before key events are dispatched to the focused target.
	// It provides an integration point for updating input bindings before
	// dispatching EventChange to the focused target.
	onKey func(evt Event, focused Target)

	// defaultHandler is a target that receives key events only when
	// PreventDefault was not called on the focused target. This enables
	// built-in key processing (e.g., tab navigation, submit on enter).
	defaultHandler Target
}

// NewDispatcher creates a Dispatcher with no parent relationships.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		parents: make(map[Target]Target),
	}
}

// SetParent records child's parent for event bubbling. Nil arguments are
// silently ignored. A child can have at most one parent.
func (d *Dispatcher) SetParent(child, parent Target) {
	if child == nil || parent == nil {
		return
	}
	d.parents[child] = parent
}

// Parent returns the parent of the given target, or nil if no parent is set.
func (d *Dispatcher) Parent(child Target) Target {
	return d.parents[child]
}

// OnKey registers a callback invoked before a key event is dispatched to the
// focused target. This is used to update input bindings (via ApplyEvent) and
// to dispatch EventChange to the focused target when the binding changed.
func (d *Dispatcher) OnKey(fn func(evt Event, focused Target)) {
	d.onKey = fn
}

// SetDefaultHandler sets the target that receives key events for built-in
// processing. It is only invoked when the focused target did not call
// PreventDefault (checked via the Preventer interface).
func (d *Dispatcher) SetDefaultHandler(t Target) {
	d.defaultHandler = t
}

// DispatchClick dispatches a click event starting at the hit target and
// bubbling up through parent targets. Bubbling stops when a target
// implements Stopper and PropagationStopped returns true after the event
// is handled. If hit is nil, this is a no-op.
func (d *Dispatcher) DispatchClick(evt Event, hit *HitResult) {
	if hit == nil {
		return
	}
	evt.Target = hit.Target
	d.bubble(evt, hit.Target)
}

// DispatchScroll dispatches a scroll event from the given start target,
// bubbling up through parent targets. Bubbling stops when a target
// implements Stopper and PropagationStopped returns true. If start is
// nil, this is a no-op.
func (d *Dispatcher) DispatchScroll(evt Event, start Target) {
	if start == nil {
		return
	}
	evt.Target = start
	d.bubble(evt, start)
}

// DispatchKey dispatches a key event to the focused target.
//
// If an onKey callback is registered, it is called first so that input
// bindings can apply the event and emit EventChange before the key event
// reaches the focused target.
//
// After the focused target handles the event, the dispatcher checks whether
// the target implements Preventer and DefaultPrevented returns true. If not
// prevented and a defaultHandler is set, the event is also sent to the
// default handler for built-in key processing.
//
// If focused is nil, this is a no-op.
func (d *Dispatcher) DispatchKey(evt Event, focused Target) {
	if focused == nil {
		return
	}

	// Pre-dispatch hook for input binding updates.
	if d.onKey != nil {
		d.onKey(evt, focused)
	}

	// Dispatch to the focused target.
	evt.Target = focused
	focused.HandleEvent(evt)

	// Built-in key processing: only when not prevented.
	prevented := false
	if p, ok := focused.(Preventer); ok {
		prevented = p.DefaultPrevented()
	}
	if !prevented && d.defaultHandler != nil {
		d.defaultHandler.HandleEvent(evt)
	}
}

// bubble walks from start up through parents, calling HandleEvent on each.
// It stops when a target implements Stopper and PropagationStopped returns
// true, or when no more parents exist.
func (d *Dispatcher) bubble(evt Event, start Target) {
	for t := start; t != nil; t = d.parents[t] {
		t.HandleEvent(evt)
		if s, ok := t.(Stopper); ok && s.PropagationStopped() {
			break
		}
	}
}

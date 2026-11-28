package flux

// ActionInvalidate requests a redraw without applying a component patch. Background
// resource providers can dispatch it without touching UI components off-thread.
const ActionInvalidate = "runtime/invalidate"

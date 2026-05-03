I need help improving the **workspace indicator component** in my status bar (e.g. Waybar, Polybar, or similar) for a **multi-monitor setup**.

### Desired Behavior:

- Each monitor’s bar should **only show the workspaces that actually exist/belong to that specific monitor** (per-monitor workspaces).
- The bar on the **currently focused (active) monitor** should clearly indicate its local state.
- Workspaces on **inactive monitors** should be visually de-emphasized.

### Specific Visual States (in priority order):

1. **Active Monitor + Active Workspace** (currently focused)
   - Background: #007BFF (Electric Blue)
   - Text/Foreground: #FFFFFF (White)
   - Style: Bright, prominent, high contrast — this should immediately draw the eye.

2. **Active Monitor + Inactive Workspaces** (other workspaces on the focused monitor)
   - Background: #343A40 (Dark Slate)
   - Text/Foreground: #ADB5BD (Light Gray)
   - Style: Clearly visible and distinguishable, but secondary to the active one.

3. **Inactive Monitors** (all workspaces on non-focused monitors)
   - Background: #212529 (Dark Gray)
   - Text/Foreground: #495057 (Dim Gray)
   - Style: Dimmed / muted to reduce distraction and indicate they are not on the current monitor.

4. **Urgent / Urgent Workspace** (e.g. window demanding attention)
   - Background: #FF4757 (Soft Red)
   - Text/Foreground: #FFFFFF (White)
   - Style: Should always stand out, even on inactive monitors.

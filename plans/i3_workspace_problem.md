I need help improve the workspace component for that bar

I have multiple monitors and I want the workspace component to behave as follows:

- Each monitor should only display the workspaces that actually exist on that specific monitor.
- The currently focused workspace on the active monitor should have a distinct bright/light color.
- Workspaces that exist on the currently focused monitor but are not active should have a different visible color (but still clearly visible).
- Workspaces that belong to other monitors (inactive monitors) should appear in gray / dimmed color.

State,Background,Text,Description
Active Monitor / Active Workspace,#007BFF,#FFFFFF,Electric Blue (Bright & Distinct)
Active Monitor / Inactive Workspaces,#343A40,#ADB5BD,Dark Slate (Visible but secondary)
Inactive Monitors / All Workspaces,#212529,#495057,Dimmed Gray (Minimal distraction)
Urgent Workspace,#FF4757,#FFFFFF,Soft Red (Always stands out)

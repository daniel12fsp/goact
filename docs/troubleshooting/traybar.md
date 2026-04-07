# Traybar Troubleshooting

Common issues and solutions for the traybar module.

## Error Messages

### "Tray Busy" Error

**Symptom**: Module displays `! Tray Busy` indicator.

**Cause**: Another application owns the system tray selection.

**Solutions**:

1. **Check for existing trays**:
   ```bash
   # Check for running tray applications
   ps aux | grep -E 'tray|bar|panel'
   
   # Check for status bars (i3bar, polybar, etc.)
   pgrep -a i3bar
   pgrep -a polybar
   ```

2. **Stop conflicting applications**:
   ```bash
   # Stop existing status bars
   killall i3bar
   killall polybar
   
   # Or disable tray in your existing bar config
   ```

3. **One tray per display**:
   - X11 allows onlyone system tray per screen
   - Disable tray in i3bar/polybar to use my_bar's tray

### "No Tray"Error

**Symptom**: Module displays `! No Tray` indicator.

**Cause**: No X11 display available.

**Solutions**:

1. **Verify X11 display**:
   ```bash
   echo $DISPLAY
   # Should show something like: :0 or :1
   ```

2. **Check for X11 server**:
   ```bash
   # Xorg
   pgrep Xorg
   
   # Or check X11 socket
   ls -la /tmp/.X11-unix/
   ```

3. **Wayland systems**:
   - Traybar requires X11
   - Use XWayland for X11 applications
   - Wait for Wayland native tray support

### Icons Not Appearing

**Symptom**: Tray is active but icons don't show.

**Possible Causes**:

1. **Applications not XEmbed-compliant**
   
   Check if application supports XEmbed:
   ```bash
   # List tray icons
   xdotool search --class "tray" 2>/dev/null || true
   
   # Check application properties
   xprop | grep -i tray
   ```

2. **Icon size mismatch**
   
   Check applicationicon size:
   ```bash
   # Look for 24x24 icons (default)
   find /usr/share/icons -name "*24.png" | head -5
   ```
   
   Adjust in config:
   ```toml
   [modules.traybar]
   icon_size = 16  # Try smaller sizes
   ```

3. **Application running before bar**
   
   Restart applications after bar starts:
   ```bash
   # Applications must REQUEST_DOCK after bar is ready
   # Restart your tray applications
   ```

### Icon Size Issues

**Symptom**: Icons appear too large/small or distorted.

**Solutions**:

1. **Match icon size to bar height**:
   ```toml
   [bar]
   height = 30
   
   [modules.traybar]
   icon_size = 24  # Should be <= bar height - padding
   ```

2. **High DPI displays**:
   ```toml
   [modules.traybar]
   icon_size = 32
   spacing = 8
   ```

3. **Check actual icon sizes**:
   ```bash
   # Some apps send larger icons
   # Look for app-specific config to reduce icon size
   ```

## Performance Issues

### High CPU Usage

**Causes**:

1. **Too many icons**: Each icon requires event processing
2. **Rapid icon updates**: Applications updating icons frequently
3. **X11 event flood**: Misbehaving application

**Solutions**:

```bash
# Monitor X11 events
xtrace -h

# Check module update frequency
# In config:
[security]
max_update_hz = 30  # Limit updates per second
```

### Memory Leak

**Symptom**: Bar memory usage grows over time.

**Diagnostics**:

```bash
# Monitor memory
watch -n 1 'ps aux | grep my_bar'

# Check for goroutine leaks
curl http://localhost:6060/debug/pprof/goroutine?debug=1
```

**Solutions**:

- Restart bar periodically if leak is confirmed
- Check for properly closingicon windows
- Report issue with reproduction steps

## Display Issues

### Icons Not Rendering

**Check X11 compositing**:

```bash
# Ensure compositing manager is running
pgrep picom  # or compton, etc.

# Test with simple icon
notify-send -i dialog-info "Test" &
```

### Wrong Position

**Symptom**: Icons appear in wrong order or location.

**Cause**: Icon priority/position not yet implemented.

**Workaround**: Icons appear in dock order only.

## Wayland Compatibility

### Current Status

- **Not Supported**: Traybar module uses X11-specific protocols
- **Planned**: Wayland support via status_notifier_item protocol

### Workarounds

1. **Use XWayland**:
   - Run my_bar under XWayland
   - XEmbed apps will work
   - Limited integration with Wayland apps

2. **Alternative trays**:
   - Use Wayland-native tray implementation
   - Connect via DBus status_notifier protocol

### Future Wayland Support

Expected improvements:
- StatusNotifierWatcher service
- DBus menu protocol
- Layer-shell integration
- Per-output trays

## Debugging

### Enable Debug Logging

```bash
# Run bar with debug output
export LOG_LEVEL=debug
my_bar
```

### Check X11 Selections

```bash
# Check system tray selection ownership
xprop -root | grep -i tray

# Or use xlsatoms
xlsatoms | grep SYSTEM_TRAY
```

### Monitor XEmbed Messages

```bash
# Trace XEmbed protocol
xtrace -h :0 2>&1 | grep -i embed
```

### Test Icon Docking

```bash
# Simple test application
# Create a minimal tray icon
python3 << 'EOF'
import gi
gi.require_version('Gtk', '3.0')
from gi.repository import Gtk
Gtk.init([])
status = Gtk.StatusIcon()
status.set_from_icon_name('dialog-info')
status.set_title('Test Icon')
Gtk.main()
EOF
```

## Configuration Issues

### Module Not Loading

**Check config syntax**:

```bash
# Validate TOML
my_bar --validate-config config/default.toml
```

**Check module order**:

```toml
[modules]
order = ["workspace", "space", "datetime", "traybar"]
```

### Icon Spacing Issues

**Adjust spacing**:

```toml
[modules.traybar]
spacing = 2  # Reduce if too much space
# or
spacing = 8  # Increase if icons overlap
```

## Known Issues

### Issue: Icon Loss on Reload

- **Cause**: X11 connection reset during config reload
- **Impact**: Icons disappear until application restart
- **Workaround**: Restart tray applications after reload

### Issue: Selection Race

- **Cause**: Another tray acquires selection simultaneously
- **Impact**: "Tray Busy" shown even if other tray stops
- **Workaround**: Restart my_bar after disabling other tray

### Issue: High Memory on Icon Spam

- **Cause**: Rapid icon add/remove cycles
- **Impact**: Memory grows unbounded
- **Workaround**: Limit number of tray apps

## Getting Help

### Information to Provide

When reporting issues, include:

1. **Bar version**: `my_bar --version`
2. **Display server**: X11 or Wayland
3. **Window manager**: i3, Sway, Hyprland, etc.
4. **CONFIG**: Full `default.toml`
5. **Log output**: Debug level logs
6. **X11 info**: Output of `xprop -root | grep -i tray`

### Reporting Bugs

1. Check existing issues: `https://github.com/anomalyco/opencode/issues`
2. Provide minimal reproduction case
3. Include system information
4. Describe expected vs actual behavior

### Debug Checklist

- [ ] X11 display available ($DISPLAY)
- [ ] No other tray running
- [ ] Applications are XEmbed-compliant
- [ ] Config syntax is valid
- [ ] Icon size <= bar height
- [ ] Debug logs captured
- [ ] X11 selections checked
package app

import (
	"toolkit/components"
	"toolkit/core"
	"toolkit/ferror"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/render"
	"toolkit/ui"
)

const (
	shortEditorKey      = "search-tower:short:editor"
	shortOutputKey      = "search-tower:short:output"
	shortFieldKeyPrefix = "search-tower:short:field:"

	shortFieldHeight      = 40
	shortFieldInputHeight = 32
	shortFieldLabelWidth  = 150
	shortFieldColumnGap   = 10
	shortTitleHeight      = 56
	shortRowGap           = 8
)

// shortFieldPrefill returns the initial editor value for an option: its
// declared default, or empty when there is none (required options render
// empty so the user sees they must fill them).
func shortFieldPrefill(o shortOption) string {
	return optionDefault(o)
}

// openShortEditor transitions the tower to the short parameter editor for
// the selected action. Options come from the cached ShortMode enumerate.
func (t *App) openShortEditor(entry Entry) {
	if t.shortMode == nil {
		return
	}
	opts := t.shortMode.options(entry.ID)

	t.shortAction = entry
	t.shortOptions = opts
	t.shortValues = make(map[string]string, len(opts))
	for _, o := range opts {
		t.shortValues[o.Name] = shortFieldPrefill(o)
	}
	t.focusedOption = 0
	t.shortError = ""
	t.shortOutput = ""
	t.mode = modeShortEditor

	// Clear the search query so the command-mode filter is not carried over.
	t.Input.SetText("")
	t.markDirty()
}

// switchToShortOutput moves to the read-only dry-run output view.
func (t *App) switchToShortOutput(output string) {
	t.shortOutput = output
	t.shortOutputScroll = 0
	t.mode = modeShortOutput
	t.markDirty()
}

// backToShortEditor returns from the output view to the editor.
func (t *App) backToShortEditor() {
	t.mode = modeShortEditor
	t.markDirty()
}

// submitShortForm validates required options then either runs dry-run
// (transitioning to the output view) or runs for real (closing the tower).
func (t *App) submitShortForm() {
	if t.shortMode == nil {
		return
	}
	values := t.collectShortFieldValues()

	if missing := firstMissingRequired(t.shortOptions, values); missing != "" {
		t.shortError = "required option missing: --" + missing
		t.markDirty()
		return
	}

	dryRun := isTruthyBool(values[shortDryRunFlag])
	out, err := t.shortMode.RunShort(t.shortAction.ID, t.shortOptions, values, dryRun)
	if err != nil {
		t.shortError = err.Error()
		t.markDirty()
		return
	}

	if dryRun {
		t.switchToShortOutput(out)
		return
	}
	t.requestClose()
}

// runShortForReal is invoked from the output view's Enter: executes the
// command for real (no dry-run) and closes the tower.
func (t *App) runShortForReal() {
	if t.shortMode == nil {
		t.requestClose()
		return
	}
	values := t.collectShortFieldValues()
	values[shortDryRunFlag] = "false"
	if _, err := t.shortMode.RunShort(t.shortAction.ID, t.shortOptions, values, false); err != nil {
		core.EmitError("searchtower short run", &ferror.FrameError{
			Op:       "run short action",
			Cause:    err,
			Input:    t.shortAction.ID,
			Severity: ferror.SevWarn,
			Source:   sourceName,
		})
	}
	t.requestClose()
}

// collectShortFieldValues reads each option's current InputField text.
func (t *App) collectShortFieldValues() map[string]string {
	values := make(map[string]string, len(t.shortOptions))
	for _, o := range t.shortOptions {
		values[o.Name] = t.shortFieldValue(o)
	}
	return values
}

// shortFieldValue reads the InputField text for an option.
func (t *App) shortFieldValue(o shortOption) string {
	b := input.GetOrCreateBinding(string(shortFieldKey(t.shortAction.ID, o.Name)), input.Props{})
	return b.Text()
}

func shortFieldKey(action, option string) ui.InstanceKey {
	return ui.InstanceKey(shortFieldKeyPrefix + action + ":" + option)
}

// firstMissingRequired returns the name of the first required option that
// has no value, or "" if all required options are filled.
func firstMissingRequired(opts []shortOption, values map[string]string) string {
	for _, o := range opts {
		if o.Name == shortDryRunFlag {
			continue
		}
		if !o.Required {
			continue
		}
		if v, ok := values[o.Name]; !ok || v == "" {
			return o.Name
		}
	}
	return ""
}

// renderShortEditor returns the parameter editor UI (no search input bar).
func (t *App) renderShortEditor(vp flex.Rect) *ui.Node {
	title := t.shortAction.ID

	titleNode := ui.Row([]ui.Option{
		ui.ItemHeight(shortTitleHeight),
		ui.WithStyle(listContainer),
		ui.AlignItems(flex.AlignItemsCenter),
	},
		ui.Text(title, ui.WithStyle(ui.NewStyle(
			ui.Foreground(accent),
			ui.FontSize(14),
		))),
	)

	bodyHeight := vp.Height - shortTitleHeight
	if bodyHeight < 0 {
		bodyHeight = 0
	}

	children := make([]ui.NodeChild, 0, len(t.shortOptions)*2+2)
	for i, o := range t.shortOptions {
		children = append(children, t.renderShortField(i, o), ui.Spacer(ui.ItemHeight(shortRowGap)))
	}

	if t.shortError != "" {
		children = append(children, ui.Text("error: "+t.shortError, ui.WithStyle(ui.NewStyle(
			ui.Foreground(ui.RGB(239, 68, 68)),
			ui.FontSize(12),
		))))
	}

	listCol := ui.Col([]ui.Option{
		ui.WithInstanceKey(shortEditorKey),
		ui.ItemHeight(bodyHeight),
		ui.Grow(1),
	}, children...)

	return ui.Col([]ui.Option{
		ui.OnBlur(func(evt render.Event) { t.requestClose() }),
	},
		titleNode,
		ui.View([]ui.NodeChild{listCol},
			ui.WithStyle(listContainer), ui.Grow(1)),
	)
}

// renderShortField renders one parameter row: name column + input column.
func (t *App) renderShortField(idx int, o shortOption) *ui.Node {
	name := o.Name
	if name == "" {
		name = o.Flag
	}
	label := name
	if o.Required {
		label += " *"
	}
	placeholder := o.Flag
	if placeholder == "" {
		placeholder = name
	}

	value := ""
	if v, ok := t.shortValues[o.Name]; ok {
		value = v
	}

	cfg := components.InputFieldConfig{
		InstanceKey: shortFieldKey(t.shortAction.ID, o.Name),
		Placeholder: placeholder,
		Value:       value,
		OnKeyDown:   func(evt render.Event) { t.handleKeyEvent(evt) },
		AutoFocus:   idx == t.focusedOption,
		Style: components.InputFieldStyles{
			Style:   components.StyleFromDescriptor(inputIdle),
			Focused: components.StyleFromDescriptor(inputFocus),
		},
		ContainerOptions: []ui.Option{
			ui.Grow(1),
			ui.ItemHeight(shortFieldInputHeight),
		},
		FieldOptions: []ui.Option{
			ui.Grow(1),
			ui.ItemHeight(shortFieldInputHeight),
		},
	}

	return ui.Row([]ui.Option{
		ui.ItemHeight(shortFieldHeight),
		ui.AlignItems(flex.AlignItemsStretch),
		ui.Gap(shortFieldColumnGap),
	},
		ui.View([]ui.NodeChild{
			ui.Text(label, ui.WithStyle(shortParamNameCell)),
		},
			ui.WithStyle(shortParamNameCell),
			ui.ItemWidth(shortFieldLabelWidth),
			ui.ItemHeight(shortFieldInputHeight),
			ui.FlexShrink(0),
		),
		ui.Col([]ui.Option{
			ui.Grow(1),
			ui.FlexShrink(1),
			ui.ItemHeight(shortFieldInputHeight),
		}, components.InputField(cfg)),
	)
}

// renderShortOutput returns the read-only dry-run output view.
func (t *App) renderShortOutput(vp flex.Rect) *ui.Node {
	t.shortOutputVpH = vp.Height
	lines := joinShortLines(t.shortOutput)
	title := "dry-run: " + t.shortAction.ID

	bodyHeight := vp.Height - shortTitleHeight
	if bodyHeight < 0 {
		bodyHeight = 0
	}

	titleNode := ui.Row([]ui.Option{
		ui.ItemHeight(shortTitleHeight),
		ui.WithStyle(listContainer),
		ui.AlignItems(flex.AlignItemsCenter),
	},
		ui.Text(title, ui.WithStyle(ui.NewStyle(ui.Foreground(accent), ui.FontSize(14)))),
	)

	lineNodes := make([]ui.NodeChild, 0, len(lines))
	for _, line := range lines {
		lineNodes = append(lineNodes, ui.Text(line, ui.WithStyle(ui.NewStyle(
			ui.Foreground(textPrimary),
			ui.FontName("mono"),
			ui.FontSize(12),
		))))
	}
	outputCol := ui.Col([]ui.Option{
		ui.WithInstanceKey(shortOutputKey),
		ui.ItemHeight(bodyHeight),
		ui.Grow(1),
		ui.WithAutoFocus(),
		ui.OnKeyDown(func(evt render.Event) { t.handleKeyEvent(evt) }),
	}, lineNodes...)

	content := t.renderShortOutputScroll(lines, bodyHeight, outputCol)

	return ui.Col([]ui.Option{
		ui.OnBlur(func(evt render.Event) { t.requestClose() }),
	},
		titleNode,
		ui.View([]ui.NodeChild{content},
			ui.WithStyle(listContainer), ui.Grow(1)),
	)
}

// renderShortOutputScroll wraps the output lines in a scrollable container
// when they exceed the viewport. The scrollbar both reflects and drives
// t.shortOutputScroll so key and pointer scrolling share one offset.
func (t *App) renderShortOutputScroll(lines []string, height float64, content *ui.Node) *ui.Node {
	visible := shortOutputVisibleRows(height)
	total := len(lines)
	if total <= visible {
		return content
	}
	offset := clampShortOutputOffset(t.shortOutputScroll, total, visible)
	bar := components.VerticalScrollbar(components.VerticalScrollbarConfig{
		InstanceKey: shortOutputKey + ":scroll",
		Total:       total,
		Visible:     visible,
		Offset:      offset,
		Height:      height,
		LineStep:    scrollWheelRows,
		OnOffsetChange: func(next int) {
			clamped := clampShortOutputOffset(next, total, visible)
			if clamped == t.shortOutputScroll {
				return
			}
			t.shortOutputScroll = clamped
			t.markDirty()
		},
	})
	if bar == nil {
		return content
	}
	return ui.Row([]ui.Option{ui.ItemHeight(height), ui.Grow(1)},
		content,
		bar,
	)
}

// shortOutputVisibleRows returns the number of mono (12px / 16px line) rows
// that fit in the output viewport. Matches the row height of the line nodes
// rendered in renderShortOutput.
func shortOutputVisibleRows(vpHeight float64) int {
	visible := int(vpHeight / 16)
	if visible < 1 {
		visible = 1
	}
	return visible
}

// maxShortOutputOffset returns the highest valid top-row index for the
// output view (total - visible, clamped to >= 0).
func maxShortOutputOffset(total, visible int) int {
	if off := total - visible; off > 0 {
		return off
	}
	return 0
}

// clampShortOutputOffset clamps a row offset to [0, maxShortOutputOffset].
func clampShortOutputOffset(off, total, visible int) int {
	if off < 0 {
		return 0
	}
	hi := maxShortOutputOffset(total, visible)
	if off > hi {
		return hi
	}
	return off
}

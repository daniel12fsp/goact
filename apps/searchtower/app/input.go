package app

import (
	"math"

	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/render"
	"toolkit/ui"
)

const inputKey = "search-tower:input"

// SearchInput is the text input component for the search tower.
// Key events (Escape, Enter, Up, Down) are routed to the tower
// via callbacks.
type SearchInput struct {
	placeholder string

	// Callbacks set by the tower.
	onChanged  func(query string)
	onKeyEvent func(evt render.Event)
}

// NewSearchInput creates a search input with the given placeholder.
func NewSearchInput(placeholder string) *SearchInput {
	return &SearchInput{placeholder: placeholder}
}

// Render returns the search input with the target command-palette leading icon.
func (s *SearchInput) Render(_ interface{}) *ui.Node {
	b := input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder})
	b.Props.Placeholder = s.placeholder
	b.OnTextChanged(func(_, newText string) {
		if s.onChanged != nil {
			s.onChanged(newText)
		}
	})

	text := b.State.Text()
	cursorPos := b.State.Cursor()
	selStart := b.State.SelectionStart()
	selEnd := b.State.SelectionEnd()

	return ui.Row([]ui.Option{
		ui.WithInstanceKey(inputKey),
		ui.WithStyle(inputIdle),
		ui.WithFocused(inputFocus),
		ui.WithFocusVisible(inputFocus),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(10),
		ui.ItemHeight(54),
		ui.Grow(1),
		ui.OnKeyDown(func(evt render.Event) {
			if s.onKeyEvent != nil {
				s.onKeyEvent(evt)
			}
		}),
	},
		searchInputIcon(),
		ui.InputField(text, cursorPos, selStart, selEnd, s.placeholder,
			ui.WithStyle(inputTextField),
			ui.WithFocused(inputTextField),
			ui.WithFocusVisible(inputTextField),
			ui.WithInputBinding(b),
			ui.WithCursor(cursor.Text),
			ui.WithInstanceKey(inputKey),
			ui.WithAutoFocus(),
			ui.Grow(1),
			ui.ItemHeight(28),
		),
	)
}

const searchInputIconSize = 14

func searchInputIcon() *ui.Node {
	return &ui.Node{
		Kind: ui.KindImage,
		Props: &ui.ImageProps{
			Source:    "searchtower:search-input-icon",
			Pixels:    searchInputIconPixels(),
			ImgWidth:  searchInputIconSize,
			ImgHeight: searchInputIconSize,
			Alt:       "search",
		},
		Item: &flex.Item{Width: searchInputIconSize, Height: searchInputIconSize},
	}
}

func searchInputIconPixels() []byte {
	pixels := make([]byte, searchInputIconSize*searchInputIconSize*4)
	r, g, b, a := inputText.RGBA()
	set := func(x, y int) {
		if x < 0 || y < 0 || x >= searchInputIconSize || y >= searchInputIconSize {
			return
		}
		i := (y*searchInputIconSize + x) * 4
		pixels[i] = r
		pixels[i+1] = g
		pixels[i+2] = b
		pixels[i+3] = a
	}

	// Ring.
	cx, cy := 5.5, 5.5
	for y := 1; y <= 10; y++ {
		for x := 1; x <= 10; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d >= 3.5 && d <= 4.7 {
				set(x, y)
			}
		}
	}
	// Handle.
	for i := 0; i < 5; i++ {
		set(9+i, 9+i)
		set(9+i, 10+i)
	}
	return pixels
}

// Text returns the current search text.
func (s *SearchInput) Text() string {
	return input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder}).Text()
}

// SetReadOnly toggles the read-only state of the input.
func (s *SearchInput) SetReadOnly(readOnly bool) {
	b := input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder})
	b.Props.ReadOnly = readOnly
}

// SetPlaceholder changes the placeholder text displayed when the field is empty.
func (s *SearchInput) SetPlaceholder(placeholder string) {
	s.placeholder = placeholder
	b := input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder})
	b.Props.Placeholder = placeholder
}

// SetText sets the current text value.
func (s *SearchInput) SetText(text string) {
	b := input.GetOrCreateBinding(inputKey, input.Props{Placeholder: s.placeholder})
	b.SetText(text)
}

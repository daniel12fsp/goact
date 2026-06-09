package flexcompat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/renderer/headless"
	"toolkit/styles"
	"toolkit/testkit"
	"toolkit/ui"
)

// FlexTreeNode is a single node in the JSON tree DSL for compatibility fixtures.
type FlexTreeNode struct {
	Kind             string            `json:"kind"`
	Text             string            `json:"text,omitempty"`
	ImageSource      string            `json:"imageSource,omitempty"`
	Width            float64           `json:"width,omitempty"`
	Height           float64           `json:"height,omitempty"`
	Style            *StyleNode        `json:"style,omitempty"`
	ContainerOptions *ContainerOptions `json:"containerOptions,omitempty"`
	ItemOptions      *ItemOptions      `json:"itemOptions,omitempty"`
	Children         []FlexTreeNode    `json:"children,omitempty"`
}

type StyleNode struct {
	Background string  `json:"background,omitempty"`
	Foreground string  `json:"foreground,omitempty"`
	Opacity    float64 `json:"opacity,omitempty"`
}

type ContainerOptions struct {
	Direction      string `json:"direction,omitempty"`
	Wrap           string `json:"wrap,omitempty"`
	Gap            string `json:"gap,omitempty"`
	RowGap         string `json:"rowGap,omitempty"`
	ColumnGap      string `json:"columnGap,omitempty"`
	JustifyContent string `json:"justifyContent,omitempty"`
	AlignItems     string `json:"alignItems,omitempty"`
	AlignContent   string `json:"alignContent,omitempty"`
	Width          string `json:"width,omitempty"`
	Height         string `json:"height,omitempty"`
}

type ItemOptions struct {
	Grow      string `json:"grow,omitempty"`
	Shrink    string `json:"shrink,omitempty"`
	Basis     string `json:"basis,omitempty"`
	Order     string `json:"order,omitempty"`
	AlignSelf string `json:"alignSelf,omitempty"`
	Width     string `json:"width,omitempty"`
	Height    string `json:"height,omitempty"`
	MinWidth  string `json:"minWidth,omitempty"`
	MaxWidth  string `json:"maxWidth,omitempty"`
	MinHeight string `json:"minHeight,omitempty"`
	MaxHeight string `json:"maxHeight,omitempty"`
}

func BuildFlexTree(node FlexTreeNode) (*render.RenderNode, error) {
	n, err := buildUINode(node)
	if err != nil {
		return nil, err
	}
	tree, _ := ui.Convert(n, context.Background(), nil)
	return &tree.Root, nil
}

func buildUINode(node FlexTreeNode) (*ui.Node, error) {
	switch node.Kind {
	case "row", "col":
		return buildUIContainer(node)
	default:
		return buildUILeaf(node)
	}
}

func buildUIContainer(node FlexTreeNode) (*ui.Node, error) {
	children := make([]any, len(node.Children))
	for i, child := range node.Children {
		n, err := buildUINode(child)
		if err != nil {
			return nil, fmt.Errorf("child[%d]: %w", i, err)
		}
		// Apply item options if present.
		if child.ItemOptions != nil {
			applyItemOpts(n, child.ItemOptions)
		}
		children[i] = n
	}

	var args []any
	copts := containerOpts(node.ContainerOptions)
	for _, o := range copts {
		args = append(args, o)
	}
	args = append(args, children...)
	if node.Kind == "row" {
		return ui.Row(args...), nil
	}
	return ui.Col(args...), nil
}

func buildUILeaf(node FlexTreeNode) (*ui.Node, error) {
	var opts []ui.Option
	if node.Style != nil {
		sopts := styleOpts(node.Style)
		if len(sopts) > 0 {
			opts = append(opts, ui.WithStyle(ui.NewStyle(sopts...)))
		}
	}

	switch node.Kind {
	case "rect":
		return ui.Rect(opts...), nil
	case "text":
		return ui.Text(node.Text, opts...), nil
	case "button":
		return ui.Button(node.Text, opts...), nil
	case "spacer":
		return ui.Spacer(opts...), nil
	case "separator":
		return ui.Separator(opts...), nil
	default:
		return nil, fmt.Errorf("unknown node kind %q", node.Kind)
	}
}

func applyItemOpts(n *ui.Node, opts *ItemOptions) {
	n.Item = &flex.Item{Shrink: 1}
	if opts.Width != "" {
		if v, err := flex.ParsePXLength(opts.Width); err == nil {
			n.Item.Width = v.Value
		}
	}
	if opts.Height != "" {
		if v, err := flex.ParsePXLength(opts.Height); err == nil {
			n.Item.Height = v.Value
		}
	}
	if opts.MinWidth != "" {
		if v, err := flex.ParsePXLength(opts.MinWidth); err == nil {
			n.Item.MinWidth = v.Value
		}
	}
	if opts.MaxWidth != "" {
		if v, err := flex.ParsePXLength(opts.MaxWidth); err == nil {
			n.Item.MaxWidth = v.Value
		}
	}
	if opts.MinHeight != "" {
		if v, err := flex.ParsePXLength(opts.MinHeight); err == nil {
			n.Item.MinHeight = v.Value
		}
	}
	if opts.MaxHeight != "" {
		if v, err := flex.ParsePXLength(opts.MaxHeight); err == nil {
			n.Item.MaxHeight = v.Value
		}
	}
	if opts.Grow != "" {
		if v, err := flex.ParseNonNegativeNumber(opts.Grow); err == nil {
			n.Item.Grow = v
		}
	}
	if opts.Shrink != "" {
		if v, err := flex.ParseNonNegativeNumber(opts.Shrink); err == nil {
			n.Item.Shrink = v
		}
	}
	if opts.Order != "" {
		if v, err := flex.ParseInteger(opts.Order); err == nil {
			n.Item.Order = v
		}
	}
}

func containerOpts(opts *ContainerOptions) []ui.Option {
	if opts == nil {
		return nil
	}
	var out []ui.Option
	if opts.Direction != "" {
		switch opts.Direction {
		case "column":
			out = append(out, ui.Dir(flex.DirectionColumn))
		case "row-reverse":
			out = append(out, ui.Dir(flex.DirectionRowReverse))
		case "column-reverse":
			out = append(out, ui.Dir(flex.DirectionColumnReverse))
		}
	}
	if opts.Wrap != "" {
		switch opts.Wrap {
		case "wrap":
			out = append(out, ui.FlexWrap(flex.WrapWrap))
		case "reverse":
			out = append(out, ui.FlexWrap(flex.WrapReverse))
		}
	}
	if opts.JustifyContent != "" {
		j := parseJustify(opts.JustifyContent)
		out = append(out, ui.JustifyContent(j))
	}
	if opts.AlignItems != "" {
		a := parseAlign(opts.AlignItems)
		out = append(out, ui.AlignItems(a))
	}
	if opts.Gap != "" {
		if v, err := flex.ParsePXLength(opts.Gap); err == nil {
			out = append(out, ui.Gap(v.Value))
		}
	}
	return out
}

func parseJustify(s string) flex.Justify {
	switch s {
	case "flex-start":
		return flex.JustifyFlexStart
	case "flex-end":
		return flex.JustifyFlexEnd
	case "center":
		return flex.JustifyCenter
	case "space-between":
		return flex.JustifySpaceBetween
	case "space-around":
		return flex.JustifySpaceAround
	case "space-evenly":
		return flex.JustifySpaceEvenly
	}
	return flex.JustifyFlexStart
}

func parseAlign(s string) flex.AlignItems {
	switch s {
	case "flex-start":
		return flex.AlignItemsFlexStart
	case "flex-end":
		return flex.AlignItemsFlexEnd
	case "center":
		return flex.AlignItemsCenter
	case "stretch":
		return flex.AlignItemsStretch
	case "baseline":
		return flex.AlignItemsBaseline
	}
	return flex.AlignItemsStretch
}

func styleOpts(s *StyleNode) []styles.Option {
	if s == nil {
		return nil
	}
	var sopts []styles.Option
	if s.Background != "" {
		c := parseColor(s.Background)
		sopts = append(sopts, styles.WithBackground(c))
	}
	if s.Foreground != "" {
		c := parseColor(s.Foreground)
		sopts = append(sopts, styles.WithForeground(c))
	}
	if s.Opacity > 0 {
		sopts = append(sopts, styles.WithOpacity(s.Opacity))
	}
	return sopts
}

func parseColor(s string) styles.Color {
	var r, g, b, a int
	if _, err := fmt.Sscanf(s, "rgba(%d,%d,%d,%d)", &r, &g, &b, &a); err == nil {
		return styles.NewColor(uint8(r), uint8(g), uint8(b), uint8(a))
	}
	return styles.Color{}
}

func TemplateFor(fx FixtureEntry) (*render.RenderNode, error) {
	var treeNode FlexTreeNode
	if err := json.Unmarshal(fx.Tree, &treeNode); err != nil {
		return nil, fmt.Errorf("fixture %q: parsing tree JSON: %w", fx.ID, err)
	}
	return BuildFlexTree(treeNode)
}

func BuildFromFixture(fx FixtureEntry) (*render.RenderNode, error) {
	return TemplateFor(fx)
}

func CheckX11Env() error {
	if os.Getenv("DISPLAY") != "" {
		return nil
	}
	if _, err := exec.LookPath("Xvfb"); err == nil {
		return nil
	}
	return ErrNoDisplay
}

var ErrNoDisplay = errors.New("flexcompat: no X11 display available (set DISPLAY or install Xvfb)")

type CaptureX11Func func(width, height int) ([]byte, error)

func RunX11Parity(fx *FixtureEntry, captureX11Pixels CaptureX11Func) error {
	if fx == nil {
		return fmt.Errorf("x11 parity: fixture entry is nil")
	}
	if fx.Status == StatusKnownFailure {
		return nil
	}
	if !fx.X11Parity {
		return fmt.Errorf("x11 parity %s: supported fixture must have x11Parity=true", fx.ID)
	}
	if err := CheckX11Env(); err != nil {
		return fmt.Errorf("x11 parity %s: %w", fx.ID, err)
	}
	root, err := BuildFromFixture(*fx)
	if err != nil {
		return fmt.Errorf("x11 parity %s: build tree: %w", fx.ID, err)
	}
	if captureX11Pixels == nil {
		return nil
	}
	viewport := flex.Rect{
		Width:  float64(fx.Viewport.Width),
		Height: float64(fx.Viewport.Height),
	}
	positioned, _ := layout.LayoutNode(root, viewport)
	ops := layout.BuildDrawOps(positioned)
	hRast := headless.NewRasterizer(styles.DefaultRegistry(), nil)
	headlessBuf := hRast.Snapshot(fx.Viewport.Width, fx.Viewport.Height, ops)
	x11Pixels, err := captureX11Pixels(fx.Viewport.Width, fx.Viewport.Height)
	if err != nil {
		return fmt.Errorf("x11 parity %s: capture X11 pixels: %w", fx.ID, err)
	}
	return testkit.AssertParity(x11Pixels, headlessBuf.Pixels, fx.Viewport.Width, fx.Viewport.Height, fx.ID)
}

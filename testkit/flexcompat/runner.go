package flexcompat

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/renderer/headless"
	"toolkit/styles"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// JSON Tree DSL types
// ---------------------------------------------------------------------------

// FlexTreeNode is a single node in the JSON tree DSL for compatibility fixtures.
// It maps to either a flex container (row/col) or a leaf node (rect, text, image, etc.).
type FlexTreeNode struct {
	Kind             string            `json:"kind"`                       // "row", "col", "rect", "text", "image", "button", "spacer", "separator"
	Text             string            `json:"text,omitempty"`             // text content (for text/button nodes)
	ImageSource      string            `json:"imageSource,omitempty"`      // image source (for image nodes)
	Width            float64           `json:"width,omitempty"`            // explicit width (px)
	Height           float64           `json:"height,omitempty"`           // explicit height (px)
	Style            *StyleNode        `json:"style,omitempty"`            // optional style
	ContainerOptions *ContainerOptions `json:"containerOptions,omitempty"` // flex container options (row/col only)
	ItemOptions      *ItemOptions      `json:"itemOptions,omitempty"`      // flex item options (children only)
	Children         []FlexTreeNode    `json:"children,omitempty"`         // child nodes (row/col only)
}

// StyleNode holds optional style descriptor fields for the tree DSL.
type StyleNode struct {
	Background string  `json:"background,omitempty"` // e.g. "rgba(255,0,0,255)"
	Foreground string  `json:"foreground,omitempty"` // e.g. "rgba(0,0,0,255)"
	Opacity    float64 `json:"opacity,omitempty"`
}

// ContainerOptions maps to CSS container configuration strings.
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

// ItemOptions maps to CSS item configuration strings.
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

// ---------------------------------------------------------------------------
// Tree building
// ---------------------------------------------------------------------------

// BuildFlexTree converts a FlexTreeNode DSL into a canonical flex render tree
// using the fluent flex builder API (flex.Child, flex.NewRow, flex.NewCol).
// Returns the root render node or an error if the tree cannot be built.
func BuildFlexTree(node FlexTreeNode) (*render.RenderNode, error) {
	switch node.Kind {
	case "row":
		return buildContainer(flex.KindRow, node)
	case "col":
		return buildContainer(flex.KindCol, node)
	default:
		return buildLeaf(node)
	}
}

// buildContainer builds a flex container (row/col) from the DSL node.
func buildContainer(kind render.Kind, node FlexTreeNode) (*render.RenderNode, error) {
	if node.Kind != "row" && node.Kind != "col" {
		return nil, fmt.Errorf("container kind must be %q or %q, got %q", "row", "col", node.Kind)
	}

	// Build child builders from children.
	children := make([]*flex.ChildBuilder, len(node.Children))
	for i, childNode := range node.Children {
		// For container children that are themselves containers, build recursively.
		if childNode.Kind == "row" || childNode.Kind == "col" {
			childTree, err := buildContainer(flex.KindRow, childNode)
			if err != nil {
				return nil, fmt.Errorf("child[%d]: %w", i, err)
			}
			cb := flex.Child(childTree)
			if childNode.ItemOptions != nil {
				applyItemOptions(cb, childNode.ItemOptions)
			}
			children[i] = cb
			continue
		}

		// Build a leaf child builder.
		leaf, err := dslNodeToRenderNode(childNode)
		if err != nil {
			return nil, fmt.Errorf("child[%d]: %w", i, err)
		}
		cb := flex.Child(leaf)
		if childNode.ItemOptions != nil {
			applyItemOptions(cb, childNode.ItemOptions)
		}
		children[i] = cb
	}

	// Create the container builder using the passed kind.
	var b *flex.ContainerBuilder
	if kind == flex.KindRow {
		b = flex.NewRow(children...)
	} else {
		b = flex.NewCol(children...)
	}

	// Apply container options.
	if node.ContainerOptions != nil {
		applyContainerOptions(b, node.ContainerOptions)
	}

	// Finalize: parse CSS options, validate, and produce render node.
	return b.Node()
}

// buildLeaf builds a leaf render node from the DSL node.
func buildLeaf(node FlexTreeNode) (*render.RenderNode, error) {
	n, err := dslNodeToRenderNode(node)
	if err != nil {
		return nil, err
	}
	if node.ItemOptions != nil {
		applyItemOptionsToNode(n, node.ItemOptions)
	}
	return n, nil
}

// dslNodeToRenderNode converts a DSL leaf node to a raw render node.
func dslNodeToRenderNode(node FlexTreeNode) (*render.RenderNode, error) {
	switch node.Kind {
	case "rect":
		return dsl.Rect(styleOpts(node.Style)...), nil
	case "text":
		return dsl.Text(node.Text, styleOpts(node.Style)...), nil
	case "button":
		return dsl.Button(node.Text, styleOpts(node.Style)...), nil
	case "spacer":
		return dsl.Spacer(styleOpts(node.Style)...), nil
	case "separator":
		return dsl.Separator(styleOpts(node.Style)...), nil
	default:
		return nil, fmt.Errorf("unknown node kind %q", node.Kind)
	}
}

// styleOpts converts an optional StyleNode to a slice of DSL options.
func styleOpts(s *StyleNode) []dsl.Option {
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
	if len(sopts) == 0 {
		return nil
	}
	return []dsl.Option{dsl.WithStyle(sopts...)}
}

// applyItemOptions applies item CSS options to a ChildBuilder.
func applyItemOptions(cb *flex.ChildBuilder, opts *ItemOptions) {
	if opts.Grow != "" {
		cb.Grow(opts.Grow)
	}
	if opts.Shrink != "" {
		cb.Shrink(opts.Shrink)
	}
	if opts.Basis != "" {
		cb.Basis(opts.Basis)
	}
	if opts.Order != "" {
		cb.Order(opts.Order)
	}
	if opts.AlignSelf != "" {
		cb.AlignSelf(opts.AlignSelf)
	}
	if opts.Width != "" {
		cb.ItemWidth(opts.Width)
	}
	if opts.Height != "" {
		cb.ItemHeight(opts.Height)
	}
	if opts.MinWidth != "" {
		cb.ItemMinWidth(opts.MinWidth)
	}
	if opts.MaxWidth != "" {
		cb.ItemMaxWidth(opts.MaxWidth)
	}
	if opts.MinHeight != "" {
		cb.ItemMinHeight(opts.MinHeight)
	}
	if opts.MaxHeight != "" {
		cb.ItemMaxHeight(opts.MaxHeight)
	}
}

// applyItemOptionsToNode attaches item-level flex metadata directly to a leaf
// render node when the leaf is not part of a container builder chain.
func applyItemOptionsToNode(n *render.RenderNode, opts *ItemOptions) {
	if opts.Grow != "" {
		if v, err := flex.ParseNonNegativeNumber(opts.Grow); err == nil {
			flex.WithItem(n, flex.WithItemGrow(v))
		}
	}
	if opts.Shrink != "" {
		if v, err := flex.ParseNonNegativeNumber(opts.Shrink); err == nil {
			flex.WithItem(n, flex.WithItemShrink(v))
		}
	}
	if opts.Order != "" {
		if v, err := flex.ParseInteger(opts.Order); err == nil {
			flex.WithItem(n, flex.WithItemOrder(v))
		}
	}
	if opts.Width != "" {
		if v, err := flex.ParsePXLength(opts.Width); err == nil {
			flex.WithItem(n, flex.WithItemWidth(v.Value))
		}
	}
	if opts.Height != "" {
		if v, err := flex.ParsePXLength(opts.Height); err == nil {
			flex.WithItem(n, flex.WithItemHeight(v.Value))
		}
	}
	// Additional item options can be extended as needed.
}

// applyContainerOptions applies container CSS options to a ContainerBuilder.
func applyContainerOptions(b *flex.ContainerBuilder, opts *ContainerOptions) {
	if opts.Direction != "" {
		b.Direction(opts.Direction)
	}
	if opts.Wrap != "" {
		b.Wrap(opts.Wrap)
	}
	if opts.Gap != "" {
		b.Gap(opts.Gap)
	}
	if opts.RowGap != "" {
		b.CrossGap(opts.RowGap)
	}
	if opts.ColumnGap != "" {
		b.Gap(opts.ColumnGap)
	}
	if opts.JustifyContent != "" {
		b.JustifyContent(opts.JustifyContent)
	}
	if opts.AlignItems != "" {
		b.AlignItems(opts.AlignItems)
	}
	if opts.AlignContent != "" {
		b.AlignContent(opts.AlignContent)
	}
	if opts.Width != "" {
		b.Width(opts.Width)
	}
	if opts.Height != "" {
		b.Height(opts.Height)
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// parseColor parses an "rgba(r,g,b,a)" string into a styles.Color.
// This is a minimal parser for the compatibility DSL test data.
func parseColor(s string) styles.Color {
	var r, g, b, a int
	if _, err := fmt.Sscanf(s, "rgba(%d,%d,%d,%d)", &r, &g, &b, &a); err == nil {
		return styles.NewColor(uint8(r), uint8(g), uint8(b), uint8(a))
	}
	return styles.Color{}
}

// TemplateFor renders the fixture tree as a flat set of source render nodes
// with their flex metadata. This is a placeholder for the full runner.
// The manifest tree JSON is parsed, and each fixture's tree is built.
func TemplateFor(fx FixtureEntry) (*render.RenderNode, error) {
	var treeNode FlexTreeNode
	if err := json.Unmarshal(fx.Tree, &treeNode); err != nil {
		return nil, fmt.Errorf("fixture %q: parsing tree JSON: %w", fx.ID, err)
	}
	return BuildFlexTree(treeNode)
}

// BuildFromFixture builds the canonical flex render tree for a given fixture entry.
func BuildFromFixture(fx FixtureEntry) (*render.RenderNode, error) {
	return TemplateFor(fx)
}

// ---------------------------------------------------------------------------
// X11 parity runner
// ---------------------------------------------------------------------------

// CheckX11Env verifies that an X11 display or Xvfb is available at runtime.
// Returns nil when either DISPLAY is set or Xvfb is on PATH.
// Returns ErrNoDisplay when neither is available.
func CheckX11Env() error {
	if os.Getenv("DISPLAY") != "" {
		return nil
	}
	if _, err := exec.LookPath("Xvfb"); err == nil {
		return nil
	}
	return ErrNoDisplay
}

// ErrNoDisplay is returned by CheckX11Env when no X11 display
// is available (no DISPLAY env var and Xvfb not on PATH).
var ErrNoDisplay = errors.New("flexcompat: no X11 display available (set DISPLAY or install Xvfb)")

// CaptureX11Func captures X11-rendered RGBA pixels for a given
// surface size. Returns a flat RGBA pixel buffer (width*height*4)
// or an error.
type CaptureX11Func func(width, height int) ([]byte, error)

// RunX11Parity runs X11-vs-headless pixel parity for a single fixture.
//
// For supported canonical fixtures with x11Parity=true, it:
//  1. Checks X11 environment availability via CheckX11Env.
//  2. Builds the fixture tree and renders it headlessly.
//  3. Calls captureX11Pixels to obtain X11-rendered RGBA data.
//  4. Compares the two pixel buffers via testkit.AssertParity.
//
// For known-failure fixtures, the function returns nil (parity not
// applicable). For supported fixtures without x11Parity=true, or
// when X11 is unavailable, it returns an error.
//
// captureX11Pixels may be nil, in which case tree building is still
// exercised (to catch build errors) but pixel comparison is skipped.
// This is useful for tests that verify the error path without
// providing a real or fake X11 capture.
func RunX11Parity(fx *FixtureEntry, captureX11Pixels CaptureX11Func) error {
	if fx == nil {
		return fmt.Errorf("x11 parity: fixture entry is nil")
	}

	// Known-failure fixtures are not subject to X11 parity.
	if fx.Status == StatusKnownFailure {
		return nil
	}

	// Only run parity for fixtures explicitly marked for it.
	if !fx.X11Parity {
		return fmt.Errorf("x11 parity %s: supported fixture must have x11Parity=true", fx.ID)
	}

	// Validate X11 environment.
	if err := CheckX11Env(); err != nil {
		return fmt.Errorf("x11 parity %s: %w", fx.ID, err)
	}

	// Build the fixture tree (always, to catch build errors).
	root, err := BuildFromFixture(*fx)
	if err != nil {
		return fmt.Errorf("x11 parity %s: build tree: %w", fx.ID, err)
	}

	// If no capture callback, skip pixel comparison.
	if captureX11Pixels == nil {
		return nil
	}

	// Layout the tree to produce positioned nodes.
	viewport := flex.Rect{
		Width:  float64(fx.Viewport.Width),
		Height: float64(fx.Viewport.Height),
	}
	positioned, _ := layout.LayoutNode(root, viewport)

	// Build draw ops.
	ops := layout.BuildDrawOps(positioned)

	// Headless render uses the default style registry (populated by dsl
	// during tree building) so registered style IDs can be resolved.
	hRast := headless.NewRasterizer(styles.DefaultRegistry(), nil)
	headlessBuf := hRast.Snapshot(fx.Viewport.Width, fx.Viewport.Height, ops, nil)

	// Capture X11 pixels via the caller-supplied callback.
	x11Pixels, err := captureX11Pixels(fx.Viewport.Width, fx.Viewport.Height)
	if err != nil {
		return fmt.Errorf("x11 parity %s: capture X11 pixels: %w", fx.ID, err)
	}

	// Compare pixels via AssertParity from testkit.
	return testkit.AssertParity(x11Pixels, headlessBuf.Pixels, fx.Viewport.Width, fx.Viewport.Height, fx.ID)
}

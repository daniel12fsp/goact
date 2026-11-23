package components

// WithTooltip attaches hover details to any render tree without changing its layout.
// It can wrap metrics, text, or interactive content.
func WithTooltip(tree *RenderTree, text string) *RenderTree {
	if tree != nil && tree.Root != nil {
		tree.Root.Tooltip = text
	}
	return tree
}

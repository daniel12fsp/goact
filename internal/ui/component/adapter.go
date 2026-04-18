package component

import (
	"fmt"

	"my_bar/internal/ui"
)

func FromElement(el ui.Element, idPrefix string) *Node {
	id := idPrefix
	if id == "" {
		id = "root"
	}
	n := NewNode(id, el.Type, nil)
	for i, child := range el.Children {
		childNode := FromElement(child, fmt.Sprintf("%s.%d", id, i))
		n.AddChild(childNode)
	}
	return n
}

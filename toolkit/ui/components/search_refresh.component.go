package components

// VersionedSearchItems is optionally implemented by controllers with background
// discovery. Render/input refresh only after an immutable snapshot is published.
type VersionedSearchItems interface {
	ItemsVersion() uint64
}

func (c *SearchTowerComponent) refreshUpdatedItems() {
	source, ok := c.props.Controller.(VersionedSearchItems)
	if !ok {
		return
	}
	version := source.ItemsVersion()
	if version == c.itemsVersion {
		return
	}
	var selected SearchTowerItem
	if c.highlighted >= 0 && c.highlighted < len(c.items) {
		selected = c.items[c.highlighted]
	}
	c.refreshItems()
	for i, item := range c.items {
		if item.ID == selected.ID && item.Exec == selected.Exec {
			c.highlighted = i
			break
		}
	}
	c.ensureHighlightVisible()
	c.itemsVersion = version
	// Discovery changes derived items/selection, not query or keyboard focus.
	// In particular, the store may have initial focus before this component has
	// received its first key. Re-emitting its local focused=false would blur it.
	DispatchStateChange(c.id, ComponentStatePatch{Extra: map[string]any{
		"highlighted": c.highlighted,
		"itemCount":   len(c.items),
	}})
}

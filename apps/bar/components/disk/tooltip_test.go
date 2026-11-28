package disk

import (
	"context"
	"testing"
)

func TestDiskTooltipOmitsMountPoint(t *testing.T) {
	m := setupDiskModule()
	m.used, m.total = 48<<30, 128<<30
	m.mountPoint = "/data"
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree.Root.Tooltip != "Disk: 48.0 / 128.0 GiB" {
		t.Fatalf("tooltip=%q", tree.Root.Tooltip)
	}
}

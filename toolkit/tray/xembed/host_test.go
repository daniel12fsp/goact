package xembed

import (
	"context"
	"fmt"
	"testing"

	displayer "toolkit/displayer"
	"toolkit/tray"
)

type nativeStub struct {
	err      error
	acquired bool
	closed   bool
	offset   int
	spacing  int
}

func (n *nativeStub) AcquireSelection() error { n.acquired = true; return n.err }
func (*nativeStub) GetIcons() []displayer.TrayIcon {
	return []displayer.TrayIcon{{Window: 42, Name: "native"}}
}
func (n *nativeStub) Close() error         { n.closed = true; return n.err }
func (n *nativeStub) SetXOffset(value int) { n.offset = value }
func (n *nativeStub) SetSpacing(value int) { n.spacing = value }

func TestPortableXEmbed(t *testing.T) {
	native := &nativeStub{}
	var host tray.PositionedHost = New(native)
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	items := host.Items()
	if len(items) != 1 || items[0].ID != "42" || items[0].Title != "native" {
		t.Fatal(items)
	}
	host.SetXOffset(10)
	host.SetSpacing(4)
	if err := host.Activate(context.Background(), "42", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := host.Close(); err != nil {
		t.Fatal(err)
	}
	if *native != (nativeStub{acquired: true, closed: true, offset: 10, spacing: 4}) {
		t.Fatal(native)
	}
}

func TestXEmbedFailures(t *testing.T) {
	host := New(&nativeStub{err: fmt.Errorf("native failure")})
	if err := host.Start(context.Background()); err == nil {
		t.Fatal("selection error discarded")
	}
	if err := host.Close(); err == nil {
		t.Fatal("close error discarded")
	}
}

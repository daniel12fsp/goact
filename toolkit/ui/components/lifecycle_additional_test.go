package components

import (
	"context"
	"testing"
)

func TestTriggerSubtree_NilRoot(t *testing.T) {
	TriggerSubtree(context.Background(), nil, func() {})
}

func TestTriggerSubtree_TriggersComponents(t *testing.T) {
	m := &mockComponent{}
	root := NewNode("root", "root", m)
	child := NewNode("child", "div", m)
	root.AddChild(child)

	called := 0
	TriggerSubtree(context.Background(), root, func() { called++ })
	if m.triggerCalls != 2 {
		t.Fatalf("triggerCalls = %d, want 2", m.triggerCalls)
	}
	if called != 2 {
		t.Fatalf("requestUpdate calls = %d, want 2", called)
	}
}

func TestTriggerSubtree_NilComponent(t *testing.T) {
	root := NewNode("root", "root", nil)
	child := NewNode("child", "div", &mockComponent{})
	root.AddChild(child)

	TriggerSubtree(context.Background(), root, func() {})
	if child.Component.(*mockComponent).triggerCalls != 1 {
		t.Fatalf("child triggerCalls = %d, want 1", child.Component.(*mockComponent).triggerCalls)
	}
}

func TestCleanupSubtree_NilRoot(t *testing.T) {
	CleanupSubtree(nil)
}

func TestCleanupSubtree_WithChildren(t *testing.T) {
	root := NewNode("root", "root", nil)
	child := NewNode("child", "div", nil)
	grand := NewNode("grand", "div", nil)
	child.AddChild(grand)
	root.AddChild(child)

	CleanupSubtree(root)
	// Should not panic
}

func TestTriggerSubtree_WithNilRequestUpdate(t *testing.T) {
	m := &mockComponent{}
	root := NewNode("root", "root", m)
	TriggerSubtree(context.Background(), root, nil)
	if m.triggerCalls != 1 {
		t.Fatalf("triggerCalls = %d, want 1", m.triggerCalls)
	}
}

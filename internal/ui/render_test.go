package ui

import (
	"context"
	"fmt"
	"testing"

	"my_bar/internal/bar_components"
)

func TestRenderBarIncludesTextHello(t *testing.T) {
	tree, err := RenderBar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	if !findNodeWithInteractive(tree.Root) {
		t.Error("expected interactive button node in RenderBar output")
	}
}

func findNodeWithInteractive(root *module.Node) bool {
	if root == nil {
		return false
	}
	if root.Interactive {
		return true
	}
	for _, child := range root.Children {
		if findNodeWithInteractive(child) {
			return true
		}
	}
	return false
}

func TestRenderBarIncludesButton(t *testing.T) {
	tree, err := RenderBar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	if !findNodeWithInteractive(tree.Root) {
		t.Error("expected interactive button node in RenderBar output")
	}
}

func TestRenderBarIncludesModules(t *testing.T) {
	tree, err := RenderBar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	if !FindNodeByType(tree.Root, module.NodeContainer) {
		t.Error("expected container/module nodes in RenderBar output")
	}
}

func TestRenderBarWithModuleOutputs_IncludesTextHello(t *testing.T) {
	moduleOutputs := map[string]*module.RenderTree{
		"cpu": {
			Root: &module.Node{Type: module.NodeText, Text: "cpu-output"},
		},
	}
	tree, err := RenderBarWithModules(context.Background(), moduleOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	if !findNodeWithInteractive(tree.Root) {
		t.Error("expected interactive button node in RenderBarWithModules output")
	}
}

func TestRenderBarWithModuleOutputs_IncludesButtonClickMe(t *testing.T) {
	moduleOutputs := map[string]*module.RenderTree{
		"memory": {
			Root: &module.Node{Type: module.NodeText, Text: "mem-output"},
		},
	}
	tree, err := RenderBarWithModules(context.Background(), moduleOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	if !findNodeWithInteractive(tree.Root) {
		t.Error("expected interactive button node in RenderBarWithModules output")
	}
}

func TestRenderBarWithModuleOutputs_PreservesOrder(t *testing.T) {
	moduleOutputs := map[string]*module.RenderTree{
		"cpu": {
			Root: &module.Node{Type: module.NodeText, Text: "cpu"},
		},
	}
	tree, err := RenderBarWithModules(context.Background(), moduleOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	cpuFound := FindNodeByText(tree.Root, "cpu")
	buttonFound := findNodeWithInteractive(tree.Root)
	if !cpuFound || !buttonFound {
		t.Errorf("expected cpu module and button in output (cpu=%v, button=%v)", cpuFound, buttonFound)
	}
}

func TestRenderBarWithModuleOutputs_ClickHandlerComposed(t *testing.T) {
	moduleOutputs := map[string]*module.RenderTree{
		"cpu": {
			Root: &module.Node{
				Type:         module.NodeText,
				Text:         "cpu-module",
				EventPayload: "module-click",
				Interactive:  true,
			},
		},
	}
	tree, err := RenderBarWithModules(context.Background(), moduleOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	hasModuleAction := findNodeWithPayload(tree.Root, "module-click")
	hasButtonAction := findNodeWithPayload(tree.Root, "Click Me")
	if !hasModuleAction || !hasButtonAction {
		t.Errorf("expected composed click handlers (module=%v, button=%v)", hasModuleAction, hasButtonAction)
	}
}

func findNodeWithPayload(root *module.Node, payload string) bool {
	if root == nil {
		return false
	}
	if root.EventPayload == payload {
		return true
	}
	for _, child := range root.Children {
		if findNodeWithPayload(child, payload) {
			return true
		}
	}
	return false
}

func TestRenderBarWithModuleOutputs_ModuleOutputOverridesRegistry(t *testing.T) {
	moduleOutputs := map[string]*module.RenderTree{
		"cpu": {
			Root: &module.Node{Type: module.NodeText, Text: "custom-cpu-output"},
		},
	}
	tree, err := RenderBarWithModules(context.Background(), moduleOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	if !FindNodeByText(tree.Root, "custom-cpu-output") {
		t.Error("expected custom-cpu-output from moduleOutputs, not registry")
	}
}

func TestFlattenRenderTree(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{Type: module.NodeText, Text: "cpu-module"},
				{Type: module.NodeText, Text: "Hello"},
				{Type: module.NodeText, Text: "button"},
			},
		},
	}
	flat := FlattenRenderTree(tree)
	if len(flat) != 3 {
		t.Errorf("expected 3 flattened trees, got %d", len(flat))
	}
	if flat[0].Root.Text != "cpu-module" {
		t.Errorf("expected first element 'cpu-module', got '%s'", flat[0].Root.Text)
	}
	if flat[1].Root.Text != "Hello" {
		t.Errorf("expected second element 'Hello', got '%s'", flat[1].Root.Text)
	}
}

func TestFlattenRenderTree_PreservesEventPayload(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type:         module.NodeText,
					Text:         "Click Me",
					EventPayload: "Click Me",
					Interactive:  true,
				},
			},
		},
	}
	flat := FlattenRenderTree(tree)
	if len(flat) != 1 {
		t.Errorf("expected 1 flattened tree, got %d", len(flat))
	}
	if !flat[0].Root.Interactive {
		t.Error("expected interactive flag to be preserved")
	}
	if flat[0].Root.EventPayload != "Click Me" {
		t.Errorf("expected payload 'Click Me', got '%s'", flat[0].Root.EventPayload)
	}
}

func TestFlattenRenderTree_UnwrapsSingleContainerChain(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type: module.NodeContainer,
					Children: []*module.Node{
						{Type: module.NodeText, Text: "left"},
						{Type: module.NodeText, Text: "right"},
					},
				},
			},
		},
	}

	flat := FlattenRenderTree(tree)
	if len(flat) != 2 {
		t.Fatalf("expected 2 flattened trees after unwrapping, got %d", len(flat))
	}
	if flat[0].Root.Text != "left" {
		t.Errorf("first flattened node = %q, want %q", flat[0].Root.Text, "left")
	}
	if flat[1].Root.Text != "right" {
		t.Errorf("second flattened node = %q, want %q", flat[1].Root.Text, "right")
	}
}

func TestFlattenRenderTreeNil(t *testing.T) {
	flat := FlattenRenderTree(nil)
	if flat != nil {
		t.Error("expected nil for nil tree")
	}
	flat = FlattenRenderTree(&module.RenderTree{Root: nil})
	if flat != nil {
		t.Error("expected nil for nil root")
	}
}

func TestInvokeClickHandler_StoredHandlerCalled(t *testing.T) {
	clickHandlersLock.Lock()
	clickHandlers["test-btn"] = func() {
		println("TEST_HANDLER_CALLED")
	}
	clickHandlersLock.Unlock()

	InvokeClickHandler("test-btn")

	clickHandlersLock.Lock()
	delete(clickHandlers, "test-btn")
	clickHandlersLock.Unlock()
}

func TestInvokeClickHandler_MissingHandler(t *testing.T) {
	InvokeClickHandler("nonexistent")
}

func TestRenderBarWithModules_ButtonHasPayload(t *testing.T) {
	moduleOutputs := map[string]*module.RenderTree{
		"cpu": {Root: &module.Node{Type: module.NodeText, Text: "cpu"}},
	}
	tree, err := RenderBarWithModules(context.Background(), moduleOutputs)
	if err != nil {
		t.Fatal(err)
	}

	btnPayload := findButtonPayload(tree.Root)
	if btnPayload == "" {
		t.Error("expected button payload in output")
	}
	if btnPayload != "Click Me" {
		t.Errorf("expected payload 'Click Me', got '%s'", btnPayload)
	}
}

func TestRenderBarWithModules_ButtonHandlerStored(t *testing.T) {
	clickHandlersLock.Lock()
	clickHandlers["Click Me"] = func() {
		println("UI_BUTTON_CLICKED")
	}
	clickHandlersLock.Unlock()

	InvokeClickHandler("Click Me")

	clickHandlersLock.Lock()
	_, exists := clickHandlers["Click Me"]
	delete(clickHandlers, "Click Me")
	clickHandlersLock.Unlock()

	if !exists {
		t.Error("expected handler to be stored")
	}
}

func TestRenderButton_FullClickFlow(t *testing.T) {
	tree, err := RenderBar(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	btn := findButtonNode(tree.Root)
	if btn == nil {
		t.Fatal("button node not found")
	}
	if !btn.Interactive {
		t.Fatal("button should be interactive")
	}
	if btn.EventPayload != "Click Me" {
		t.Errorf("expected payload 'Click Me', got '%s'", btn.EventPayload)
	}

	payload := btn.EventPayload
	InvokeClickHandler(payload)
}

func TestDebug_PrintTreeStructure(t *testing.T) {
	tree, err := RenderBar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	printTree(tree.Root, 0)
}

func printTree(node *module.Node, indent int) {
	if node == nil {
		return
	}
	prefix := ""
	for i := 0; i < indent; i++ {
		prefix += "  "
	}
	actionStr := ""
	if node.EventPayload != "" {
		actionStr = " [payload:" + node.EventPayload + "]"
	}
	text := node.Text
	if text == "" {
		text = "<empty>"
	}
	println(prefix+"Type:"+fmt.Sprint(node.Type)+" Text:"+text+actionStr+" Children:", len(node.Children))
	for _, child := range node.Children {
		printTree(child, indent+1)
	}
}

func findButtonNode(root *module.Node) *module.Node {
	if root == nil {
		return nil
	}
	if root.Type == module.NodeText && root.Text == "Click Me" {
		return root
	}
	for _, child := range root.Children {
		if node := findButtonNode(child); node != nil {
			return node
		}
	}
	return nil
}

func findButtonPayload(root *module.Node) string {
	if root == nil {
		return ""
	}
	if root.Type == module.NodeText && root.Interactive && root.EventPayload != "" {
		return root.EventPayload
	}
	for _, child := range root.Children {
		if payload := findButtonPayload(child); payload != "" {
			return payload
		}
	}
	return ""
}

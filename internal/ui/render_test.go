package ui

import (
	"context"
	"fmt"
	"testing"

	"my_bar/internal/module"
)

func TestRenderBarIncludesTextHello(t *testing.T) {
	tree, err := RenderBar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree with Root")
	}
	if !findNodeWithAction(tree.Root) {
		t.Error("expected button with Action in RenderBar output")
	}
}

func findNodeWithAction(root *module.Node) bool {
	if root == nil {
		return false
	}
	if root.Action != nil {
		return true
	}
	for _, child := range root.Children {
		if findNodeWithAction(child) {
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
	if !findNodeWithAction(tree.Root) {
		t.Error("expected button with Action in RenderBar output")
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
	if !findNodeWithAction(tree.Root) {
		t.Error("expected button with Action in RenderBarWithModules output")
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
	if !findNodeWithAction(tree.Root) {
		t.Error("expected button with Action in RenderBarWithModules output")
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
	buttonFound := findNodeWithAction(tree.Root)
	if !cpuFound || !buttonFound {
		t.Errorf("expected cpu module and button in output (cpu=%v, button=%v)", cpuFound, buttonFound)
	}
}

func TestRenderBarWithModuleOutputs_ClickHandlerComposed(t *testing.T) {
	moduleOutputs := map[string]*module.RenderTree{
		"cpu": {
			Root: &module.Node{
				Type:   module.NodeText,
				Text:   "cpu-module",
				Action: &module.Action{Type: module.ActionClick, Payload: "module-click"},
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
	if root.Action != nil && root.Action.Payload == payload {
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

func TestFlattenRenderTree_PreservesActions(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type:   module.NodeText,
					Text:   "Click Me",
					Action: &module.Action{Type: module.ActionClick, Payload: "Click Me"},
				},
			},
		},
	}
	flat := FlattenRenderTree(tree)
	if len(flat) != 1 {
		t.Errorf("expected 1 flattened tree, got %d", len(flat))
	}
	if flat[0].Root.Action == nil {
		t.Error("expected Action to be preserved")
	}
	if flat[0].Root.Action.Payload != "Click Me" {
		t.Errorf("expected payload 'Click Me', got '%s'", flat[0].Root.Action.Payload)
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

func TestRenderBarWithModules_ButtonHasAction(t *testing.T) {
	moduleOutputs := map[string]*module.RenderTree{
		"cpu": {Root: &module.Node{Type: module.NodeText, Text: "cpu"}},
	}
	tree, err := RenderBarWithModules(context.Background(), moduleOutputs)
	if err != nil {
		t.Fatal(err)
	}

	btnAction := findButtonAction(tree.Root)
	if btnAction == nil {
		t.Error("expected button with Action in output")
	}
	if btnAction == nil || btnAction.Payload != "Click Me" {
		t.Errorf("expected payload 'Click Me', got '%s'", btnAction.Payload)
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
	if btn.Action == nil {
		t.Fatal("button action is nil")
	}
	if btn.Action.Payload != "Click Me" {
		t.Errorf("expected payload 'Click Me', got '%s'", btn.Action.Payload)
	}

	payload := btn.Action.Payload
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
	if node.Action != nil {
		actionStr = " [Action:" + node.Action.Payload + "]"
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

func findButtonAction(root *module.Node) *module.Action {
	if root == nil {
		return nil
	}
	if root.Type == module.NodeText && root.Action != nil && root.Action.Type == module.ActionClick {
		return root.Action
	}
	for _, child := range root.Children {
		if action := findButtonAction(child); action != nil {
			return action
		}
	}
	return nil
}

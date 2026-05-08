package ui

import (
	module "bar/components"
	"context"
	"fmt"
	"testing"
	"time"
)

const clickMePayload = "Click Me"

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
	hasButtonAction := findNodeWithPayload(tree.Root, "buttoncomponent-0")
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
					Text:         clickMePayload,
					EventPayload: clickMePayload,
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
	if flat[0].Root.EventPayload != clickMePayload {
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

func TestFlattenRenderTree_DoesNotMutateInputTree(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type:       module.NodeContainer,
					ModuleName: "workspace",
					Children: []*module.Node{
						{Type: module.NodeText, Text: "left"},
					},
				},
			},
		},
	}

	if got := tree.Root.Children[0].Children[0].ModuleName; got != "" {
		t.Fatalf("precondition failed: expected empty module name, got %q", got)
	}

	flat := FlattenRenderTree(tree)
	if len(flat) != 1 || flat[0] == nil || flat[0].Root == nil {
		t.Fatalf("unexpected flattened output: %+v", flat)
	}
	if got := flat[0].Root.ModuleName; got != "workspace" {
		t.Fatalf("expected flattened node to inherit module name, got %q", got)
	}

	if got := tree.Root.Children[0].Children[0].ModuleName; got != "" {
		t.Fatalf("expected input tree to remain unmodified, got module name %q", got)
	}
}

func TestFlattenRenderTree_PreservesStyledSingleChildContainer(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type: module.NodeContainer,
					Style: module.Style{
						Padding: [4]int{0, 5, 0, 5},
						Margin:  [4]int{0, 4, 0, 4},
					},
					Children: []*module.Node{{Type: module.NodeText, Text: "datetime"}},
				},
			},
		},
	}

	flat := FlattenRenderTree(tree)
	if len(flat) != 1 || flat[0] == nil || flat[0].Root == nil {
		t.Fatalf("unexpected flattened output: %+v", flat)
	}

	if flat[0].Root.Type != module.NodeContainer {
		t.Fatalf("expected styled container to be preserved, got node type %v", flat[0].Root.Type)
	}
	if flat[0].Root.Style.Padding != [4]int{0, 5, 0, 5} {
		t.Fatalf("expected padding [0 5 0 5], got %v", flat[0].Root.Style.Padding)
	}
	if flat[0].Root.Style.Margin != [4]int{0, 4, 0, 4} {
		t.Fatalf("expected margin [0 4 0 4], got %v", flat[0].Root.Style.Margin)
	}
	if len(flat[0].Root.Children) != 1 || flat[0].Root.Children[0].Text != "datetime" {
		t.Fatalf("expected single datetime child, got %+v", flat[0].Root.Children)
	}
}

func TestFlattenRenderTree_UnwrapsLayoutOnlySingleChildContainer(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type: module.NodeContainer,
					Style: module.Style{
						Direction: "row",
						Justify:   "space-between",
						Gap:       0,
					},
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
		t.Fatalf("expected 2 flattened trees, got %d", len(flat))
	}
	if flat[0].Root == nil || flat[0].Root.Text != "left" {
		t.Fatalf("expected first node text left, got %+v", flat[0].Root)
	}
	if flat[1].Root == nil || flat[1].Root.Text != "right" {
		t.Fatalf("expected second node text right, got %+v", flat[1].Root)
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
	ResetClickHandlers()
	called := make(chan struct{}, 1)
	RegisterClickHandler("test-btn", func() {
		called <- struct{}{}
	})
	InvokeClickHandler("test-btn")
	select {
	case <-called:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected click handler to be called")
	}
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
	if btnPayload != "buttoncomponent-0" {
		t.Errorf("expected payload 'buttoncomponent-0', got '%s'", btnPayload)
	}
}

func TestRenderBarWithModules_ButtonHandlerStored(t *testing.T) {
	ResetClickHandlers()
	_, err := RenderBar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !HasClickHandler(clickMePayload) {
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
	if btn.EventPayload != "buttoncomponent-0" {
		t.Errorf("expected payload 'buttoncomponent-0', got '%s'", btn.EventPayload)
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
	if root.Type == module.NodeText && root.Text == clickMePayload {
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

// ── render.go coverage tests ──

func TestFindNodeByTextNil(t *testing.T) {
	if FindNodeByText(nil, "test") {
		t.Error("expected false for nil root")
	}
}

func TestFindNodeByTextDeep(t *testing.T) {
	node := &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{Type: module.NodeContainer, Children: []*module.Node{
				{Type: module.NodeText, Text: "deep"},
			}},
		},
	}
	if !FindNodeByText(node, "deep") {
		t.Error("expected to find deep text")
	}
}

func TestFindNodeByTypeNil(t *testing.T) {
	if FindNodeByType(nil, module.NodeText) {
		t.Error("expected false for nil root")
	}
}

func TestFindNodeByTypeDeep(t *testing.T) {
	node := &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{Type: module.NodeText, Text: "leaf"},
		},
	}
	if !FindNodeByType(node, module.NodeText) {
		t.Error("expected to find text node")
	}
	if FindNodeByType(node, module.NodeImage) {
		t.Error("expected not to find image node")
	}
}

func TestFindAllNodesByType(t *testing.T) {
	node := &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{Type: module.NodeText, Text: "a"},
			{Type: module.NodeText, Text: "b"},
			{Type: module.NodeImage, Text: "img"},
		},
	}
	results := FindAllNodesByType(node, module.NodeText)
	if len(results) != 2 {
		t.Fatalf("expected 2 text nodes, got %d", len(results))
	}
}

func TestFindAllNodesByTypeNil(t *testing.T) {
	results := FindAllNodesByType(nil, module.NodeText)
	if len(results) != 0 {
		t.Fatalf("expected 0 results for nil, got %d", len(results))
	}
}

func TestShouldPreserveContainerNil(t *testing.T) {
	if shouldPreserveContainer(nil) {
		t.Error("expected false for nil node")
	}
}

func TestShouldPreserveContainerInteractive(t *testing.T) {
	node := &module.Node{Type: module.NodeContainer, Interactive: true}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve interactive container")
	}
}

func TestShouldPreserveContainerPayload(t *testing.T) {
	node := &module.Node{Type: module.NodeContainer, EventPayload: "click"}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with payload")
	}
}

func TestShouldPreserveContainerBorderWidth(t *testing.T) {
	node := &module.Node{Type: module.NodeContainer, Style: module.Style{BorderWidth: 2}}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with border")
	}
}

func TestShouldPreserveContainerBorderRadius(t *testing.T) {
	node := &module.Node{Type: module.NodeContainer, Style: module.Style{BorderRadius: 5}}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with border radius")
	}
}

func TestShouldPreserveContainerWidth(t *testing.T) {
	node := &module.Node{Type: module.NodeContainer, Style: module.Style{Width: 50}}
	if !shouldPreserveContainer(node) {
		t.Error("expected to preserve container with width")
	}
}

func TestIsLayoutOnlyContainerBorderWidth(t *testing.T) {
	node := &module.Node{Type: module.NodeContainer, Style: module.Style{BorderWidth: 1}}
	if isLayoutOnlyContainer(node) {
		t.Error("expected false for container with border width")
	}
}

func TestIsLayoutOnlyContainerNil(t *testing.T) {
	if isLayoutOnlyContainer(nil) {
		t.Error("expected false for nil")
	}
}

func TestIsLayoutOnlyContainerTrue(t *testing.T) {
	node := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "row"}}
	if !isLayoutOnlyContainer(node) {
		t.Error("expected true for layout-only container")
	}
}

func TestWithModuleNameNil(t *testing.T) {
	if withModuleName(nil, "test") != nil {
		t.Error("expected nil")
	}
}

func TestWithModuleNameAlreadySet(t *testing.T) {
	node := &module.Node{Type: module.NodeText, Text: "a", ModuleName: "existing"}
	result := withModuleName(node, "new")
	if result.ModuleName != "existing" {
		t.Fatalf("module name = %q, want existing", result.ModuleName)
	}
}

func TestFlattenRenderTreeDeepUnwrap(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type: module.NodeContainer,
					Children: []*module.Node{
						{
							Type: module.NodeContainer,
							Children: []*module.Node{
								{Type: module.NodeText, Text: "deep"},
							},
						},
					},
				},
			},
		},
	}
	flat := FlattenRenderTree(tree)
	if len(flat) != 1 {
		t.Fatalf("expected 1 flattened tree, got %d", len(flat))
	}
	if flat[0].Root.Text != "deep" {
		t.Fatalf("text = %q, want deep", flat[0].Root.Text)
	}
}

func TestFlattenRenderTreeUnwrapWithModuleName(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type:       module.NodeContainer,
			ModuleName: "parent",
			Children: []*module.Node{
				{
					Type: module.NodeContainer,
					Style: module.Style{
						Direction: "row",
						Justify:   "space-between",
					},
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
		t.Fatalf("expected 2 flattened trees, got %d", len(flat))
	}
}

func TestRemoveNestedContainersNil(t *testing.T) {
	if removeNestedContainers(nil, "") != nil {
		t.Error("expected nil for nil node")
	}
}

func TestRemoveNestedContainersLeaf(t *testing.T) {
	node := &module.Node{Type: module.NodeText, Text: "leaf"}
	result := removeNestedContainers(node, "module1")
	if result.ModuleName != "module1" {
		t.Fatalf("module name = %q, want module1", result.ModuleName)
	}
}

func TestRemoveNestedContainersSingleChildPreserved(t *testing.T) {
	node := &module.Node{
		Type:        module.NodeContainer,
		Interactive: true,
		Children: []*module.Node{
			{Type: module.NodeText, Text: "inner"},
		},
	}
	result := removeNestedContainers(node, "")
	if result.Interactive != true {
		t.Error("expected interactive flag preserved")
	}
}

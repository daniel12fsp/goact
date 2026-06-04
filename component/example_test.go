package component_test

import (
	"fmt"
	"toolkit/component"
	"toolkit/render"
)

// ExampleComponent demonstrates the Component interface contract.
func ExampleComponent() {
	// Component[P] is the core contract. Any type implementing Render()
	// satisfies it.
	var c component.Component[string] = &stringComponent{msg: "hello"}
	node := c.Render(component.Context{})
	fmt.Println(node.Kind)
	// Output: 1
}

type stringComponent struct {
	msg string
}

func (s *stringComponent) Render(ctx component.Context) render.RenderNode {
	return render.RenderNode{Kind: render.KindView}
}

// ExampleChildren demonstrates the Children collection type.
func ExampleChildren() {
	child := &stringComponent{msg: "a"}
	children := component.NewChildren[string](child)
	fmt.Println(children.Len())
	// Output: 1
}

// ExampleScope demonstrates scope creation and lifecycle.
func ExampleScope() {
	base := component.NewComponentBase()
	base.Scope().SetOnMount(func() {
		fmt.Println("mounted")
	})
	// InternalRender triggers mount, which fires onMount.
	_ = base.InternalRender(render.RenderNode{Kind: render.KindView})
	base.Scope().Unmount()
	// Output: mounted
}

// ExamplePropsBox demonstrates the PropsBox type.
func ExamplePropsBox() {
	type ButtonProps struct {
		Label string
	}
	pb := component.NewPropsBox(ButtonProps{Label: "click me"})
	props := pb.Get()
	fmt.Println(props.Label)
	// Output: click me
}

// ExampleComponentBase demonstrates embedding ComponentBase.
func ExampleComponentBase() {
	base := component.NewComponentBase()
	scope := base.Scope()
	fmt.Println(scope != nil)
	// Output: true
}

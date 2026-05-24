# Counter app (plan-faithful example)

This example follows `plans/2026-05-23-react-lifecycle-architecture.md`:

- explicit, stable `InstanceKey` (`"counter"`)
- typed token lives in `apps/*`
- props are typed (`struct{}`) and immutable
- state starts at `0`
- clicks are **pure data** (`ActionID`), no closures in the render tree
- events route through `OnEvent`, which calls `SetState(func(prev) next)`
- backend selection is configured via the framework runtime (X11)

> Note: `RenderTree` / `RenderNode` fields like `Text`, `Children` are illustrative placeholders; keep the plan-locked parts (`InstanceKey`, `Token`, `ActionID`, `OnEvent`, `SetState`) intact when adapting to the actual render IR.

---

## `apps/counter/main.go`

```go
package main

import (
    "context"
    "log"

    "ui_toolkit/toolkit/component"
    "ui_toolkit/toolkit/dsl"
    "ui_toolkit/toolkit/framework"
)

func main() {
    ctx := context.Background()

    // Framework selects backend via config (plan).
    fw, err := framework.NewFrameworkRuntime(framework.Config{
        Backend: framework.BackendX11,
    })
    if err != nil {
        log.Fatal(err)
    }
    defer fw.Close()

    app := framework.NewApp()

    // Root builder: rebuilt each frame; fixed key is fine for fixed tree.
    if err := app.SetRootBuilder(func() dsl.Element {
        return dsl.Component(
            component.InstanceKey("counter"),
            CounterToken,
            struct{}{},
        )
    }); err != nil {
        log.Fatal(err)
    }

    if err := fw.Run(ctx, app); err != nil {
        log.Fatal(err)
    }
}
```

---

## `apps/counter/counter.go`

```go
package main

import (
    "context"
    "fmt"

    "ui_toolkit/toolkit/component"
)

// App-layer token (plan): tokens live under apps/* packages.
var CounterToken = component.Token[int, struct{}](NewCounter)

type Counter struct {
    component.Component[int, struct{}] // base wiring (SetState/Props/Go/...)
}

func NewCounter(props struct{}) component.RuntimeComponent[int, struct{}] {
    c := &Counter{}
    // initial state = 0
    return component.New[int, struct{}](0, props, c)
}

func (c *Counter) OnEvent(ctx context.Context, ev component.Event) (handled bool, stop bool) {
    if ev.Kind != component.EventClick {
        return false, false
    }

    switch ev.Target.Action {
    case component.Action(component.ActionClick, "inc"):
        c.SetState(func(prev int) int { return prev + 1 })
        return true, true
    case component.Action(component.ActionClick, "dec"):
        c.SetState(func(prev int) int { return prev - 1 })
        return true, true
    default:
        return false, false
    }
}

func (c *Counter) Render(ctx context.Context, state int) (*component.RenderTree, error) {
    return &component.RenderTree{
        Root: &component.RenderNode{
            Kind: component.KindColumn,
            Children: []*component.RenderNode{
                {
                    Kind: component.KindText,
                    Text: fmt.Sprintf("Count: %d", state),
                },
                {
                    Kind:    component.KindButton,
                    Text:    "+1",
                    OnClick: component.Action(component.ActionClick, "inc"),
                },
                {
                    Kind:    component.KindButton,
                    Text:    "-1",
                    OnClick: component.Action(component.ActionClick, "dec"),
                },
            },
        },
    }, nil
}
```

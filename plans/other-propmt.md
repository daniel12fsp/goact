i'm validating a spec 2026-05-27-signal-architecture-spec.md, so i'm implement a pseudo app just to see what it will the application in action here is the example application 2026-05-27-x11-counter-app-example.md

i give my feedback, and i want to update spec and example application to match my need without break requerement that my need to update, in case necessary use the skill grill-me to interview about these requerement that my need to update. every spect need to align

1.  c.text = component.NewSignal(&c.ComponentBase, "text", "") is very big and can more simple like c.text = component.NewSignal("") //only the default values as parameter

2.  these pattern breaks the OnEvent lifecycle this
    c.field.OnChange(func(next input.State) {
    // Listener mirrors controlled input state into label state.
    c.text.Set(next.Value)
    })

becames

func (c \*SampleCountComponent) OnEvent(ctx context.Context, ev core.Event) error {
switch {
case ev.Action.Is("change", "count"):
c.text.Set(next.Value)
ev.StopPropagation()
}
return nil
}

3. rename dsl.MountCol to dsl.Col

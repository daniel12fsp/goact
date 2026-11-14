Regenerate a **new app example** that matches the plan in `[FILENAME]`.

Rules:

- Read only `[FILENAME]`.
- Do not read files outside `[FILENAME]`.
- Output must be a **Markdown file** containing example code for review.
- Keep the example small and focused.

App requirements:

- Language: Go.
- Platform: X11.
- App type: counter app.
- Initial counter state: `0`.

Components:

1. `SampleCount`
   - Shows:
     - `+1` button
     - count label
     - `-1` button
   - `+1` button color: red.
   - `-1` button color: blue.
   - Count label border: `1px solid black`.
   - Clicking `+1` must call state update logic and display `counter + 1`.
   - Clicking `-1` must call state update logic and display `counter - 1`.

2. `SampleInput`
   - Has a text input.
   - Has a listener for text changes.
   - When the user types anything:
     - update the text state
     - update the displayed label with the same text

Testing requirements:

- Include one unit test example.
- Include one integration test example.
- Tests should be simple and directly related to:
  - counter state updates
  - input listener updating text and label

regenerate example of new app implementation of bar app with two component volume and datetime both it's possible to click

see the plan and transform in spec break the spec as implementation plan, actionable independent and deterministc, token efficient on agent. the new version create implement on folder /mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/ui_toolkit2, first implement focus on build correctness, after the have the piece buid, implement automation module, and start build unit test and later implementing integration test. final step each component full migrate for the folder /mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/ui_toolkit2 each step need to have parity for what we have here but plan is the puporse in case of ambibuties stay with plan, only reuse things that it will equal on the v2
the first version is here /mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/ui_toolkit, X11, caret logic any new feature is some how implemented here, ignore ./verify

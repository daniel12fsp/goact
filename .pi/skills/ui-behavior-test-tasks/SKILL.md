---
name: ui-behavior-test-tasks
description: Create token-efficient test tasks for UI-observable behavior such as buttons, keyboard handlers, forms, dialogs, and event-driven UI updates.
---

# UI Behavior Test Tasks

## Rule

For every UI behavior, add a test task that verifies what the user can do and see. Do not test internals first.

## Detect

Create test tasks for:

- buttons / `role="button"`
- clicks
- keyboard handlers / shortcuts
- forms
- dialogs / menus / popovers
- focus changes
- loading / error / empty / success states
- signals/events/WebSocket/IPC updates
- ARIA state changes

## Selector order

1. role + accessible name
2. label
3. visible text
4. test id

Avoid CSS classes, DOM structure, component names, state variables, private functions.

## Required checks

### Button

- visible by role/name
- click works
- disabled blocks action
- loading blocks duplicate action
- visible result asserted

### `role="button"`

- focusable
- `Enter` works
- `Space` works
- accessible name exists
- ARIA state correct

### Keyboard

- expected key works
- unrelated key does not
- focus behavior correct
- visible result asserted

### Signal/event

- initial state
- emit/simulate event
- visible UI updates
- repeated event does not duplicate/break state
- error/disconnect state if relevant

### Form

- can type
- invalid input shows error
- valid submit works
- invalid submit blocked
- success/error visible

### Dialog/menu

- trigger opens
- content visible
- Escape closes if expected
- outside click closes if expected
- focus returns when closed

## Output

```md
## Behavior verification tasks

- [ ] Test: <behavior>
  - Action: <click/type/key/event>
  - Locator: <role/label/text/testid>
  - Expect: <visible or accessible result>
  - Negative: <what must not happen>
  - Level: <unit/integration/e2e>
```

## Test level

Use component/integration for local UI behavior.
Use E2E only for full flows, navigation, auth, browser behavior, or real backend integration.

## Final check

- every button has a click test
- every `role="button"` has keyboard tests
- every keyboard handler has tests
- every UI-changing signal/event has tests
- every loading/error/empty/success state has assertions
- tests assert user-visible behavior, not internals

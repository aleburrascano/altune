`actions` owns how a control the person uses is recorded: the one wrapper every button, link and form goes through, which sends the action's own event, or `action_performed` when the action has no event of its own.

An action is an `actions` entry of a feature file in `spec/features/` (`id`, `screen`, `event`), and `ActionName`, the union of those ids, comes from `src/generated/events.generated.ts`. `ActionButton`, `ActionLink` and `ActionNavLink` draw the native element, so focus, the label and the keyboard behave as before, and record the action when it is used. `usePerformAction()` returns the same recorder for a control that is not one of these (a form submit, a key handler, a class component that is handed the function). `perform(action)` sends `action_performed`, which carries the catalog name and no text; `perform(action, event)` sends the action's own event, built by its generated builder, so a journey start keeps its `correlation_id`.

`useJourneyAction()` returns `startJourney(action, begin)` for an action whose event starts a journey: it begins the journey with the telemetry's clock, records the start event and returns the `Journey` for the screen to hand to the flow that ends it.

The catalog and the code are held equal by `scripts/check/actions.mjs`: an action the feature files do not list does not compile, and the feature check (`node scripts/catalog/cli.mjs`) reports a listed action that no wrapper call names on a platform that has it, and a wrapper call that names an action no feature lists.

## Must not

- Draw a raw `<button>`, `<a>` or `onClick` outside this module: the control goes through the wrapper so its use is counted.
- Put a label, a title or any typed text in an action: only the catalog name goes on the wire.
- Send an action event by hand: call the wrapper, which uses the generated builder.
- Not converted here: the buttons of `shared/ui` (`Dialog`, `Notices`) and of the features' screens. Each needs the action of the screen that owns it, so the area that owns the screen converts it.

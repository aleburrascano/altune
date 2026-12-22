Contracts: `pipeline` owns how a module declares a flow as an ordered list of named steps the code runs, so `apps/api/scripts/diagrams` draws its pipeline view from the same list.

## Must not

- Hide a step inside another step's function: the diagram shows only the steps `Start`, `Then` and `ThenPure` name, so a step called from inside one is drawn nowhere.
- Name a step with anything but a string literal: the diagram reads the name from the source.

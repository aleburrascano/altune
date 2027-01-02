Draws each go-api module's `diagrams.md` from its code: `go run ./scripts/diagrams [--check] .` from `apps/api`, and `apps/api/checks/diagrams.sh` fails when one is stale.

The hidden decision is the written form of a view: `render.go` alone writes Mermaid and Markdown, and every view hands it nodes, edges and table rows.

## Must not

- Write a view's text outside `render.go`: the format changes in one place, and labels and ids are escaped there.
- Guess at code it cannot read: a package that does not compile, a `shared/pipeline` builder with no step kind, or named other than as the function of a call inside a function, a chain given a value other than by a plain `:=`, `=` or `var` in the statement list that declares it, used other than by a step, a statement of that kind, a return, a composite literal or a value method, read in a function literal that does not declare it, or built in a function with a label, or a load past its limit stops the run with exit 2, since a wrong diagram that looks fresh is worse than none.
- Pass a run that found no module: a check that read nothing proves nothing.
- Delete a file: a `diagrams.md` left in a folder that is no module is named, and a person removes it.

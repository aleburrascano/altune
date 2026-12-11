`kinds` holds one adapter per kind of item a feature can own, each exporting a `defineKind` object that `spec/catalog.config.json` names.

An adapter gives the universe of items from the source catalog, how an item derives to a feature without a claim, how a claim matches an item, and what it means for an item to be wired on each platform.

- `screens.mjs`, `events.mjs`, `errors.mjs`, `strings.mjs`, `cases.mjs`, `icons.mjs`, `routes.mjs`, `actions.mjs` and `slos.mjs` are the kinds.
- `sloDocs.mjs` reads the SLO files once for `events.mjs` and `slos.mjs`.

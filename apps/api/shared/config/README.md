Infrastructure: `config` owns which settings the backend runs with and when they are valid.

Each type or function below owns one decision.

- `Config` decides what the process was told: it reads every setting from the environment once, applies defaults and normalizes values, and holds them as plain fields.
- `Config.Capabilities()` decides which optional integrations and features are configured: each `Has*` question reads only the keys and flags of its own integration.
- `Config.Environment()` decides what the `ENV` value allows: whether it is development or a known non-production name, and whether each opt-in test hook (test auth, provider replay, acquisition fixture) may run.
- `validate` decides whether the loaded settings may start the backend: `Load` runs its checks once, in a fixed order, and returns the first error. It is a function over the `Config`, not a method, because nothing asks it again after startup.

Ask a capability question through `Capabilities()` and an environment question through `Environment()`; `Config` has no shortcut for either.

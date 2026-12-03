Infrastructure (test helper): `errtest` owns how a test hands an error from the code under test to its caller: `Surface` wraps it so the cause stays reachable with `errors.Is` and `errors.As` and the message stays exactly as the code under test wrote it. `SurfaceValue` does the same for a call that returns a value and an error.

## Must not

- Be used by production code: it exists so a test closure or fake can return an error without breaking the wrapping rule.

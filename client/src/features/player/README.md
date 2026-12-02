`player` owns how the current track plays on native and web, and what the player screens show.

## Must not

- Import wire types outside `adapters/http`: the server's field names would leak into the rules and break them when the API changes.
- Hold the port, the stores or the error and health tallies as module-level state: tests and sign-out could not give each user a fresh player. The queue store is not held here: `mobile` builds it once and hands it to the player. Known exceptions still to remove: `core/playerRuntime.ts` (#4069) and the module-level coordination state in `core/loadToken.ts`, `core/presignWindow.ts` and `adapters/native` (#4070).
- Call `useQuery` or `useMutation` outside `view/use<Thing>.ts`: cache keys and loading states would end up scattered across screens.
- Throw anything but `core/errors.ts` types for the player's own failures: callers tell a rejected queue from a network failure by type.
- Change playback outside the `PlaybackPort` and `NativePlayback` ports: the web and native engines must stay swappable behind one interface.

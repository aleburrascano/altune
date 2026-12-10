`playback` owns how the current track plays on native and web, what the player screens show, and what the play queue holds and in which order it plays.

## Must not

- Import wire types outside `adapters/http`: the server's field names would leak into the rules and break them when the API changes.
- Hold the port, the stores or the error and health tallies as module-level state: tests and sign-out could not give each user a fresh player. `mobile` builds the queue store once and hands it to the player through `queuePlayback`.
- Call `useQuery` or `useMutation` outside `view/use<Thing>.ts`: cache keys and loading states would end up scattered across screens.
- Throw anything but `core/errors.ts` types for the player's own failures: callers tell a rejected queue from a network failure by type.
- Change playback outside the `PlaybackPort` and `NativePlayback` ports: the web and native engines must stay swappable behind one interface.
- Let the queue start or stop audio itself: the player owns the engines, and the queue only asks it through `QueueTransport`, so either can change alone.
- Draw a shuffle order from anything but the injected `Random`: a shuffle that reads `Math.random` cannot be tested, and its order would differ between runs.
- Be the only place that names the queue's shape for other modules: library, search and the player each declare the narrow slot they use (`queueTypes.ts` in their `core/`), and `mobile` joins them to the store, so a kind added to `QueueSource` must also be added to each slot that reads it.
- Check in the queue whether a track is playable: that rule lives once in `@shared/catalog`, and a second copy would let the queue hold tracks the player rejects.

`navigation` owns how a screen is reached and which tab a route belongs to.

A tapped result reaches the detail screen through a handoff: `createDetailHandoffs({ onSignOut })` is built once in `src/mobile/view/RootLayout`, which also clears it at sign-out. Views read it with `useDetailHandoffs()` under a `DetailHandoffsProvider` (a call without one throws), and core functions that build an href take it as an argument.

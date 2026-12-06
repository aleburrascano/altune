`lifecycle` owns when the app counts as in the foreground.

`src/mobile/view/RootLayout` builds one hub with `createAppStateHub(nativeAppStateSource)` and passes it down: views read it with `useAppStateHub()` under an `AppStateProvider` (a call without one throws), and a shell that needs the foreground state takes the hub as an argument. Tests build their own hub over `jest/fakes/lifecycle/inMemoryAppStateSource`.

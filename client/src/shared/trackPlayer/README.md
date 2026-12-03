`trackPlayer` owns the hooks that read the native player's phase, progress and track transitions.

## Must not

- Be imported on web: the hooks load `react-native-track-player`, which only the native playback provider may reach. A web file that imports this door pulls a native module into the web bundle.
- Choose a hook at run time. A caller imports `usePhase`, `useProgress` and `useTransitions` by name, so each call site is a plain hook call the React Compiler can compile.

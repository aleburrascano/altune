`apiConfig` owns where the app finds go-api and how long a request may wait.

The app's composition root, `src/mobile/view/RootLayout.tsx`, reads `EXPO_PUBLIC_API_URL` at startup, validates it with `resolveApiBase`, and gives the result to `createApiClient` as `baseUrl`. Nothing else holds the base: an `ApiClient` is built with one and every URL it makes starts from it. A development build with no variable falls back to the loopback default; a release build stops at startup and names the variable.

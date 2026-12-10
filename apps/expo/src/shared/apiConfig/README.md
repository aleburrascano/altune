`apiConfig` owns where the app finds go-api and how long a request may wait.

The app's composition root, `src/mobile/view/RootLayout.tsx`, picks the one source of the base with `apiBaseSource` and validates it with `resolveApiBase`, which gives the result to `createApiClient` as `baseUrl`. Nothing else holds the base: an `ApiClient` is built with one and every URL it makes starts from it. The surface the app runs on (`web`, `native` or `prerender`) decides the source:

- A release web build takes the origin that served the page and reads no configured URL, because every host serves the web files and go-api together and the CSP allows only `'self'`. Its build sets no `EXPO_PUBLIC_API_URL`. A release web build with no page origin stops at startup, and so does a plaintext or malformed origin; the error says "page origin".
- The static export (`expo export -p web` renders every route once in Node, with no window) calls nothing and takes the loopback default, so a release web export needs no page origin and no variable. It never reaches the browser's requests.
- Native, and every development build, take `EXPO_PUBLIC_API_URL`. A development build with no variable falls back to the loopback default; a native release build stops at startup and names the variable.

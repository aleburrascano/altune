Builds, releases, rolls back and smoke-tests go-api and overseer, the two programs of the go-api module, on the shared VM.

## Must not

- Hold a script that releases another app, such as the web or OTA release of the client. It ships with the app it releases and moves with it, so this folder stays go-api's own.
- Gain a script that has no caller and is not named in the deploy skill. A script nobody runs rots until someone runs it in an emergency.
- Reach the VM, a live database or prod from a test. A self-test runs against stubs or a throwaway container, so it passes on a laptop and in CI and never changes a live tier.

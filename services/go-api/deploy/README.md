Builds, releases, rolls back and smoke-tests go-api and overseer, the two programs of the go-api module, on the shared VM. Its Caddyfile is the VM's only TLS edge, so it also names the sites of apps released from elsewhere (the web tier, and the SideStore anisette and web services from the sidestore repo).

## Must not

- Hold a script that releases another app, such as the web or OTA release of the client. It ships with the app it releases and moves with it, so this folder stays go-api's own.
- Gain a script that has no caller and is not named in the deploy skill. A script nobody runs rots until someone runs it in an emergency.

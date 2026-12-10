The web release: build, CSP and host-list checks, pack, ship to the VM and smoke test.

`APP` picks the client: `expo` (default, `apps/expo`) or `web` (`apps/web`). `web-app.sh` maps it to the app folder, the build command and the entry bundle pattern, and the build, CSP check and pack scripts all read it from there. `deploy-web.yml` takes it as its `app` input and, for `web`, stops after the staging smoke. `web-release.sh` runs on the VM and is the rollback tool for both builds.

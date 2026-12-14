The web release: build, CSP and host-list checks, pack, ship to the VM and smoke test.

`APP` picks the client: `web` (default, `apps/web`) or `expo` (`apps/expo`). The scripts source `web-app.sh`, which maps it to `WEB_APP_DIR` (the folder whose `dist/` ships), `WEB_ENTRY_ERE` (that build's entry bundle in `index.html`), `WEB_ANY_ENTRY_ERE` (either build's, to read back a live release) and `web_build_app`. `deploy-web.yml` takes it as its `app` input. Either build goes to staging, then prod. `web-release.sh` runs on the VM and is the rollback tool for both builds.

#!/usr/bin/env bash
# Sourced by the web release scripts: maps APP (expo or web, default expo) to the
# app folder, its build command and the pattern of its entry bundle in index.html.
#   WEB_APP_DIR        repo-relative app folder; its dist/ is what ships
#   WEB_ENTRY_ERE      entry bundle path of this app's build (grep -E)
#   WEB_ANY_ENTRY_ERE  entry bundle path of either build, to read back a live release
#   web_build_app      builds the app in the current folder

export WEB_ANY_ENTRY_ERE='/?(_expo/static/js/web/entry-[0-9a-f]+|assets/index-[A-Za-z0-9_-]+)\.js'

case "${APP:-expo}" in
  expo)
    export WEB_APP_DIR=apps/expo
    export WEB_ENTRY_ERE='/_expo/static/js/web/entry-[0-9a-f]+\.js'
    web_build_app() { npx expo export -p web --clear; }
    ;;
  web)
    export WEB_APP_DIR=apps/web
    export WEB_ENTRY_ERE='/assets/index-[A-Za-z0-9_-]+\.js'
    web_build_app() { npm run build; }
    ;;
  *)
    echo "::error::APP must be expo or web, got '${APP}'" >&2
    return 1 2>/dev/null || exit 1
    ;;
esac

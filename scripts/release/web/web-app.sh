#!/usr/bin/env bash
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
    return 1
    ;;
esac

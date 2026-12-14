#!/usr/bin/env bash
export WEB_ANY_ENTRY_ERE='/?(_expo/static/js/web/entry-[0-9a-f]+|assets/index-[A-Za-z0-9_-]+)\.js'
export WEB_APP_DIR=apps/web
export WEB_ENTRY_ERE='/assets/index-[A-Za-z0-9_-]+\.js'
web_build_app() { npm run build; }

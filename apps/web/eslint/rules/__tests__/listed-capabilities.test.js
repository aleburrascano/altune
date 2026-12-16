import { describe, it } from 'node:test';
import { RuleTester } from 'eslint';
import globals from 'globals';
import { parser as tsParser } from 'typescript-eslint';
import rule from '../listed-capabilities.js';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const LISTED = {
  language: Object.keys(globals.es2021),
  globals: {
    URL: ['src/**/*'],
    localStorage: ['src/shared/prefs/adapters/storage.ts'],
    'document.title': ['src/features/*/view/**/*'],
    window: ['src/web/wiring/*'],
  },
  packages: {
    react: ['src/features/*/view/**/*'],
    '@tanstack/react-query': ['src/**/*'],
  },
};
const at = (filename) => ({ filename: `apps/web/${filename}`, options: [LISTED] });
const inCore = at('src/features/library/core/names.ts');
const inView = at('src/features/library/view/panel/Title.ts');
const inStorage = at('src/shared/prefs/adapters/storage.ts');
const inRoot = at('src/web/wiring/mount.ts');

const unlisted = (name) => [{ messageId: 'unlisted', data: { name } }];
const elsewhere = [{ messageId: 'elsewhere' }];

const cases = {
  valid: [
    { code: 'const names = new Map([[Math.max(1, 2), JSON.stringify({})]]);', ...inCore },
    { code: 'const url = new URL("https://example.com");', ...inCore },
    { code: 'const saved = window.localStorage;', ...inStorage },
    { code: 'document.title = "Library";', ...inView },
    { code: 'const page = window;', ...inRoot },
    { code: 'const { localStorage } = window;', ...inStorage },
    { code: 'function open(indexedDB) { return indexedDB.open("x"); }', ...inCore },
    { code: 'const jobs = { caches: 1 }; jobs.caches;', ...inCore },
    { code: 'type Store = typeof indexedDB;', ...inCore },
    { code: 'let channel: BroadcastChannel | undefined;', ...inCore },
    { code: 'const now = globalThis.Date;', ...inCore },
    { code: 'import { useState } from "react";', ...inView },
    { code: 'import { useQuery } from "@tanstack/react-query/build/x";', ...inCore },
    {
      code: 'import { row } from "@shared/ui"; import { a } from "./a"; import b from "@/b";',
      ...inCore,
    },
    { code: 'export const one = 1;', ...inCore },
  ],
  invalid: [
    { code: 'indexedDB.open("x");', ...inCore, errors: unlisted('indexedDB') },
    { code: 'window.indexedDB.open("x");', ...inCore, errors: unlisted('indexedDB') },
    { code: 'globalThis.window.caches.open("x");', ...inCore, errors: unlisted('caches') },
    { code: 'window["caches"].open("x");', ...inCore, errors: unlisted('caches') },
    { code: 'window?.caches;', ...inCore, errors: unlisted('caches') },
    { code: 'window!.caches;', ...inCore, errors: unlisted('caches') },
    { code: 'new BroadcastChannel("x");', ...inCore, errors: unlisted('BroadcastChannel') },
    { code: 'navigator.sendBeacon("/x");', ...inCore, errors: unlisted('navigator.sendBeacon') },
    { code: 'window.navigator.share({});', ...inCore, errors: unlisted('navigator.share') },
    {
      code: 'const name = "share"; navigator[name]();',
      ...inCore,
      errors: unlisted('navigator[computed]'),
    },
    { code: 'document.cookie = "a=1";', ...inView, errors: unlisted('document.cookie') },
    { code: 'const { caches } = window;', ...inCore, errors: unlisted('caches') },
    { code: 'const { share: send } = navigator;', ...inCore, errors: unlisted('navigator.share') },
    { code: 'const toString = constructor;', ...inCore, errors: unlisted('constructor') },
    { code: 'const saved = localStorage;', ...inCore, errors: elsewhere },
    { code: 'const saved = window.localStorage;', ...inCore, errors: elsewhere },
    { code: 'document.title = "x";', ...inCore, errors: elsewhere },
    { code: 'const page = window;', ...inCore, errors: elsewhere },
    { code: 'const name = "caches"; window[name];', ...inCore, errors: elsewhere },
    { code: 'const { ...all } = window;', ...inCore, errors: elsewhere },
    { code: 'import { useState } from "react";', ...inCore, errors: elsewhere },
    { code: 'import idb from "idb";', ...inCore, errors: unlisted('idb') },
    {
      code: 'import type { Db } from "@scope/idb/types";',
      ...inCore,
      errors: unlisted('@scope/idb'),
    },
    { code: 'export { open } from "idb";', ...inCore, errors: unlisted('idb') },
    { code: 'export * from "idb";', ...inCore, errors: unlisted('idb') },
    { code: 'const idb = import("idb");', ...inCore, errors: unlisted('idb') },
    { code: 'import fs from "node:fs";', ...inCore, errors: unlisted('node:fs') },
  ],
};

new RuleTester({ languageOptions: { parser: tsParser } }).run('listed-capabilities', rule, cases);

new RuleTester({ languageOptions: { parser: tsParser, globals: globals.browser } }).run(
  'listed-capabilities, with the browser globals declared',
  rule,
  cases,
);

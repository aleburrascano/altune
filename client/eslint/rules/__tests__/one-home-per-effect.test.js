const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../one-home-per-effect');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const HOMES = {
  clock: ['src/shared/timing/core/wallClock.ts'],
  http: ['src/shared/apiClient/adapters/http.ts'],
  console: ['src/shared/log/shell/log.ts'],
  storage: ['src/shared/auth/adapters/storage/authStorage.ts'],
};
const elsewhere = 'client/src/features/library/view/Screen.tsx';
const inHome = (effect) => ({
  filename: `client/${HOMES[effect][0]}`,
  options: [{ homes: HOMES }],
});
const outside = { filename: elsewhere, options: [{ homes: HOMES }] };

const clock = [{ messageId: 'clock' }];
const http = [{ messageId: 'http' }];
const consoleUse = [{ messageId: 'console' }];
const storage = [{ messageId: 'storage' }];

ruleTester.run('one-home-per-effect', rule, {
  valid: [
    { code: 'const at = wallNow();', ...outside },
    { code: 'const d = new Date(1000);', ...outside },
    { code: 'const d = new Date(value);', ...outside },
    { code: 'const Date = { now: () => 1 }; Date.now();', ...outside },
    { code: 'const client = { fetch: () => 1 }; client.fetch();', ...outside },
    { code: 'function run(fetch) { return fetch("/x"); }', ...outside },
    { code: 'const t = performance.now();', ...outside },
    { code: 'const at = Date.now();', ...inHome('clock') },
    { code: 'const d = new Date();', ...inHome('clock') },
    { code: 'await fetch("/x");', ...inHome('http') },
    { code: 'const f = window.fetch;', ...inHome('http') },
    { code: 'const sink = console;', ...outside },
    { code: 'function f(sink = console) { return sink; }', ...outside },
    { code: 'console.warn("x");', ...inHome('console') },
    { code: 'const local = { localStorageKey: 1 };', ...outside },
    { code: 'function f(localStorage) { return localStorage.getItem("k"); }', ...outside },
    { code: 'const store = createAuthStorage();', ...outside },
    { code: 'import * as SecureStore from "expo-secure-store";', ...inHome('storage') },
    { code: 'localStorage.clear();', ...inHome('storage') },
    { code: 'const x = window.localStorage;', ...inHome('storage') },
    { code: 'import { x } from "expo-secure-store-like";', ...outside },
  ],
  invalid: [
    { code: 'const at = Date.now();', ...outside, errors: clock },
    { code: 'const at = new Date();', ...outside, errors: clock },
    { code: 'const stamp = new Date().toISOString();', ...outside, errors: clock },
    { code: 'const read = { now: Date.now };', ...outside, errors: clock },
    { code: 'function f(now = Date.now()) { return now; }', ...outside, errors: clock },
    { code: 'await fetch("/x");', ...outside, errors: http },
    { code: 'const send = () => fetch(url, init);', ...outside, errors: http },
    { code: 'await globalThis.fetch("/x");', ...outside, errors: http },
    { code: 'await window.fetch("/x");', ...outside, errors: http },
    { code: 'const f = self.fetch;', ...outside, errors: http },
    { code: 'await window["fetch"]("/x");', ...outside, errors: http },
    { code: 'console.log("x");', ...outside, errors: consoleUse },
    { code: 'console.error("x", err);', ...outside, errors: consoleUse },
    { code: 'globalThis.console.warn("x");', ...outside, errors: consoleUse },
    { code: 'import * as SecureStore from "expo-secure-store";', ...outside, errors: storage },
    { code: 'const SecureStore = require("expo-secure-store");', ...outside, errors: storage },
    {
      code: 'import AsyncStorage from "@react-native-async-storage/async-storage";',
      ...outside,
      errors: storage,
    },
    { code: 'localStorage.getItem("k");', ...outside, errors: storage },
    { code: 'sessionStorage.clear();', ...outside, errors: storage },
    { code: 'const x = window.localStorage.getItem("k");', ...outside, errors: storage },
    { code: 'const x = globalThis.sessionStorage;', ...outside, errors: storage },
    { code: 'localStorage.getItem("k");', filename: 'src/a.web.ts', errors: storage },
    { code: 'const x = window.localStorage;', ...inHome('clock'), errors: storage },
  ],
});

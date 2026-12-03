const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../one-home-per-effect');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const clock = [{ messageId: 'clock' }];
const http = [{ messageId: 'http' }];

ruleTester.run('one-home-per-effect', rule, {
  valid: [
    { code: 'const at = wallNow();' },
    { code: 'const d = new Date(1000);' },
    { code: 'const d = new Date(value);' },
    { code: 'const Date = { now: () => 1 }; Date.now();' },
    { code: 'const client = { fetch: () => 1 }; client.fetch();' },
    { code: 'function run(fetch) { return fetch("/x"); }' },
    { code: 'const t = performance.now();' },
  ],
  invalid: [
    { code: 'const at = Date.now();', errors: clock },
    { code: 'const at = new Date();', errors: clock },
    { code: 'const stamp = new Date().toISOString();', errors: clock },
    { code: 'const read = { now: Date.now };', errors: clock },
    { code: 'function f(now = Date.now()) { return now; }', errors: clock },
    { code: 'await fetch("/x");', errors: http },
    { code: 'const send = () => fetch(url, init);', errors: http },
  ],
});

const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../no-boolean-flag-parameter');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const flag = [{ messageId: 'flag' }];

ruleTester.run('no-boolean-flag-parameter', rule, {
  valid: [
    { code: 'function record(outcome: "ok" | "failed") { return outcome === "ok" ? 1 : 0; }' },
    { code: 'function store(visible: boolean) { return { visible }; }' },
    { code: 'function pass(visible: boolean) { return render(visible); }' },
    { code: 'const set = (value: boolean) => { state.value = value; };' },
    { code: 'function tally(count: number) { return count ? 1 : 0; }' },
    { code: 'function derive(items: boolean[]) { return items.length ? 1 : 0; }' },
    { code: 'function parts({ on }: { on: boolean }) { return on ? 1 : 0; }' },
    { code: 'const toggle = (open: boolean) => !open;' },
    { code: 'function run(mode: string | undefined) { return mode === "a" ? 1 : 0; }' },
    { code: 'function same(ok: boolean, other: boolean) { return { same: ok === other }; }' },
    { code: 'function enabled(on: boolean) { return on && ready(); }' },
    { code: 'function both(on: boolean) { return { enabled: ready() || on }; }' },
    { code: 'type Toggle = (on: boolean) => void;' },
    { code: 'function shadow(on: boolean) { return () => { const on = 1; return on ? 1 : 0; }; }' },
  ],
  invalid: [
    { code: 'function run(ok: boolean) { if (ok) return 1; return 0; }', errors: flag },
    { code: 'function run(ok: boolean) { return ok ? 1 : 0; }', errors: flag },
    { code: 'const run = (ok: boolean) => (ok ? 1 : 0);', errors: flag },
    { code: 'const run = function (ok: boolean) { if (!ok) return 1; return 2; };', errors: flag },
    { code: 'function run(ok: boolean) { if (ready() && ok) return 1; return 2; }', errors: flag },
    { code: 'function run(ok: boolean) { return ready() || !ok ? 1 : 2; }', errors: flag },
    { code: 'function run(ok = false) { return ok ? 1 : 0; }', errors: flag },
    { code: 'function run(ok: boolean | undefined) { return ok === true ? 1 : 0; }', errors: flag },
    {
      code: 'function run(ok?: boolean | null) { if (ok !== false) return 1; return 2; }',
      errors: flag,
    },
    { code: 'function run(ok: boolean = DEFAULT) { return ok ? 1 : 0; }', errors: flag },
    { code: 'function run(ok: boolean) { while (ok) step(); }', errors: flag },
    { code: 'class A { run(ok: boolean) { return ok ? 1 : 0; } }', errors: flag },
    {
      code: 'function run(a: boolean, b: boolean) { return a ? (b ? 1 : 2) : 3; }',
      errors: [...flag, ...flag],
    },
  ],
});

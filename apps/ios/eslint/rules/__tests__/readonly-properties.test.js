const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../readonly-properties');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const readonlyProperty = [{ messageId: 'readonlyProperty' }];

ruleTester.run('readonly-properties', rule, {
  valid: [
    { code: 'interface Track { readonly id: string; readonly album?: string | null; }' },
    { code: 'type Page = { readonly items: readonly Row[] };' },
    { code: 'interface Store { put(row: Row): void; }' },
    { code: 'const track = { id: "a" };' },
    { code: 'class Box { value = 1; }' },
    { code: 'interface Lookup { readonly [key: string]: Row; }' },
  ],
  invalid: [
    {
      code: 'interface Track { id: string; }',
      output: 'interface Track { readonly id: string; }',
      errors: readonlyProperty,
    },
    {
      code: 'type Track = { id: string; album?: string | null };',
      output: 'type Track = { readonly id: string; readonly album?: string | null };',
      errors: [{ messageId: 'readonlyProperty' }, { messageId: 'readonlyProperty' }],
    },
    {
      code: 'interface Page { readonly head: { id: string } }',
      output: 'interface Page { readonly head: { readonly id: string } }',
      errors: readonlyProperty,
    },
    {
      code: 'interface Lookup { [key: string]: Row; }',
      output: 'interface Lookup { readonly [key: string]: Row; }',
      errors: [{ messageId: 'readonlyIndex' }],
    },
    {
      code: "interface Paths { '/tracks': Row; }",
      output: "interface Paths { readonly '/tracks': Row; }",
      errors: readonlyProperty,
    },
  ],
});

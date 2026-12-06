const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../readonly-array-inputs');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const readonlyArray = [{ messageId: 'readonlyArray' }];

ruleTester.run('readonly-array-inputs', rule, {
  valid: [
    { code: 'function total(items: readonly number[]) { return items.length; }' },
    { code: 'interface Page { items: readonly Row[]; }' },
    { code: 'type Page = { items?: readonly Row[] | null };' },
    { code: 'function build(): Row[] { return []; }' },
    { code: 'const rows: Row[] = [];' },
    { code: 'function total(items: ReadonlyMap<string, Row[]>) { return items.size; }' },
    { code: 'function wrap(items: Promise<Row[]>) { return items; }' },
    { code: 'function grid(cells: readonly Cell[][]) { return cells; }' },
    { code: 'const total = (items: readonly number[]) => items.length;' },
    { code: 'type Take = (items: readonly Row[]) => void;' },
    { code: 'function total(n: number) { const rows: Row[] = []; return rows.length + n; }' },
  ],
  invalid: [
    {
      code: 'function total(items: number[]) { return items.length; }',
      output: 'function total(items: readonly number[]) { return items.length; }',
      errors: readonlyArray,
    },
    {
      code: 'const total = (items: number[]) => items.length;',
      output: 'const total = (items: readonly number[]) => items.length;',
      errors: readonlyArray,
    },
    {
      code: 'function total(items: number[] = []) { return items.length; }',
      output: 'function total(items: readonly number[] = []) { return items.length; }',
      errors: readonlyArray,
    },
    {
      code: 'function total(...items: number[][]) { return items.length; }',
      output: 'function total(...items: readonly number[][]) { return items.length; }',
      errors: readonlyArray,
    },
    {
      code: 'function total(items: number[] | null) { return items; }',
      output: 'function total(items: readonly number[] | null) { return items; }',
      errors: readonlyArray,
    },
    {
      code: 'function total({ items }: { items: Row[] }) { return items; }',
      output: 'function total({ items }: { items: readonly Row[] }) { return items; }',
      errors: readonlyArray,
    },
    {
      code: 'interface Page { items: Row[]; }',
      output: 'interface Page { items: readonly Row[]; }',
      errors: readonlyArray,
    },
    {
      code: 'type Page = { items?: Row[] | null };',
      output: 'type Page = { items?: readonly Row[] | null };',
      errors: readonlyArray,
    },
    {
      code: 'interface Page { items: (A | B)[]; }',
      output: 'interface Page { items: readonly (A | B)[]; }',
      errors: readonlyArray,
    },
    {
      code: 'type Take = (items: Row[]) => void;',
      output: 'type Take = (items: readonly Row[]) => void;',
      errors: readonlyArray,
    },
    {
      code: 'interface Store { put(items: Row[]): void; }',
      output: 'interface Store { put(items: readonly Row[]): void; }',
      errors: readonlyArray,
    },
    {
      code: 'class Box { constructor(private items: Row[]) {} }',
      output: 'class Box { constructor(private items: readonly Row[]) {} }',
      errors: readonlyArray,
    },
  ],
});

const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../no-handwritten-wire-shape');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const handWritten = [{ messageId: 'handWritten' }];

ruleTester.run('no-handwritten-wire-shape', rule, {
  valid: [
    { code: 'interface Track { readonly id: string; readonly title: string; }' },
    { code: 'interface Props { trackCount: number; onPress: () => void }' },
    { code: "type Wire = Pick<Schemas['TrackDTO'], 'duration_seconds' | 'added_at'>;" },
    { code: "type Wire = Record<'track_id', string>;" },
    { code: 'const row = { track_id: "a", added_at: "now" };' },
    {
      code: "export interface components { readonly schemas: { readonly TrackDTO: { readonly added_at: string; readonly 'track_number'?: number } } }",
    },
    {
      code: 'export interface paths { readonly get: { readonly query: { readonly code_challenge: string } } }',
    },
    { code: 'interface SharedShape12 { readonly external_id: string }' },
  ],
  invalid: [
    { code: 'interface Track { readonly added_at: string }', errors: handWritten },
    { code: 'type Track = { readonly duration_seconds: number | null };', errors: handWritten },
    { code: "interface Track { readonly 'added_at': string }", errors: handWritten },
    {
      code: 'interface Page { readonly head: { readonly has_more: boolean } }',
      errors: handWritten,
    },
    { code: 'interface Props { readonly track_count: number }', errors: handWritten },
    {
      code: 'interface SharedShape { readonly external_id: string }',
      errors: handWritten,
    },
    {
      code: 'interface Components { readonly added_at: string }',
      errors: handWritten,
    },
  ],
});

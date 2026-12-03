const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../no-type-assertions');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const cast = [{ messageId: 'cast' }];

const BRAND_HOME = `
declare const trackIdBrand: unique symbol;
export type TrackId = string & { readonly [trackIdBrand]: true };
`;

ruleTester.run('no-type-assertions', rule, {
  valid: [
    { code: 'const kinds = ["a", "b"] as const;' },
    { code: 'const point = { x: 1 } as const;' },
    {
      code: `${BRAND_HOME}\nexport function make(value: string): TrackId { return value as TrackId; }`,
    },
    { code: `${BRAND_HOME}\nconst id = <TrackId>'t1';` },
    { code: 'const value: unknown = JSON.parse("1"); if (typeof value === "string") use(value);' },
    { code: 'const total = 1 satisfies number;' },
  ],
  invalid: [
    { code: 'const n = value as string;', errors: cast },
    { code: 'const n = value as unknown as string;', errors: [...cast, ...cast] },
    { code: 'const n = <string>value;', errors: cast },
    { code: 'const n = value as any;', errors: cast },
    {
      code: 'export type TrackId = string & { readonly brand: "x" };\nconst id = value as TrackId;',
      errors: cast,
    },
    { code: 'declare const idBrand: unique symbol;\nconst id = value as TrackId;', errors: cast },
    { code: `${BRAND_HOME}\nconst other = value as PlaylistId;`, errors: cast },
    { code: `${BRAND_HOME}\nconst list = value as TrackId[];`, errors: cast },
  ],
});

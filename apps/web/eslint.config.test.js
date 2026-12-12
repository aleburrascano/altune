import assert from 'node:assert';
import path from 'node:path';
import { describe, it } from 'node:test';
import { fileURLToPath } from 'node:url';

process.env.ESLINT_WITHOUT_TYPES = '1';

const { ESLint } = await import('eslint');

const HERE = path.dirname(fileURLToPath(import.meta.url));
const eslint = new ESLint({ cwd: HERE });

const VIEW_FILE = 'src/features/account/view/Probe.tsx';
const CORE_FILE = 'src/features/account/core/probe.ts';
const CORE_JSX_FILE = 'src/features/account/core/Probe.tsx';
const WIRING_FILE = 'src/web/wiring/probe.ts';
const TEST_FILE = 'src/features/account/__tests__/probe.test.ts';

async function messagesFor(filePath, code) {
  const [result] = await eslint.lintText(code, { filePath: path.join(HERE, filePath) });
  const fatal = result.messages.find((message) => message.fatal === true);
  if (fatal) throw new Error(`config test could not parse ${filePath}: ${fatal.message}`);
  return result.messages.filter((message) => message.severity === 2);
}

async function ruleIdsFor(filePath, code) {
  return (await messagesFor(filePath, code)).map((message) => message.ruleId);
}

describe('web eslint keeps screens away from the network layer', () => {
  it('reports an adapter import from view/', async () => {
    const code =
      "import { createAuthApi } from '@shared/auth/adapters/http/api/create';\nexport { createAuthApi };\n";

    assert.ok((await ruleIdsFor(VIEW_FILE, code)).includes('no-restricted-imports'));
  });

  it('reports createAuthClient imported from the auth door into view/', async () => {
    const code = "import { createAuthClient } from '@shared/auth';\nexport { createAuthClient };\n";

    assert.ok((await ruleIdsFor(VIEW_FILE, code)).includes('no-restricted-imports'));
  });

  it('allows view/ to read the session through the auth door', async () => {
    const code = "import { useSession } from '@shared/auth';\nexport { useSession };\n";

    assert.deepStrictEqual(await ruleIdsFor(VIEW_FILE, code), []);
  });

  it('allows the composition root to build the client', async () => {
    const code = "import { createAuthClient } from '@shared/auth';\nexport { createAuthClient };\n";

    assert.deepStrictEqual(await ruleIdsFor(WIRING_FILE, code), []);
  });
});

describe('web eslint keeps the plain parts plain', () => {
  it('reports react imported from core/', async () => {
    const code = "import { useState } from 'react';\nexport { useState };\n";

    assert.ok((await ruleIdsFor(CORE_FILE, code)).includes('no-restricted-imports'));
  });

  it('reports JSX in core/', async () => {
    const code = 'export function Probe() {\n  return <p>hi</p>;\n}\n';

    assert.ok((await ruleIdsFor(CORE_JSX_FILE, code)).includes('no-restricted-syntax'));
  });
});

describe('web eslint leaves match and sort to the server', () => {
  it('reports localeCompare', async () => {
    const code =
      'export function order(a: string, b: string): number {\n  return a.localeCompare(b);\n}\n';

    assert.ok((await ruleIdsFor(CORE_FILE, code)).includes('no-restricted-syntax'));
  });

  it('reports a sort that is not a numeric subtraction', async () => {
    const code = 'export function order(names: string[]): string[] {\n  return names.sort();\n}\n';

    assert.ok((await ruleIdsFor(CORE_FILE, code)).includes('no-restricted-syntax'));
  });
});

describe('web eslint takes colours from the tokens', () => {
  for (const literal of ['#ff0000', 'rgb(0, 0, 0)', 'bg-red-500', 'text-white']) {
    it(`reports the colour ${literal}`, async () => {
      const code = `export const probe = '${literal}';\n`;

      assert.ok((await ruleIdsFor(CORE_FILE, code)).includes('no-restricted-syntax'));
    });
  }

  it('allows a layout class and a currentColor border', async () => {
    const code = "export const probe = 'flex gap-2 border border-current';\n";

    assert.deepStrictEqual(await ruleIdsFor(CORE_FILE, code), []);
  });

  it('reports an inline style attribute', async () => {
    const code = 'export function Probe() {\n  return <p style={{ margin: 0 }}>hi</p>;\n}\n';

    assert.ok((await ruleIdsFor(VIEW_FILE, code)).includes('no-restricted-syntax'));
  });
});

describe('web eslint reads the environment only in the composition root', () => {
  const code = 'export const mode = import.meta.env.MODE;\n';

  it('reports import.meta.env in a feature', async () => {
    assert.ok((await ruleIdsFor(CORE_FILE, code)).includes('no-restricted-syntax'));
  });

  it('allows it in src/web', async () => {
    assert.deepStrictEqual(await ruleIdsFor(WIRING_FILE, code), []);
  });
});

describe('web eslint keeps tests deterministic', () => {
  it('reports a real-clock wait in a test', async () => {
    const code =
      "import { it } from 'vitest';\nit('waits', () => {\n  setTimeout(() => undefined, 1);\n});\n";

    assert.ok((await ruleIdsFor(TEST_FILE, code)).includes('no-restricted-syntax'));
  });

  it('reports vi.spyOn in a test', async () => {
    const code = "import { vi } from 'vitest';\nexport const spy = vi.spyOn(console, 'warn');\n";

    assert.ok((await ruleIdsFor(TEST_FILE, code)).includes('no-restricted-properties'));
  });
});

describe('web eslint counts every control through the action wrapper', () => {
  const RULE = 'local/controls-through-actions';
  const WRAPPER_FILE = 'src/shared/actions/view/Probe.tsx';
  const rawButton = 'export const probe = <button type="button">Go</button>;\n';

  it('reports a raw button in a view', async () => {
    assert.ok((await ruleIdsFor(VIEW_FILE, rawButton)).includes(RULE));
  });

  it('reports an onClick on a plain element', async () => {
    const code = 'export const probe = <div onClick={() => undefined}>Go</div>;\n';

    assert.ok((await ruleIdsFor(VIEW_FILE, code)).includes(RULE));
  });

  it('allows the wrapper module to draw the raw button', async () => {
    assert.ok(!(await ruleIdsFor(WRAPPER_FILE, rawButton)).includes(RULE));
  });

  it('allows a view that goes through the wrapper', async () => {
    const code =
      'import { ActionButton } from \'@shared/actions\';\nexport const probe = <ActionButton action="app-shell.tab.select" onAct={() => undefined}>Go</ActionButton>;\n';

    assert.ok(!(await ruleIdsFor(VIEW_FILE, code)).includes(RULE));
  });

  it('cannot be switched off by a comment', async () => {
    const code = `/* eslint-disable local/controls-through-actions */\n${rawButton}`;

    assert.ok((await ruleIdsFor(VIEW_FILE, code)).includes(RULE));
  });
});

describe('web eslint bans Promise.race everywhere', () => {
  it('reports Promise.race', async () => {
    const code = 'export const probe = Promise.race([Promise.resolve(1)]);\n';

    assert.ok((await ruleIdsFor(CORE_FILE, code)).includes('no-restricted-syntax'));
  });
});

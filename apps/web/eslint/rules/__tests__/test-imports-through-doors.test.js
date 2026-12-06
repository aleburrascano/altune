import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { RuleTester } from 'eslint';
import { describe, it } from 'node:test';
import { parser as tsParser } from 'typescript-eslint';
import rule from '../test-imports-through-doors.js';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const client = path.resolve(__dirname, '..', '..', '..');
const featureTest = path.join(client, 'src/features/playback/__tests__/queue.test.ts');
const sharedTest = path.join(client, 'src/shared/catalog/core/__tests__/ids.test.ts');
const webTest = path.join(client, 'src/web/__tests__/wiring.test.tsx');

const at = (filename, code) => ({ code, filename });

const flagged = (filename, code, module, importPath, door) => ({
  ...at(filename, code),
  errors: [{ messageId: 'behindDoor', data: { module, path: importPath, door } }],
});

ruleTester.run('test-imports-through-doors', rule, {
  valid: [
    at(featureTest, "import { createPlayer } from '@features/playback';"),
    at(featureTest, "import { createPlayer } from '@/features/playback';"),
    at(featureTest, "import { createPlayer } from '@features/playback/index';"),
    at(featureTest, "import { trackId } from '@shared/catalog';"),
    at(featureTest, "import { fakeQueue } from './fakeQueue';"),
    at(featureTest, "import { fake } from '@features/playback/__tests__/fakes';"),
    at(featureTest, "import { signInTestUser } from '@testing/signInTestUser';"),
    at(featureTest, "import { render } from '@testing-library/react-native';"),
    at(featureTest, "import appJson from '@/../app.json';"),
    at(featureTest, "const actual = jest.requireActual('@shared/catalog');"),
    at(featureTest, "import { queue } from '@features/playback/core/queue';"),
    at(featureTest, "import { queue } from '@/features/playback/core/queue';"),
    at(featureTest, "import { queue } from '../core/queue';"),
    at(featureTest, "const { queue } = require('@features/playback/core/queue');"),
    at(sharedTest, "import { ids } from '../ids';"),
    at(sharedTest, "import { ids } from '@shared/catalog/core/ids';"),
    at(sharedTest, "import { trackId } from '@shared/catalog';"),
    at(sharedTest, "import { clamp } from '@shared/math';"),
    at(webTest, "import { App } from '@/web';"),
    at(webTest, "import { wire } from '@/web/wiring/wire';"),
    at(webTest, "import { createPlayer } from '@features/playback';"),
    at(webTest, "import { trackId } from '@shared/catalog';"),
    at(featureTest, "import type { components } from '@generated/wire.generated';"),
  ],
  invalid: [
    flagged(
      featureTest,
      "import { queue } from '@features/search/core/queue';",
      'playback',
      '@features/search/core/queue',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "import { queue } from '@/features/search/core/queue';",
      'playback',
      '@/features/search/core/queue',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "import { DetailScreen } from '@features/search';",
      'playback',
      '@features/search',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "import { ids } from '@shared/catalog/core/ids';",
      'playback',
      '@shared/catalog/core/ids',
      '@features/playback',
    ),
    flagged(featureTest, "import { App } from '@/web';", 'playback', '@/web', '@features/playback'),
    flagged(
      featureTest,
      "import { start } from '@/main';",
      'playback',
      '@/main',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "import { helper } from '@shared/catalog/__tests__/helper';",
      'playback',
      '@shared/catalog/__tests__/helper',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "export { queue } from '@features/search/core/queue';",
      'playback',
      '@features/search/core/queue',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "const m = import('@features/search/core/queue');",
      'playback',
      '@features/search/core/queue',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "const { queue } = require('@features/search/core/queue');",
      'playback',
      '@features/search/core/queue',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "const actual = jest.requireActual('@features/search/core/queue');",
      'playback',
      '@features/search/core/queue',
      '@features/playback',
    ),
    flagged(
      sharedTest,
      "import { createPlayer } from '@features/playback';",
      'catalog',
      '@features/playback',
      '@shared/catalog',
    ),
    flagged(
      webTest,
      "import { queue } from '@features/search/core/queue';",
      'web',
      '@features/search/core/queue',
      '@/web',
    ),
  ],
});

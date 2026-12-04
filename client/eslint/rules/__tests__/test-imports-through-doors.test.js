const path = require('node:path');
const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../test-imports-through-doors');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const client = path.resolve(__dirname, '..', '..', '..');
const featureTest = path.join(client, 'src/features/playback/__tests__/queue.test.ts');
const sharedTest = path.join(client, 'src/shared/catalog/core/__tests__/ids.test.ts');
const mobileTest = path.join(client, 'src/mobile/__tests__/wiring.test.tsx');
const routeTest = path.join(client, 'src/app/__tests__/route.test.tsx');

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
    at(mobileTest, "import { RootLayout } from '@/mobile';"),
    at(mobileTest, "import { wire } from '@/mobile/wiring/wire';"),
    at(mobileTest, "import { createPlayer } from '@features/playback';"),
    at(mobileTest, "import { trackId } from '@shared/catalog';"),
    at(routeTest, "import { inside } from '@features/playback/core/inside';"),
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
    flagged(
      featureTest,
      "import { RootLayout } from '@/mobile';",
      'playback',
      '@/mobile',
      '@features/playback',
    ),
    flagged(
      featureTest,
      "import Tab from '@/app/(tabs)/index';",
      'playback',
      '@/app/(tabs)/index',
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
      mobileTest,
      "import { queue } from '@features/search/core/queue';",
      'mobile',
      '@features/search/core/queue',
      '@/mobile',
    ),
  ],
});

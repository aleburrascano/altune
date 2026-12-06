import { OUTPUTS, build, stale } from './src/build.mjs';

const REGENERATE = 'npm run build';
const flags = process.argv.slice(2);
const unknown = flags.filter((flag) => flag !== '--check');

if (unknown.length > 0) {
  console.error(`design-tokens: unknown argument ${unknown.join(' ')}; the only flag is --check`);
  process.exit(2);
}

try {
  if (flags.includes('--check')) {
    const differing = await stale();
    if (differing.length > 0) {
      console.error(
        `design-tokens: ${differing.join(', ')} ${differing.length === 1 ? 'is' : 'are'} stale against packages/design-tokens/tokens. Run ${REGENERATE} in packages/design-tokens/ and commit the result.`,
      );
      process.exit(1);
    }
    console.log(`design-tokens: ${OUTPUTS.length} outputs match the tokens`);
  } else {
    await build();
    console.log(`design-tokens: wrote ${OUTPUTS.map(({ path }) => path).join(', ')}`);
  }
} catch (error) {
  console.error(`design-tokens: ${error.message}`);
  process.exit(1);
}

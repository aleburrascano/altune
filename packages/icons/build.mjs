import { OUTPUTS, build, stale } from './src/build.mjs';

const REGENERATE = 'npm run build';
const flags = process.argv.slice(2);
const unknown = flags.filter((flag) => flag !== '--check');

if (unknown.length > 0) {
  console.error(`icons: unknown argument ${unknown.join(' ')}; the only flag is --check`);
  process.exit(2);
}

try {
  if (flags.includes('--check')) {
    const differing = await stale();
    if (differing.length > 0) {
      console.error(
        `icons: ${differing.join(', ')} ${differing.length === 1 ? 'is' : 'are'} stale against packages/icons/icons.json. Run ${REGENERATE} in packages/icons/ and commit the result.`,
      );
      process.exit(1);
    }
    console.log(`icons: ${OUTPUTS.length} output matches icons.json`);
  } else {
    await build();
    console.log(`icons: wrote ${OUTPUTS.map(({ path }) => path).join(', ')}`);
  }
} catch (error) {
  console.error(`icons: ${error.message}`);
  process.exit(1);
}

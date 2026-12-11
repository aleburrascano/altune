import { OUTPUTS, build, stale, usage } from './src/build.mjs';

const REGENERATE = 'npm run build';
const FLAGS = ['--check', '--usage'];
const flags = process.argv.slice(2);
const unknown = flags.filter((flag) => !FLAGS.includes(flag));

if (unknown.length > 0 || flags.length > 1) {
  console.error(`strings: unknown argument ${unknown.join(' ')}; the flags are ${FLAGS.join(' and ')}, one at a time`);
  process.exit(2);
}

try {
  if (flags.includes('--check')) {
    const differing = await stale();
    if (differing.length > 0) {
      console.error(
        `strings: ${differing.join(', ')} ${differing.length === 1 ? 'is' : 'are'} stale against packages/strings/en. Run ${REGENERATE} in packages/strings/ and commit the result.`,
      );
      process.exit(1);
    }
    console.log(`strings: ${OUTPUTS.length} outputs match the source`);
  } else if (flags.includes('--usage')) {
    const { count, problems } = await usage();
    if (problems.length > 0) {
      console.error(`strings: ${problems.length} key(s) break the usage rule:\n${problems.join('\n')}`);
      process.exit(1);
    }
    console.log(`strings: all ${count} keys are used as declared`);
  } else {
    const count = await build();
    console.log(`strings: wrote ${count} keys to ${OUTPUTS.map(({ path }) => path).join(', ')}`);
  }
} catch (error) {
  console.error(`strings: ${error.message}`);
  process.exit(1);
}

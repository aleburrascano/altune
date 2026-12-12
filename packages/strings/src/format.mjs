import { spawnSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { homedir } from 'node:os';
import { delimiter, join } from 'node:path';

function swiftlyBin() {
  return (
    process.env.SWIFTLY_BIN_DIR ??
    join(process.env.SWIFTLY_HOME_DIR ?? join(homedir(), '.local/share/swiftly'), 'bin')
  );
}

export function formatSwift(text, configuration) {
  if (!existsSync(configuration)) {
    throw new Error(`the swift-format configuration ${configuration} does not exist`);
  }
  const env = { ...process.env, PATH: `${process.env.PATH}${delimiter}${swiftlyBin()}` };
  const run = spawnSync('swift', ['format', '--configuration', configuration], {
    input: text,
    encoding: 'utf8',
    env,
  });
  if (run.error !== undefined) {
    throw new Error(
      `swift format could not run (${run.error.message}); install the Swift toolchain with swiftly`,
    );
  }
  if (run.status !== 0) {
    throw new Error(`swift format failed:\n${run.stderr}`);
  }
  return run.stdout;
}

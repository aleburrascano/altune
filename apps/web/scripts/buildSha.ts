import { execFileSync } from 'node:child_process';

const SHA_PATTERN = /^[0-9a-f]{7,40}$/;
const SHORT_SHA_LENGTH = 12;
export const UNKNOWN_BUILD = 'dev';

type Env = Readonly<Record<string, string | undefined>>;

function shaOrNull(text: string | undefined): string | null {
  const trimmed = text?.trim().toLowerCase();
  return trimmed !== undefined && SHA_PATTERN.test(trimmed)
    ? trimmed.slice(0, SHORT_SHA_LENGTH)
    : null;
}

export function resolveBuildSha(env: Env, gitHead: () => string | undefined): string {
  return (
    shaOrNull(env['ALTUNE_BUILD_SHA']) ??
    shaOrNull(env['GITHUB_SHA']) ??
    shaOrNull(gitHead()) ??
    UNKNOWN_BUILD
  );
}

export function gitHeadOrUndefined(): string | undefined {
  try {
    return execFileSync('git', ['rev-parse', 'HEAD'], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    });
  } catch {
    return undefined;
  }
}

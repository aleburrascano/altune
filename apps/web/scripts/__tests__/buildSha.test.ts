import { describe, expect, it } from 'vitest';
import { resolveBuildSha, UNKNOWN_BUILD } from '#scripts/buildSha';

const FULL = 'c6ceffe56d1f0a9b8c7d6e5f4a3b2c1d0e9f8a7b';
const OTHER = '0123456789abcdef0123456789abcdef01234567';

function nothing(): undefined {
  return undefined;
}

describe('resolveBuildSha', () => {
  it('prefers the sha the release names, cut to 12 characters', () => {
    expect(resolveBuildSha({ ALTUNE_BUILD_SHA: FULL, GITHUB_SHA: OTHER }, () => OTHER)).toBe(
      'c6ceffe56d1f',
    );
  });

  it('falls back to the CI commit, then to the checked-out commit', () => {
    expect(resolveBuildSha({ GITHUB_SHA: OTHER }, () => FULL)).toBe('0123456789ab');
    expect(resolveBuildSha({}, () => `${FULL}\n`)).toBe('c6ceffe56d1f');
  });

  it('ignores a value that is not a commit sha', () => {
    expect(resolveBuildSha({ ALTUNE_BUILD_SHA: 'latest', GITHUB_SHA: '' }, () => FULL)).toBe(
      'c6ceffe56d1f',
    );
  });

  it('says dev when no commit can be found', () => {
    expect(resolveBuildSha({}, nothing)).toBe(UNKNOWN_BUILD);
  });
});

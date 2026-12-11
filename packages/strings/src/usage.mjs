import { PLATFORMS } from './source.mjs';

const WEB_PATH = /(?<![A-Za-z0-9_$.])strings((?:\.[A-Za-z][A-Za-z0-9]*)+)/g;
const SWIFT_PATH = /(?<![A-Za-z0-9_.])Strings((?:\.[A-Za-z][A-Za-z0-9]*)+)/g;
const MAX_SEGMENTS = 5;

function lowerFirst(segment) {
  return segment[0].toLowerCase() + segment.slice(1);
}

function keysIn(text, pattern, keys, toSegment) {
  const found = new Set();
  for (const match of text.matchAll(pattern)) {
    const segments = match[1].slice(1).split('.').map(toSegment);
    for (let length = 3; length <= Math.min(segments.length, MAX_SEGMENTS); length += 1) {
      const key = segments.slice(0, length).join('.');
      if (keys.has(key)) {
        found.add(key);
      }
    }
  }
  return found;
}

export function usedKeys(entries, files) {
  const keys = new Set(entries.map(({ key }) => key));
  const used = new Map(entries.map(({ key }) => [key, new Set()]));
  for (const { platform, text } of files) {
    const found =
      platform === 'web'
        ? keysIn(text, WEB_PATH, keys, (segment) => segment)
        : keysIn(text, SWIFT_PATH, keys, lowerFirst);
    for (const key of found) {
      used.get(key).add(platform);
    }
  }
  return used;
}

function describe(platforms) {
  return platforms.length === 0 ? 'no platform' : platforms.join(' and ');
}

export function usageProblems(entries, files) {
  const used = usedKeys(entries, files);
  const problems = [];
  for (const entry of entries) {
    const actual = PLATFORMS.filter((platform) => used.get(entry.key).has(platform));
    const wanted = entry.platforms;
    if (actual.length === 0) {
      problems.push(`${entry.key}: unused, delete it or use it on ${describe(wanted)}`);
    } else if (wanted.length === PLATFORMS.length && actual.length < PLATFORMS.length) {
      const missing = PLATFORMS.filter((platform) => !actual.includes(platform));
      problems.push(
        `${entry.key}: only ${describe(actual)} uses it; use it on ${describe(missing)}, or mark it with platforms and a why`,
      );
    } else if (wanted.length < PLATFORMS.length && actual.join() !== wanted.join()) {
      problems.push(
        `${entry.key}: marked for ${describe(wanted)} but used by ${describe(actual)}`,
      );
    }
  }
  return problems;
}

const WEB_SKIP = /(^|\/)(__tests__|generated)\/|\.test\.tsx?$/;
const IOS_SKIP = /(^|\/)(AltuneStrings|\.build|DerivedData|[A-Za-z]*Tests|Tests|[A-Za-z]*Testing)\//;

export function sourceFilter(platform, path) {
  if (platform === 'web') {
    return /\.tsx?$/.test(path) && !WEB_SKIP.test(path);
  }
  return path.endsWith('.swift') && !IOS_SKIP.test(path);
}

import type { Theme } from '@testing/contrast';
import { colorTokens, contrastRatio, generatedTokensCss } from '@testing/contrast';
import { describe, expect, it } from 'vitest';

const THEMES: readonly Theme[] = ['light', 'dark'];
const TEXT_MIN_RATIO = 4.5;
const SHAPE_MIN_RATIO = 3;
const SAME_COLOUR_RATIO = 1;
const ABOVE_ANY_RATIO = 22;
const REPORT_DECIMALS = 2;
const SURFACES = ['canvas', 'surface1', 'surface2'] as const;

const TEXT_ON_SURFACES = [
  'text-primary',
  'text-secondary',
  'accent-text',
  'danger',
  'success',
] as const;

const TEXT_ON_FILL = [
  { text: 'on-accent', fill: 'accent' },
  { text: 'canvas', fill: 'danger' },
] as const;

const tokens = colorTokens(generatedTokensCss());

function tokenValueOf(name: string, theme: Theme): string {
  const token = tokens.get(name);
  if (token === undefined) throw new Error(`design token color-${name} does not exist`);
  return token[theme];
}

function ratioOf(text: string, fill: string, theme: Theme): number {
  return contrastRatio(tokenValueOf(text, theme), tokenValueOf(fill, theme));
}

interface TextPair {
  readonly text: string;
  readonly fill: string;
}

function pairsBelow(minimum: number, pairs: readonly TextPair[]): string[] {
  return THEMES.flatMap((theme) =>
    pairs
      .map((pair) => ({ ...pair, theme, ratio: ratioOf(pair.text, pair.fill, theme) }))
      .filter((pair) => pair.ratio < minimum)
      .map(
        (pair) =>
          `${pair.text} on ${pair.fill} (${pair.theme}): ${pair.ratio.toFixed(REPORT_DECIMALS)}`,
      ),
  );
}

const DOWNLOAD_STEP_FILLS = [
  { text: 'accent-text', fill: 'border' },
  { text: 'danger', fill: 'border' },
] as const;

const USED_TEXT_PAIRS = [
  ...TEXT_ON_SURFACES.flatMap((text) => SURFACES.map((fill) => ({ text, fill }))),
  ...TEXT_ON_FILL,
];

describe('a11y: design token text colours meet the WCAG AA contrast ratio', () => {
  it('a11y: reads both themes for every colour token', () => {
    expect(tokens.size).toBeGreaterThan(0);
    for (const token of tokens.values()) {
      expect(token.light).not.toBe('');
      expect(token.dark).not.toBe('');
    }
  });

  it('a11y: measures a colour against itself as 1:1', () => {
    expect(ratioOf('canvas', 'canvas', 'light')).toBeCloseTo(SAME_COLOUR_RATIO, REPORT_DECIMALS);
  });

  it('a11y: can fail, reporting every pair in both themes when the minimum is above any ratio', () => {
    const reported = pairsBelow(ABOVE_ANY_RATIO, USED_TEXT_PAIRS);
    expect(reported).toHaveLength(USED_TEXT_PAIRS.length * THEMES.length);
  });

  it('a11y: fills the steps of a download at 3:1 or more on their track in either theme', () => {
    expect(pairsBelow(SHAPE_MIN_RATIO, DOWNLOAD_STEP_FILLS)).toEqual([]);
  });

  it('a11y: has no text pair that styles.css draws under 4.5:1 in either theme', () => {
    expect(pairsBelow(TEXT_MIN_RATIO, USED_TEXT_PAIRS)).toEqual([]);
  });
});

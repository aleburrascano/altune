import { initials } from '@shared/ui/core/initials';
import { describe, expect, it } from 'vitest';

describe('initials', () => {
  it.each([
    ['Massive Attack', 'MA'],
    ['radiohead', 'R'],
    ['Boards of Canada', 'BO'],
    ['  Björk  ', 'B'],
    ['— 15 Step', '1S'],
    ['', ''],
  ])('reads %j as %j', (name, expected) => {
    expect(initials(name)).toBe(expected);
  });
});

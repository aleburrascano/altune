import { describe, expect, it } from 'vitest';
import { webUrlOrNull } from '@features/search/core/webUrl';

describe('webUrlOrNull', () => {
  it.each([
    ['https://example.com/a.jpg', 'https://example.com/a.jpg'],
    ['javascript:alert(1)', null],
    ['not a url', null],
    ['', null],
    [null, null],
  ])('treats %s as %s', (text, expected) => {
    expect(webUrlOrNull(text)).toBe(expected);
  });
});

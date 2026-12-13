import { SEARCH_PATH, searchPath } from '@shared/routes';
import { describe, expect, it } from 'vitest';

describe('searchPath', () => {
  it('puts the query in the q parameter', () => {
    expect(searchPath('first light')).toBe('/search?q=first+light');
    expect(searchPath('Ada & Bo')).toBe('/search?q=Ada+%26+Bo');
  });

  it('is the search page itself for an empty query', () => {
    expect(searchPath('')).toBe(SEARCH_PATH);
  });
});

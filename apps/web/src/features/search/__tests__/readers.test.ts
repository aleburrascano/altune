import { acquisitionStatusOf, parseLinks } from '@features/search/adapters/http/readers';
import { foundItemFactory } from '@testing/factories';
import { describe, expect, it } from 'vitest';

describe('the links of a result', () => {
  it('keeps a web address from a known provider', () => {
    const { sources } = foundItemFactory.build({
      sources: [{ provider: 'deezer', external_id: '1', url: 'https://deezer.example/1' }],
    });

    const links = parseLinks(sources, 'sources');

    expect(links).toEqual([{ provider: 'deezer', url: 'https://deezer.example/1' }]);
  });

  it('drops an address that is not a web address', () => {
    const { sources } = foundItemFactory.build({
      sources: [{ provider: 'deezer', external_id: '1', url: 'ftp://deezer.example/1' }],
    });

    const links = parseLinks(sources, 'sources');

    expect(links).toEqual([]);
  });

  it('drops a link whose provider is unknown', () => {
    const { sources } = foundItemFactory.build({
      sources: [{ provider: 'unknown', external_id: '1', url: 'https://other.example/1' }],
    });

    const links = parseLinks(sources, 'sources');

    expect(links).toEqual([]);
  });
});

describe('the acquisition status of a result', () => {
  it.each(['pending', 'ready', 'failed'] as const)('reads %s as sent', (sent) => {
    const status = acquisitionStatusOf(sent);

    expect(status).toBe(sent);
  });

  it('is unknown for a status this client does not know', () => {
    const status = acquisitionStatusOf('archived');

    expect(status).toBe('unknown');
  });
});

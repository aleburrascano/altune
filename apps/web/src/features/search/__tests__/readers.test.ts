import {
  acquisitionStatusOf,
  optionalFields,
  ownedStatusOf,
  parseLinks,
} from '@features/search/adapters/http/readers';
import { ContractError } from '@shared/failure';
import { searchResultFactory } from '@testing/factories';
import { describe, expect, it } from 'vitest';

describe('the links of a result', () => {
  it('keeps a web address from a known provider', () => {
    const { sources } = searchResultFactory.build({
      sources: [{ provider: 'deezer', external_id: '1', url: 'https://deezer.example/1' }],
    });

    const links = parseLinks(sources, 'sources');

    expect(links).toEqual([{ provider: 'deezer', url: 'https://deezer.example/1' }]);
  });

  it('drops an address that is not a web address', () => {
    const { sources } = searchResultFactory.build({
      sources: [{ provider: 'deezer', external_id: '1', url: 'ftp://deezer.example/1' }],
    });

    const links = parseLinks(sources, 'sources');

    expect(links).toEqual([]);
  });

  it('drops a link whose provider is unknown', () => {
    const { sources } = searchResultFactory.build({
      sources: [{ provider: 'unknown', external_id: '1', url: 'https://other.example/1' }],
    });

    const links = parseLinks(sources, 'sources');

    expect(links).toEqual([]);
  });
});

describe('the owned status of a result', () => {
  it('is none when the server sent no owned track', () => {
    const { extras } = searchResultFactory.build({
      extras: { owned_acquisition_status: 'ready' },
    });

    const status = ownedStatusOf(extras, 'extras');

    expect(status).toBeNull();
  });

  it.each(['pending', 'ready', 'failed'] as const)('reads %s for an owned track', (sent) => {
    const { extras } = searchResultFactory.build({
      extras: { owned_track_id: 't1', owned_acquisition_status: sent },
    });

    const status = ownedStatusOf(extras, 'extras');

    expect(status).toBe(sent);
  });

  it('is unknown for an owned track sent without a status', () => {
    const { extras } = searchResultFactory.build({ extras: { owned_track_id: 't1' } });

    const status = ownedStatusOf(extras, 'extras');

    expect(status).toBe('unknown');
  });

  it('is unknown for a status this client does not know', () => {
    const status = acquisitionStatusOf('archived');

    expect(status).toBe('unknown');
  });
});

describe('the extras of a result', () => {
  it.each([undefined, null])('read as no fields when they are %s', (sent) => {
    const extras = optionalFields(sent, 'extras');

    expect(extras).toEqual({});
  });

  it('read the fields the server sent', () => {
    const { extras } = searchResultFactory.build({ extras: { album: 'Dawn' } });

    const read = optionalFields(extras, 'extras');

    expect(read).toEqual({ album: 'Dawn' });
  });

  it('are refused when they are not an object', () => {
    const sent = 'Dawn';

    expect(() => optionalFields(sent, 'extras')).toThrow(ContractError);
  });
});

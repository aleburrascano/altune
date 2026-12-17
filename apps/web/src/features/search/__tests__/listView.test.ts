import { groupView, listViewOf } from '@features/search/view/listView';
import { strings } from '@generated/strings';
import { failureReason } from '@shared/ui';
import { hitListOf, hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

describe('a list fetched from one source', () => {
  it('is loading until the list arrives', () => {
    expect(listViewOf({ status: 'pending', list: undefined, error: null })).toEqual({
      kind: 'loading',
    });
  });

  it('says the load failed, with why, when the call failed', () => {
    expect(listViewOf({ status: 'error', list: undefined, error: new Error('down') })).toEqual({
      kind: 'error',
      text: strings.search.load.failed({ reason: failureReason('unknown') }),
    });
  });

  it('shows the items, incomplete or not, with the source named', () => {
    const items = [hitOf()];

    expect(
      listViewOf({
        status: 'success',
        list: hitListOf(items, { partial: true, provider: 'musicbrainz' }),
        error: null,
      }),
    ).toEqual({
      kind: 'items',
      items,
      partial: true,
      provider: strings.search.provider.musicbrainz.title,
    });
    expect(listViewOf({ status: 'success', list: hitListOf(items), error: null })).toEqual({
      kind: 'items',
      items,
      partial: false,
      provider: null,
    });
  });

  it('is pending when the source is still working and sent nothing yet', () => {
    expect(
      listViewOf({ status: 'success', list: hitListOf([], { outcome: 'pending' }), error: null }),
    ).toEqual({ kind: 'pending' });
  });

  it('says why an empty list failed, or that the source failed', () => {
    expect(
      listViewOf({
        status: 'success',
        list: hitListOf([], { outcome: 'failed', failure: 'timeout' }),
        error: null,
      }),
    ).toEqual({ kind: 'failed', text: strings.search.list.timeout.failed });
    expect(
      listViewOf({
        status: 'success',
        list: hitListOf([], { outcome: 'failed', failure: 'error' }),
        error: null,
      }),
    ).toEqual({ kind: 'failed', text: strings.search.list.source.failed });
  });

  it('is empty, with why when the server said, when the source answered nothing', () => {
    expect(listViewOf({ status: 'success', list: hitListOf([]), error: null })).toEqual({
      kind: 'empty',
      why: null,
    });
    expect(
      listViewOf({ status: 'success', list: hitListOf([], { failure: 'unserved' }), error: null }),
    ).toEqual({ kind: 'empty', why: strings.search.list.unserved.empty });
  });
});

describe('a related group', () => {
  it('shows its items as a whole list with no source', () => {
    const items = [hitOf()];

    expect(groupView(items)).toEqual({ kind: 'items', items, partial: false, provider: null });
  });
});

import type { PlaylistDetail, PlaylistPage, PlaylistsPort } from '@features/library';
import { createPlaylistEvents, libraryKeys } from '@features/library';
import { playlistsOptions } from '@features/library/core/queries';
import { ApiError } from '@shared/failure';
import type { InfiniteData } from '@tanstack/react-query';
import { InfiniteQueryObserver, QueryClient } from '@tanstack/react-query';
import type { WireFrame } from '@testing/downloadFakes';
import { serverFrameOf } from '@testing/downloadFakes';
import {
  playlistCreatedFrameFactory,
  playlistDeletedFrameFactory,
  playlistRenamedFrameFactory,
  playlistReorderedFrameFactory,
  resyncFrameFactory,
  trackAddedToPlaylistFrameFactory,
  trackRemovedFromPlaylistFrameFactory,
  tracksAddedToPlaylistFrameFactory,
  tracksRemovedFromPlaylistFrameFactory,
} from '@testing/factories';
import { flushPromises } from '@testing/flushPromises';
import { fakeLibraryPorts, playlistDetailOf, playlistOf, trackOf } from '@testing/libraryFakes';
import { describe, expect, it } from 'vitest';

const NOT_FOUND = 404;
const SERVER_ERROR = 500;
const LATEST_COUNT = 5;
const GROWN_COUNT = 3;
const PAGE = 2;

const MORNING = 'playlist-1';
const EVENING = 'playlist-2';
const RECENT = libraryKeys.playlists('', 'recent');
const BY_NAME = libraryKeys.playlists('', 'az');
const SEARCHED = libraryKeys.playlists('mor', 'recent');
const TRACKS = libraryKeys.tracks({ by: 'all' }, '', null);

function pagesOf(items: PlaylistPage['items']): InfiniteData<PlaylistPage> {
  return { pages: [{ items, total: items.length }], pageParams: [{ offset: 0 }] };
}

function setup() {
  const queries = new QueryClient({ defaultOptions: { queries: { gcTime: Infinity } } });
  const morning = playlistOf({ id: MORNING, name: 'Morning', trackCount: 2 });
  const evening = playlistOf({ id: EVENING, name: 'Evening', trackCount: 1 });
  const server = new Map<string, PlaylistDetail | Error>();
  const asked: string[] = [];
  const gate: { hold: Promise<void> | null } = { hold: null };
  const playlists: PlaylistsPort = {
    ...fakeLibraryPorts().playlists,
    detail: async (playlistId) => {
      asked.push(playlistId);
      if (gate.hold !== null) await gate.hold;
      const found = server.get(playlistId);
      if (found === undefined || found instanceof Error) throw found ?? new Error('unscripted');
      return found;
    },
  };
  const first = trackOf({ id: 'track-1' });
  const second = trackOf({ id: 'track-2' });
  const morningDetail = playlistDetailOf({ ...morning, tracks: [first, second] });
  const eveningDetail = playlistDetailOf({ ...evening, tracks: [first] });
  server.set(MORNING, morningDetail);
  server.set(EVENING, eveningDetail);
  queries.setQueryData(RECENT, pagesOf([morning, evening]));
  queries.setQueryData(BY_NAME, pagesOf([evening, morning]));
  queries.setQueryData(SEARCHED, pagesOf([morning]));
  queries.setQueryData(libraryKeys.sheetPlaylists, { items: [morning, evening], total: 2 });
  queries.setQueryData(libraryKeys.playlist(MORNING), morningDetail);
  queries.setQueryData(libraryKeys.playlist(EVENING), eveningDetail);
  queries.setQueryData(TRACKS, { pages: [], pageParams: [] });
  const events = createPlaylistEvents({ queries, playlists });

  function namesIn(key: readonly unknown[]): Record<string, string> {
    const data = queries.getQueryData<InfiniteData<PlaylistPage>>(key);
    if (data === undefined) throw new Error('that list is not cached');
    return Object.fromEntries(
      data.pages.flatMap((page) => page.items.map((item) => [item.id, item.name])),
    );
  }
  function sheetNames(): string[] {
    const sheet = queries.getQueryData<PlaylistPage>(libraryKeys.sheetPlaylists);
    if (sheet === undefined) throw new Error('the sheet list is not cached');
    return sheet.items.map((item) => item.name);
  }
  function totalIn(key: readonly unknown[]): number | undefined {
    return queries.getQueryData<InfiniteData<PlaylistPage>>(key)?.pages[0]?.total;
  }
  function stale(key: readonly unknown[]): boolean {
    return queries.getQueryState(key)?.isInvalidated === true;
  }
  function detailOf(playlistId: string): PlaylistDetail | undefined {
    return queries.getQueryData<PlaylistDetail>(libraryKeys.playlist(playlistId));
  }
  async function receive(frame: WireFrame): Promise<boolean> {
    const claimed = events.handle(serverFrameOf(frame));
    await flushPromises();
    return claimed;
  }
  return {
    queries,
    events,
    server,
    asked,
    gate,
    morningDetail,
    namesIn,
    sheetNames,
    totalIn,
    stale,
    detailOf,
    receive,
  };
}

describe('a live playlist event', () => {
  it('renames only the named playlist, and marks stale only the lists that follow the name', async () => {
    const bed = setup();
    bed.server.set(MORNING, { ...bed.morningDetail, name: 'Dawn' });

    const claimed = await bed.receive(
      playlistRenamedFrameFactory.build({ data: { playlist_id: MORNING, name: 'Dawn' } }),
    );

    expect(claimed).toBe(true);
    expect(bed.namesIn(RECENT)).toEqual({ [MORNING]: 'Dawn', [EVENING]: 'Evening' });
    expect(bed.sheetNames()).toEqual(['Dawn', 'Evening']);
    expect(bed.detailOf(MORNING)?.name).toBe('Dawn');
    expect(bed.detailOf(EVENING)?.name).toBe('Evening');
    expect(bed.stale(RECENT)).toBe(false);
    expect(bed.stale(libraryKeys.sheetPlaylists)).toBe(false);
    expect(bed.stale(BY_NAME)).toBe(true);
    expect(bed.stale(SEARCHED)).toBe(true);
    expect(bed.stale(TRACKS)).toBe(false);
    expect(bed.asked).toEqual([MORNING]);
  });

  it('leaves the cache the same when a rename arrives twice', async () => {
    const bed = setup();
    const frame = playlistRenamedFrameFactory.build({
      data: { playlist_id: MORNING, name: 'Dawn' },
    });
    bed.server.set(MORNING, { ...bed.morningDetail, name: 'Dawn' });
    await bed.receive(frame);
    bed.queries.setQueryData(BY_NAME, pagesOf([playlistOf({ id: MORNING, name: 'Dawn' })]));
    bed.queries.setQueryData(BY_NAME, pagesOf([playlistOf({ id: MORNING, name: 'Dawn' })]));

    await bed.receive(frame);

    expect(bed.namesIn(RECENT)).toEqual({ [MORNING]: 'Dawn', [EVENING]: 'Evening' });
    expect(bed.stale(BY_NAME)).toBe(false);
  });

  it('removes a deleted playlist from every list once, and not another playlist', async () => {
    const bed = setup();
    const frame = playlistDeletedFrameFactory.build({ data: { playlist_id: MORNING } });

    await bed.receive(frame);
    await bed.receive(frame);

    expect(bed.namesIn(RECENT)).toEqual({ [EVENING]: 'Evening' });
    expect(bed.totalIn(RECENT)).toBe(1);
    expect(bed.totalIn(BY_NAME)).toBe(1);
    expect(bed.detailOf(MORNING)).toBeUndefined();
    expect(bed.detailOf(EVENING)).toBeDefined();
    expect(bed.stale(RECENT)).toBe(false);
    expect(bed.stale(TRACKS)).toBe(false);
    expect(bed.asked).toEqual([]);
  });

  it('keeps a deleted playlist gone when an older event for it arrives late', async () => {
    const bed = setup();
    bed.server.set(MORNING, new ApiError(NOT_FOUND, 'gone', undefined));
    await bed.receive(playlistDeletedFrameFactory.build({ data: { playlist_id: MORNING } }));

    await bed.receive(
      playlistRenamedFrameFactory.build({ data: { playlist_id: MORNING, name: 'Dawn' } }),
    );
    await bed.receive(tracksAddedToPlaylistFrameFactory.build());

    expect(bed.namesIn(RECENT)).toEqual({ [EVENING]: 'Evening' });
    expect(bed.totalIn(RECENT)).toBe(1);
    expect(bed.stale(RECENT)).toBe(false);
    expect(bed.asked).toEqual([]);
  });

  it('forgets a playlist the server answers is gone when it reconciles', async () => {
    const bed = setup();
    bed.server.set(MORNING, new ApiError(NOT_FOUND, 'gone', undefined));

    await bed.receive(tracksAddedToPlaylistFrameFactory.build());

    expect(bed.namesIn(RECENT)).toEqual({ [EVENING]: 'Evening' });
    expect(bed.detailOf(MORNING)).toBeUndefined();
  });

  it('marks stale only the lists missing a created playlist, and leaves a row a list already holds', async () => {
    const bed = setup();
    bed.queries.setQueryData(RECENT, pagesOf([playlistOf({ id: MORNING, name: 'Newer' })]));

    await bed.receive(playlistCreatedFrameFactory.build());

    expect(bed.namesIn(RECENT)).toEqual({ [MORNING]: 'Newer' });
    expect(bed.stale(RECENT)).toBe(false);
    expect(bed.stale(BY_NAME)).toBe(false);
    expect(bed.stale(TRACKS)).toBe(false);
    expect(bed.asked).toEqual([]);

    await bed.receive(
      playlistCreatedFrameFactory.build({ data: { playlist_id: 'playlist-9', name: 'New' } }),
    );

    expect(bed.stale(RECENT)).toBe(true);
    expect(bed.stale(BY_NAME)).toBe(true);
    expect(bed.stale(TRACKS)).toBe(false);
  });

  it('reads back only the named playlist after a track is added, and shows its new count in the lists', async () => {
    const bed = setup();
    bed.server.set(MORNING, {
      ...bed.morningDetail,
      trackCount: GROWN_COUNT,
      tracks: [...bed.morningDetail.tracks, trackOf({ id: 'track-3' })],
    });

    await bed.receive(trackAddedToPlaylistFrameFactory.build());

    expect(bed.asked).toEqual([MORNING]);
    expect(bed.detailOf(MORNING)?.tracks.map((track) => track.id)).toEqual([
      'track-1',
      'track-2',
      'track-3',
    ]);
    const recent = bed.queries.getQueryData<InfiniteData<PlaylistPage>>(RECENT);
    expect(recent?.pages[0]?.items.map((item) => item.trackCount)).toEqual([GROWN_COUNT, 1]);
    expect(bed.stale(RECENT)).toBe(false);
    expect(bed.stale(TRACKS)).toBe(false);
  });

  it('still reads a playlist back for an add the open detail already shows, so the list rows follow', async () => {
    const bed = setup();
    const grown = {
      ...bed.morningDetail,
      trackCount: GROWN_COUNT,
      tracks: [...bed.morningDetail.tracks, trackOf({ id: 'track-3' })],
    };
    bed.server.set(MORNING, grown);
    bed.queries.setQueryData(libraryKeys.playlist(MORNING), grown);

    await bed.receive(trackAddedToPlaylistFrameFactory.build());

    expect(bed.asked).toEqual([MORNING]);
    const recent = bed.queries.getQueryData<InfiniteData<PlaylistPage>>(RECENT);
    expect(recent?.pages[0]?.items.map((item) => item.trackCount)).toEqual([GROWN_COUNT, 1]);
  });

  it('keeps a deleted playlist gone when a list page that was loading lands after the event', async () => {
    const queries = new QueryClient({ defaultOptions: { queries: { gcTime: Infinity } } });
    const everyone = [
      playlistOf({ id: MORNING, name: 'Morning' }),
      playlistOf({ id: EVENING, name: 'Evening' }),
      playlistOf({ id: 'playlist-3', name: 'Night' }),
    ];
    const gate: { release: () => void; hold: Promise<void> } = {
      release: () => undefined,
      hold: Promise.resolve(),
    };
    gate.hold = new Promise((resolve) => {
      gate.release = resolve;
    });
    const playlists: PlaylistsPort = {
      ...fakeLibraryPorts().playlists,
      list: async ({ offset }) => {
        if (offset > 0) await gate.hold;
        return { items: everyone.slice(offset, offset + PAGE), total: everyone.length };
      },
    };
    const events = createPlaylistEvents({ queries, playlists });
    const observer = new InfiniteQueryObserver(queries, playlistsOptions(playlists, '', 'recent'));
    const unsubscribe = observer.subscribe(() => undefined);
    await observer.refetch();
    const next = observer.fetchNextPage();
    await flushPromises();

    everyone.shift();
    events.handle(serverFrameOf(playlistDeletedFrameFactory.build()));
    gate.release();
    await next;
    await flushPromises();

    const shown = observer.getCurrentResult().data?.pages.flatMap((page) => page.items);
    expect(shown?.map((item) => item.id)).toEqual([EVENING, 'playlist-3']);
    unsubscribe();
  });

  it('takes removed tracks out of the open playlist at once, then reads it back', async () => {
    const bed = setup();
    bed.gate.hold = new Promise(() => undefined);

    await bed.receive(tracksRemovedFromPlaylistFrameFactory.build());

    expect(bed.detailOf(MORNING)?.tracks).toEqual([]);
    expect(bed.detailOf(MORNING)?.trackCount).toBe(0);
    expect(bed.detailOf(EVENING)?.tracks).toHaveLength(1);
  });

  it('removes a single removed track the same way', async () => {
    const bed = setup();
    bed.server.set(MORNING, {
      ...bed.morningDetail,
      trackCount: 1,
      tracks: [trackOf({ id: 'track-2' })],
    });

    await bed.receive(trackRemovedFromPlaylistFrameFactory.build());

    expect(bed.detailOf(MORNING)?.tracks.map((track) => track.id)).toEqual(['track-2']);
  });

  it('puts the tracks in the order the event names, and the same again changes nothing', async () => {
    const bed = setup();
    bed.server.set(MORNING, {
      ...bed.morningDetail,
      tracks: [...bed.morningDetail.tracks].reverse(),
    });
    const frame = playlistReorderedFrameFactory.build();

    await bed.receive(frame);
    const once = bed.detailOf(MORNING);
    await bed.receive(frame);

    expect(once?.tracks.map((track) => track.id)).toEqual(['track-2', 'track-1']);
    expect(bed.detailOf(MORNING)).toEqual(once);
  });

  it('leaves the order alone when the event names tracks the cache does not hold, then reads it back', async () => {
    const bed = setup();
    bed.gate.hold = new Promise(() => undefined);

    await bed.receive(
      playlistReorderedFrameFactory.build({
        data: { playlist_id: MORNING, track_ids: ['track-9', 'track-1'] },
      }),
    );

    expect(bed.detailOf(MORNING)?.tracks.map((track) => track.id)).toEqual(['track-1', 'track-2']);
  });

  it('does nothing for a playlist that no screen has loaded', async () => {
    const bed = setup();

    await bed.receive(
      tracksAddedToPlaylistFrameFactory.build({ data: { playlist_id: 'other', track_ids: [] } }),
    );

    expect(bed.asked).toEqual([]);
  });

  it('reads a burst of events for one playlist back one at a time, then once more, and keeps the last answer', async () => {
    const bed = setup();
    const release: (() => void)[] = [];
    bed.gate.hold = new Promise((resolve) => {
      release.push(resolve);
    });
    void bed.receive(trackAddedToPlaylistFrameFactory.build());
    void bed.receive(trackAddedToPlaylistFrameFactory.build());
    void bed.receive(trackAddedToPlaylistFrameFactory.build());
    bed.server.set(MORNING, { ...bed.morningDetail, trackCount: LATEST_COUNT });
    release[0]?.();
    await flushPromises();
    await flushPromises();

    expect(bed.asked).toEqual([MORNING, MORNING]);
    expect(bed.detailOf(MORNING)?.trackCount).toBe(LATEST_COUNT);
  });

  it('marks only that playlist stale when it cannot be read back', async () => {
    const bed = setup();
    bed.server.set(MORNING, new ApiError(SERVER_ERROR, 'broke', undefined));

    await bed.receive(trackAddedToPlaylistFrameFactory.build());

    expect(bed.stale(libraryKeys.playlist(MORNING))).toBe(true);
    expect(bed.stale(libraryKeys.playlist(EVENING))).toBe(false);
    expect(bed.stale(TRACKS)).toBe(false);
  });

  it('does not claim a frame it cannot read, nor one that is not a playlist event', async () => {
    const bed = setup();

    const unreadable = await bed.receive(
      playlistRenamedFrameFactory.build({ data: { playlist_id: '', name: '' } }),
    );
    const other = await bed.receive(resyncFrameFactory.build());

    expect(unreadable).toBe(false);
    expect(other).toBe(false);
  });
});

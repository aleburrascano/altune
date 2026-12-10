import { TestDetailProvider } from '@testing/fakes/search/TestDetailProvider';
import React from 'react';
import { fireEvent, render, screen } from '@testing-library/react-native';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { asTrackId } from '@shared/catalog';
import type { AlbumDetailState } from '@features/search/view/album/useDetailState';
import { ownedTrack } from '@features/search/core/ownedTrack';
import { toTrackRow } from '@features/search/core/detailRows';
import { AlbumTrackList } from '@features/search/view/album/TrackList';

function track(title: string): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'track',
    title,
    subtitle: 'Fleetwood Mac',
    image_url: null,
    confidence: 'high',
    sources: [{ provider: 'deezer', external_id: `d-${title}`, url: `https://d/${title}` }],
    extras: {},
  });
}

const DREAMS = track('Dreams');
const SONGBIRD = track('Songbird');

const pressEvent = { stopPropagation: () => {} };

function albumState(overrides: Partial<AlbumDetailState> = {}): AlbumDetailState {
  const base = baseAlbumState(overrides);
  const rowDeps = {
    ownedFor: base.ownedFor,
    isSavingInBatch: base.isSavingInBatch,
    onTrackPress: base.onTrackPress,
    onQuickSave: base.onQuickSave,
  };
  return {
    ...base,
    trackRows: base.tracks.map((t, index) =>
      toTrackRow(t, { index, fallbackKey: `local-${index}` }, rowDeps),
    ),
    moreTrackRows: base.moreTracks.map((t, index) =>
      toTrackRow(t, { index: base.tracks.length + index, fallbackKey: `more-${index}` }, rowDeps),
    ),
    ...overrides,
  };
}

function baseAlbumState(overrides: Partial<AlbumDetailState>): AlbumDetailState {
  return {
    tracks: [DREAMS],
    trackRows: [],
    moreTrackRows: [],
    facts: [],
    isLoading: false,
    isError: false,
    failure: null,
    refetch: jest.fn(),
    hasSources: true,
    moreExpanded: false,
    setMoreExpanded: jest.fn(),
    moreTracks: [],
    discoveryError: false,
    discoveryFailure: null,
    discoveryRefetch: jest.fn(),
    savingAll: false,
    isSavingInBatch: () => false,
    onTrackPress: jest.fn(),
    onQuickSave: jest.fn(),
    onSaveAll: jest.fn(),
    ownedFor: () => null,
    owned: { playable: [], unownedCount: 0, acquiringCount: 0 },
    playButton: { label: 'Play', disabled: true },
    onPlayOwned: jest.fn(),
    ...overrides,
  };
}

function libraryAlbumWithMore(overrides: Partial<AlbumDetailState> = {}): AlbumDetailState {
  return albumState({
    hasSources: false,
    moreExpanded: true,
    moreTracks: [SONGBIRD],
    ...overrides,
  });
}

const TRACKS_HEADER_TEXT = /^tracks$/i;

describe('AlbumTrackList: the Tracks header', () => {
  it.each<[string, Partial<AlbumDetailState>]>([
    ['loading', { isLoading: true, tracks: [] }],
    ['failed', { isError: true, failure: 'transient', tracks: [] }],
    ['listed', {}],
  ])('titles the list "Tracks" exactly once while %s', (_state, overrides) => {
    render(<AlbumTrackList album={albumState(overrides)} />, { wrapper: TestDetailProvider });

    expect(screen.getAllByText(TRACKS_HEADER_TEXT)).toHaveLength(1);
  });

  it('re-asks for the tracklist when Retry is tapped after a transient failure', () => {
    const album = albumState({ isError: true, failure: 'transient', tracks: [] });
    render(<AlbumTrackList album={album} />, { wrapper: TestDetailProvider });

    fireEvent.press(screen.getByTestId('detail-tracklist-retry'));

    expect(album.refetch).toHaveBeenCalledTimes(1);
  });
});

describe('AlbumTrackList: row actions', () => {
  it('opens the pressed album track, not saves it', () => {
    const album = albumState();
    render(<AlbumTrackList album={album} />, { wrapper: TestDetailProvider });

    fireEvent.press(screen.getByLabelText('Track 1: Dreams'));

    expect(album.onTrackPress).toHaveBeenCalledWith(DREAMS);
    expect(album.onQuickSave).not.toHaveBeenCalled();
  });

  it('saves the album track whose save pill is tapped, not opens it', () => {
    const album = albumState();
    render(<AlbumTrackList album={album} />, { wrapper: TestDetailProvider });

    fireEvent.press(screen.getByLabelText('Save Dreams'), pressEvent);

    expect(album.onQuickSave).toHaveBeenCalledWith(DREAMS);
    expect(album.onTrackPress).not.toHaveBeenCalled();
  });

  it('opens the pressed "More from this album" track, not saves it', () => {
    const album = libraryAlbumWithMore();
    render(<AlbumTrackList album={album} />, { wrapper: TestDetailProvider });

    fireEvent.press(screen.getByText('Songbird'));

    expect(album.onTrackPress).toHaveBeenCalledWith(SONGBIRD);
    expect(album.onQuickSave).not.toHaveBeenCalled();
  });

  it('saves the "More from this album" track whose save pill is tapped, not opens it', () => {
    const album = libraryAlbumWithMore();
    render(<AlbumTrackList album={album} />, { wrapper: TestDetailProvider });

    fireEvent.press(screen.getByLabelText('Save Songbird'), pressEvent);

    expect(album.onQuickSave).toHaveBeenCalledWith(SONGBIRD);
    expect(album.onTrackPress).not.toHaveBeenCalled();
  });

  it('shows a "More from this album" track caught in a save-all run as downloading', () => {
    render(
      <AlbumTrackList
        album={libraryAlbumWithMore({ isSavingInBatch: (t) => t.title === 'Songbird' })}
      />,
      { wrapper: TestDetailProvider },
    );

    expect(screen.getByLabelText('Songbird downloading')).toBeTruthy();
  });

  it('shows an owned "More from this album" track as in the library', () => {
    const owned = ownedTrack(asTrackId('trk-songbird'), 'ready', null);
    render(
      <AlbumTrackList
        album={libraryAlbumWithMore({ ownedFor: (t) => (t.title === 'Songbird' ? owned : null) })}
      />,
      { wrapper: TestDetailProvider },
    );

    expect(screen.getByLabelText('Songbird in library')).toBeTruthy();
  });
});

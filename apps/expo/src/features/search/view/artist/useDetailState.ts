import { useState, type Dispatch, type SetStateAction } from 'react';
import type { DiscoveryResult } from '@shared/catalog';
import { trackToDiscoveryResult } from '@shared/catalog';
import { type ContentFailure } from '@features/search/core/contentStatus';
import { type DetailRoute } from '@features/search/core/detailNavigation';
import { useOpenDetail } from '@features/search/view/detail/useNavigation';
import { type OwnedTrack, type OwnedSplit } from '@features/search/core/ownedTrack';
import { useArtistContent } from '@features/search/view/artist/useContent';
import { useArtistDiscovery } from '@features/search/view/useEntityDiscovery';
import {
  useLibraryAlbumsForArtist,
  useLibraryTracksForArtist,
} from '@features/search/view/useLibraryMatches';
import { useSaveTrack } from '@features/search/view/useSaveTrack';
import { useOwnedPlayback } from '@features/search/view/useOwnedPlayback';
import {
  toAlbumCards,
  toTrackRow,
  type AlbumCardModel,
  type TrackRowModel,
} from '@features/search/core/detailRows';

export interface ArtistViewState {
  hasSources: boolean;
  topTrackRows: readonly TrackRowModel[];
  libraryAlbumCards: readonly AlbumCardModel[];
  apiAlbumCards: readonly AlbumCardModel[];
  isLoadingTracks: boolean;
  libraryTracksComplete: boolean;
  isErrorTracks: boolean;
  tracksFailure: ContentFailure | null;
  refetchTracks: () => void;
  isLoadingAlbums: boolean;
  isErrorAlbums: boolean;
  albumsFailure: ContentFailure | null;
  refetchAlbums: () => void;
  exploreExpanded: boolean;
  setExploreExpanded: Dispatch<SetStateAction<boolean>>;
  discoveryLoading: boolean;
  discoveryError: boolean;
  discoveryRefetch: () => void;
  owned: OwnedSplit;
  playButton: { label: string; disabled: boolean };
  onPlayOwned: () => void;
}

export interface ArtistDetailState extends ArtistViewState {
  topTracks: readonly DiscoveryResult[];
  libraryAlbums: readonly DiscoveryResult[];
  apiAlbums: readonly DiscoveryResult[];
  onTrackPress: (track: DiscoveryResult) => void;
  onAlbumPress: (album: DiscoveryResult) => void;
  onQuickSave: (track: DiscoveryResult) => void;
  ownedFor: (track: DiscoveryResult) => OwnedTrack | null;
}

function discoveredSourcesOrOwn(
  artist: DiscoveryResult,
  discoverySources: DiscoveryResult['sources'],
): DiscoveryResult['sources'] {
  return discoverySources.length > 0 ? discoverySources : artist.sources;
}

type ShownTopTracks = Pick<ArtistDetailState, 'topTracks' | 'isLoadingTracks' | 'tracksFailure'>;

function libraryTopTracks(libraryTracks: readonly DiscoveryResult[]): ShownTopTracks {
  return { topTracks: libraryTracks, isLoadingTracks: false, tracksFailure: null };
}

export function useArtistDetailState(
  artist: DiscoveryResult,
  detailRoute: DetailRoute,
): ArtistDetailState {
  const openDetail = useOpenDetail(detailRoute);
  const save = useSaveTrack();
  const hasSources = artist.sources.length > 0;

  const localTracks = useLibraryTracksForArtist(artist);
  const hasLibraryTracks = localTracks.length > 0;

  const [exploreExpanded, setExploreExpanded] = useState(hasSources);

  const discoverySearch = useArtistDiscovery({
    artistName: artist.title,
    enabled: !hasSources && (exploreExpanded || hasLibraryTracks),
  });

  const effectiveSources = hasSources
    ? artist.sources
    : discoveredSourcesOrOwn(artist, discoverySearch.sources);
  const shouldFetchContent = effectiveSources.length > 0 && (hasSources || exploreExpanded);

  const {
    topTracks: apiTopTracks,
    albums: apiAlbums,
    isLoading: apiContentLoading,
    isErrorAlbums,
    tracksFailure: apiTracksFailure,
    albumsFailure,
    refetch: refetchContent,
  } = useArtistContent({
    sources: effectiveSources,
    enabled: shouldFetchContent,
  });

  const libraryTracksAsDiscovery = localTracks.map(trackToDiscoveryResult);
  const libraryAlbums = useLibraryAlbumsForArtist(artist, !hasSources);

  const { topTracks, isLoadingTracks, tracksFailure } = hasSources
    ? {
        topTracks: apiTopTracks,
        isLoadingTracks: apiContentLoading,
        tracksFailure: apiTracksFailure,
      }
    : libraryTopTracks(libraryTracksAsDiscovery);

  function onTrackPress(track: DiscoveryResult): void {
    openDetail({
      ...track,
      image_url: track.image_url ?? artist.image_url,
    });
  }

  function onAlbumPress(album: DiscoveryResult): void {
    openDetail({ ...album, subtitle: album.subtitle ?? artist.title });
  }

  const { owned, playButton, onPlayOwned, ownedFor, onQuickSave } = useOwnedPlayback(
    topTracks,
    {
      title: artist.title,
      image: artist.image_url,
      enrich: (track) => ({
        ...track,
        subtitle: track.subtitle ?? artist.title,
        image_url: track.image_url ?? artist.image_url,
      }),
      retryEntryPoint: 'artist_row',
    },
    save,
  );

  const rowDeps = { ownedFor, isSavingInBatch: () => false, onTrackPress, onQuickSave };

  return {
    hasSources,
    topTracks,
    topTrackRows: topTracks.map((track, index) =>
      toTrackRow(track, { index, fallbackKey: String(index) }, rowDeps),
    ),
    libraryAlbumCards: toAlbumCards(libraryAlbums, onAlbumPress),
    apiAlbumCards: toAlbumCards(apiAlbums, onAlbumPress),
    isLoadingTracks,
    libraryTracksComplete: localTracks.complete !== false,
    isErrorTracks: tracksFailure !== null,
    tracksFailure,
    refetchTracks: refetchContent,
    libraryAlbums,
    apiAlbums,
    isLoadingAlbums: apiContentLoading,
    isErrorAlbums,
    albumsFailure,
    refetchAlbums: refetchContent,
    exploreExpanded,
    setExploreExpanded,
    discoveryLoading: discoverySearch.isLoading,
    discoveryError: discoverySearch.isError,
    discoveryRefetch: () => {
      discoverySearch.refetch();
      refetchContent();
    },
    onTrackPress,
    onAlbumPress,
    onQuickSave,
    ownedFor,
    owned,
    playButton,
    onPlayOwned,
  };
}

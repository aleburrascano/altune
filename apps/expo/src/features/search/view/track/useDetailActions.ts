import { useDetailPlayback } from '@features/search/view/detail/Provider';
import { useState, type Dispatch, type SetStateAction } from 'react';
import type { DiscoveryResult, TrackId, FeaturedArtist, PlaybackSource } from '@shared/catalog';

import { resolveFeatured, trackExtras } from '@features/search/core/trackExtras';
import { useDetailHandoff } from '@features/search/view/detail/useHandoff';
import {
  type LateralNavHandle,
  useOpenFeaturing,
} from '@features/search/view/detail/useNavigation';
import { useOwnedTrack } from '@features/search/view/useOwnedTrack';
import { useReportWrongAlbum } from '@features/search/view/useReportWrongAlbum';
import { useSaveTrack, useTrackSave, type TrackSave } from '@features/search/view/useSaveTrack';
import { type DetailRoute } from '@features/search/core/detailNavigation';
import { isResultPlaying, resolvePlaySource } from '@features/search/core/playSource';
import { isOptimisticTrackId, toSaveInput } from '@features/search/core/saveTrack';

function releasedYear(mbYear: number | undefined, extrasYear: number | null): string | null {
  if (mbYear != null && mbYear > 0) return String(mbYear);
  return extrasYear != null ? String(extrasYear) : null;
}

interface PlayRequestInput {
  source: PlaybackSource;
  track: DiscoveryResult;
  durationSeconds: number | null | undefined;
  searchId: string | null | undefined;
}

function trackPlayIdentity(track: DiscoveryResult) {
  return { title: track.title, artist: track.subtitle ?? '', artworkUrl: track.image_url };
}

function playRequest({ source, track, durationSeconds, searchId }: PlayRequestInput) {
  return {
    source,
    ...trackPlayIdentity(track),
    durationSeconds: durationSeconds ?? undefined,
    searchId: searchId ?? undefined,
    resultSignature: track.result_signature ?? undefined,
  };
}

export interface FeaturedRowModel {
  key: string;
  name: string;
  onPress: () => void;
}

export interface TrackActionsView {
  albumName: string | null;
  albumImageUrl: string | null;
  playlistLabel: string;
  featuredRows: readonly FeaturedRowModel[];
  durationSeconds: number | null;
  year: string | null;
  source: PlaybackSource | null;
  isPreview: boolean;
  playing: boolean;
  playLabel: string;
  playLoading: boolean;
  onTogglePlay: () => void;
  save: Pick<TrackSave, 'state' | 'failure'>;
  onSave: () => void;
  resolveTrackIds: () => Promise<TrackId[]>;
  playlistSheetVisible: boolean;
  setPlaylistSheetVisible: Dispatch<SetStateAction<boolean>>;
  wrongAlbumReported: boolean;
  onReportWrongAlbum: () => void;
  onAlbumPress: () => void;
}

export interface TrackDetailActions extends TrackActionsView {
  featured: readonly FeaturedArtist[];
  onFeaturedPress: (featuredArtist: FeaturedArtist) => void;
}

interface TrackDetailActionsParams {
  picked: DiscoveryResult;
  lateralNav: LateralNavHandle;
  detailRoute: DetailRoute;
  deezerFeatured?: readonly FeaturedArtist[] | undefined;
  mbYear?: number | undefined;
}

export function useTrackDetailActions({
  picked: track,
  lateralNav,
  detailRoute,
  deezerFeatured,
  mbYear,
}: TrackDetailActionsParams): TrackDetailActions {
  const onFeaturedPress = useOpenFeaturing(detailRoute);
  const save = useSaveTrack();
  const searchId = useDetailHandoff()?.searchId;
  const [playlistSheetVisible, setPlaylistSheetVisible] = useState(false);
  const wrongAlbum = useReportWrongAlbum(track);
  const playback = useDetailPlayback();
  const te = trackExtras(track.extras);
  const owned = useOwnedTrack(te, track.identity_key);
  const trackSave = useTrackSave(track, owned);

  const albumName = te.album;
  const featured = resolveFeatured(track.extras, deezerFeatured, track.title, track.subtitle);

  const source = resolvePlaySource(te, owned);
  const playing = isResultPlaying(playback, te, owned);
  const isPreview = source?.kind === 'preview';

  const year = releasedYear(mbYear, te.year);

  function onTogglePlay(): void {
    if (playing) {
      playback.pause();
      return;
    }
    if (source === null) {
      return;
    }
    const durationSeconds = te.durationSeconds;
    void playback.play(playRequest({ source, track, durationSeconds, searchId }));
  }

  async function resolveTrackIds(): Promise<TrackId[]> {
    if (owned !== null && !isOptimisticTrackId(owned.trackId)) {
      return [owned.trackId];
    }
    const saved = await save.mutateAsync(toSaveInput(track));
    return [saved.id];
  }

  function onAlbumPress(): void {
    if (track.subtitle !== null && albumName !== null) {
      void lateralNav.navigateTo(`${albumName} ${track.subtitle}`, 'album');
    }
  }

  const idleLabel = isPreview ? 'Play preview' : 'Play';
  const playLabel = playing ? 'Pause' : idleLabel;

  return {
    albumName,
    albumImageUrl: track.image_url ?? null,
    playlistLabel: `${track.title}${track.subtitle != null ? ` — ${track.subtitle}` : ''}`,
    featured,
    featuredRows: featured.map((artist) => ({
      key: artist.mbid ?? artist.name,
      name: artist.name,
      onPress: () => onFeaturedPress(artist),
    })),
    durationSeconds: te.durationSeconds,
    year,
    source,
    isPreview,
    playing,
    playLabel,
    playLoading: playback.status === 'loading',
    onTogglePlay,
    save: { state: trackSave.state, failure: trackSave.failure },
    onSave: trackSave.onSave,
    resolveTrackIds,
    playlistSheetVisible,
    setPlaylistSheetVisible,
    wrongAlbumReported: wrongAlbum.reported,
    onReportWrongAlbum: wrongAlbum.report,
    onAlbumPress,
    onFeaturedPress,
  };
}

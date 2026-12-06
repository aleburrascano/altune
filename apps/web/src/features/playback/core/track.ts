export interface QueueTrack {
  readonly key: string;
  readonly trackId: string | null;
  readonly title: string;
  readonly artist: string;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
  readonly previewUrl: string | null;
}

export interface LibraryTrackInput {
  readonly trackId: string;
  readonly title: string;
  readonly artist: string | null;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
}

const PREVIEW_PREFIX = 'preview:';
const UNKNOWN_ARTIST = 'Unknown artist';

export function libraryQueueTrack(input: LibraryTrackInput): QueueTrack {
  return {
    key: input.trackId,
    trackId: input.trackId,
    title: input.title,
    artist: input.artist ?? UNKNOWN_ARTIST,
    artworkUrl: input.artworkUrl,
    durationSeconds: input.durationSeconds,
    previewUrl: null,
  };
}

export function previewQueueTrack(url: string, title: string): QueueTrack {
  return {
    key: `${PREVIEW_PREFIX}${url}`,
    trackId: null,
    title,
    artist: 'Preview',
    artworkUrl: null,
    durationSeconds: null,
    previewUrl: url,
  };
}

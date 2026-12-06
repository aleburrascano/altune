export interface UnreleasedAudioLink {
  readonly provider: string;
  readonly external_id: string;
  readonly url: string;
}

interface UnreleasedPlayable {
  readonly quality: string | null;
  readonly audio_links: readonly UnreleasedAudioLink[];
  readonly open_url: string | null;
  readonly open_host: string | null;
  readonly extras: Record<string, unknown>;
}

export interface UnreleasedVersion extends UnreleasedPlayable {
  readonly title: string;
  readonly label: string | null;
}

export interface UnreleasedTrack extends UnreleasedPlayable {
  readonly key: string;
  readonly title: string;
  readonly genius_id: number | null;
  readonly tracker_key: string | null;
  readonly genius_url: string | null;
  readonly quality_rank: number;
  readonly cover_url: string | null;
  readonly release_date: string | null;
  readonly has_media: boolean | null;
  readonly off_streaming: boolean;
  readonly versions: readonly UnreleasedVersion[];
  readonly best_version_title: string | null;
  readonly identity_key: string;
}

interface UnreleasedArtist {
  readonly provider: string;
  readonly external_id: string;
  readonly name: string;
}

export type UnreleasedSearchHit = UnreleasedTrack & { readonly artist: UnreleasedArtist };

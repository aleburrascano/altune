type UnreleasedAudioLink = { provider: string; external_id: string; url: string };

type UnreleasedPlayable = {
  quality: string | null;
  audio_links: UnreleasedAudioLink[];
  open_url: string | null;
  open_host: string | null;
  extras: Record<string, unknown>;
};

type UnreleasedVersion = UnreleasedPlayable & { title: string; label: string | null };

type UnreleasedArtist = { provider: string; external_id: string; name: string };

type UnreleasedIdentity = {
  key: string;
  title: string;
  artist: UnreleasedArtist;
  genius_id: number | null;
  tracker_key: string | null;
};

type UnreleasedRelease = {
  release_date: string | null;
  cover_url: string | null;
  genius_url: string | null;
  has_media: boolean | null;
  off_streaming: boolean;
  quality_rank: number;
  versions: UnreleasedVersion[];
  best_version_title: string | null;
};

export type UnreleasedSearchHit = UnreleasedIdentity & UnreleasedRelease & UnreleasedPlayable;

export type UnreleasedSearchResponse = { items: UnreleasedSearchHit[] };

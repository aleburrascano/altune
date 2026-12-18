import type { SearchProviderOutcome } from '@features/search/core/resultPage';
import { strings } from '@generated/strings';

export type ContentFailure =
  | 'unserved'
  | 'timeout'
  | 'rate_limited'
  | 'circuit_open'
  | 'error'
  | 'unknown';

export const UNKNOWN_PROVIDER = 'unknown';

export const KNOWN_PROVIDERS = [
  'deezer',
  'musicbrainz',
  'soundcloud',
  'itunes',
  'theaudiodb',
  'discogs',
  'youtube',
  'applemusic',
  'spotify',
  'wikidata',
  'coverartarchive',
  'fanart',
  'genius',
  'ytmusic',
] as const;

type KnownProvider = (typeof KNOWN_PROVIDERS)[number];

const NAMES: Readonly<Record<KnownProvider, string>> = {
  deezer: strings.search.provider.deezer.title,
  musicbrainz: strings.search.provider.musicbrainz.title,
  soundcloud: strings.search.provider.soundcloud.title,
  itunes: strings.search.provider.itunes.title,
  theaudiodb: strings.search.provider.theaudiodb.title,
  discogs: strings.search.provider.discogs.title,
  youtube: strings.search.provider.youtube.title,
  applemusic: strings.search.provider.applemusic.title,
  spotify: strings.search.provider.spotify.title,
  wikidata: strings.search.provider.wikidata.title,
  coverartarchive: strings.search.provider.coverartarchive.title,
  fanart: strings.search.provider.fanart.title,
  genius: strings.search.provider.genius.title,
  ytmusic: strings.search.provider.ytmusic.title,
};

export function isKnownProvider(provider: string): provider is KnownProvider {
  return KNOWN_PROVIDERS.some((known) => known === provider);
}

export function providerName(provider: string): string {
  return isKnownProvider(provider) ? NAMES[provider] : provider;
}

export function providerNote({ provider, status }: SearchProviderOutcome): string | null {
  const name = providerName(provider);
  switch (status) {
    case 'ok':
      return null;
    case 'timeout':
      return strings.search.provider.timeout.failed({ provider: name });
    case 'error':
      return strings.search.provider.error.failed({ provider: name });
    case 'rate_limited':
      return strings.search.provider.rateLimited.failed({ provider: name });
    case 'circuit_open':
      return strings.search.provider.circuitOpen.failed({ provider: name });
    case 'pending':
      return strings.search.provider.pending.status({ provider: name });
    case 'unknown':
      return strings.search.provider.unknown.failed({ provider: name });
  }
}

export function failureText(failure: ContentFailure | null): string | null {
  switch (failure) {
    case 'unserved':
      return strings.search.list.unserved.empty;
    case 'timeout':
      return strings.search.list.timeout.failed;
    case 'rate_limited':
      return strings.search.list.rateLimited.failed;
    case 'circuit_open':
      return strings.search.list.circuitOpen.failed;
    case 'error':
    case 'unknown':
    case null:
      return null;
  }
}

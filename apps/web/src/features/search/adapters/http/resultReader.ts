import {
  hitKindOf,
  optionalFields,
  ownedStatusOf,
  parseFeaturedArtist,
  parseLinks,
  parseSource,
} from '@features/search/adapters/http/readers';
import type { Hit, HitDetails, RecordType } from '@features/search/core/hit';
import type { Fields } from '@shared/apiClient';
import {
  fieldsOf,
  flagOrNull,
  listOrNone,
  numberOrNull,
  oneOf,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

const RECORD_TYPES: readonly RecordType[] = ['album', 'single', 'ep', 'compilation', 'unknown'];

function parseDetails(extras: Fields, at: string): HitDetails {
  return {
    disambiguation: textOrNull(extras.disambiguation, `${at}.disambiguation`),
    composer: textOrNull(extras.composer, `${at}.composer`),
    copyright: textOrNull(extras.copyright, `${at}.copyright`),
    discNumber: numberOrNull(extras.disc_number, `${at}.disc_number`),
    recordLabel: textOrNull(extras.record_label, `${at}.record_label`),
    releaseDate: textOrNull(extras.release_date, `${at}.release_date`),
    secondaryTypes: textOrNull(extras.secondary_types, `${at}.secondary_types`),
    tags: textOrNull(extras.mb_tags, `${at}.mb_tags`),
    area: textOrNull(extras.area, `${at}.area`),
    artistType: textOrNull(extras.artist_type, `${at}.artist_type`),
    bio: textOrNull(extras.bio, `${at}.bio`),
    fanCount: numberOrNull(extras.nb_fan, `${at}.nb_fan`),
  };
}

export function parseHit(value: unknown, at: string): Hit {
  const fields = fieldsOf(value, at);
  const extras = optionalFields(fields.extras, `${at}.extras`);
  const extraAt = `${at}.extras`;
  return {
    kind: hitKindOf(fields.kind),
    title: textOf(fields.title, `${at}.title`),
    subtitle: textOrNull(fields.subtitle, `${at}.subtitle`),
    imageUrl: webUrlOrNull(textOrNull(fields.image_url, `${at}.image_url`)),
    identityKey: textOrNull(fields.identity_key, `${at}.identity_key`),
    favoriteKey: textOrNull(fields.favorite_key, `${at}.favorite_key`) ?? '',
    sources: listOrNone(fields.sources, `${at}.sources`, parseSource),
    year: numberOrNull(extras.year, `${extraAt}.year`),
    durationSeconds: numberOrNull(extras.duration, `${extraAt}.duration`),
    explicit: flagOrNull(extras.explicit, `${extraAt}.explicit`),
    album: textOrNull(extras.album, `${extraAt}.album`),
    isrc: textOrNull(extras.isrc, `${extraAt}.isrc`),
    genre: textOrNull(extras.genre, `${extraAt}.genre`),
    mbid: textOrNull(extras.mbid, `${extraAt}.mbid`),
    trackNumber: numberOrNull(extras.track_number, `${extraAt}.track_number`),
    previewUrl: webUrlOrNull(textOrNull(extras.preview_url, `${extraAt}.preview_url`)),
    featuredArtists: listOrNone(
      extras.featured_artists,
      `${extraAt}.featured_artists`,
      parseFeaturedArtist,
    ),
    links: parseLinks(fields.sources, `${at}.sources`),
    details: parseDetails(extras, extraAt),
    hasLyrics: flagOrNull(extras.has_lyrics, `${extraAt}.has_lyrics`) ?? false,
    inLibrary: extras.source === 'library',
    collapsedArtists: listOrNone(
      extras.collapsed_artists,
      `${extraAt}.collapsed_artists`,
      (value, collapsedAt) => fieldsOf(value, collapsedAt),
    ).length,
    trackCount: numberOrNull(extras.track_count, `${extraAt}.track_count`),
    recordType: oneOf(extras.record_type, RECORD_TYPES, 'unknown'),
    ownedTrackId: textOrNull(extras.owned_track_id, `${extraAt}.owned_track_id`),
    ownedStatus: ownedStatusOf(extras, extraAt),
    ownedCount: numberOrNull(extras.owned_count, `${extraAt}.owned_count`),
    resultSignature: textOrNull(fields.result_signature, `${at}.result_signature`),
    confidence: textOrNull(fields.confidence, `${at}.confidence`),
  };
}

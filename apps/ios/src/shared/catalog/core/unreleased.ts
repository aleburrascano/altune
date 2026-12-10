import type { Override, Present, WireSchemas } from '@shared/wire';

export type UnreleasedAudioLink = Override<WireSchemas['AudioLinkDTO'], 'provider', string>;

type VersionDto = WireSchemas['UnreleasedVersionDTO'];
type VersionText = 'label' | 'quality' | 'open_url' | 'open_host';

export type UnreleasedVersion = Override<
  Override<
    Override<Present<VersionDto, VersionText | 'audio_links'>, VersionText, string | null>,
    'audio_links',
    readonly UnreleasedAudioLink[]
  >,
  'extras',
  Record<string, unknown>
>;

type ItemDto = WireSchemas['UnreleasedItemDTO'];
type ItemText = 'open_url' | 'open_host' | 'best_version_title';

type UnreleasedItem = Override<
  Override<
    Override<Present<ItemDto, ItemText | 'versions'>, ItemText, string | null>,
    'audio_links',
    readonly UnreleasedAudioLink[]
  >,
  'versions',
  readonly UnreleasedVersion[]
>;

export type UnreleasedTrack = Override<UnreleasedItem, 'extras', Record<string, unknown>> & {
  readonly key: string;
};

export type UnreleasedSearchHit = UnreleasedTrack & {
  readonly artist: Override<WireSchemas['UnreleasedArtistDTO'], 'provider', string>;
};

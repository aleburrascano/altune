import type { ReactNode } from 'react';
import { Text, Tappable } from '@shared/ui';
import type { LateralNavHandle } from '@features/search/view/detail/useNavigation';

import { sharedStyles } from '@features/search/view/detailStyles';

interface SecondaryLineArgs {
  isArtist: boolean;
  artist: string | null;
  credit: string | null;
  lateralNav: LateralNavHandle;
}

export function secondaryLine({
  isArtist,
  artist,
  credit,
  lateralNav,
}: SecondaryLineArgs): ReactNode {
  if (isArtist || artist === null) {
    return null;
  }

  return (
    <Tappable
      action="search.detail.artist_link.open"
      testID="detail-artist-link"
      onPress={() => void lateralNav.navigateTo(artist, 'artist')}
      disabled={lateralNav.state === 'searching'}
      accessibilityRole="link"
      accessibilityLabel={`View artist ${artist}`}
      accessibilityHint="Opens artist detail"
      style={({ pressed }) => (pressed ? sharedStyles.pressed : null)}
    >
      <Text variant="body" tone="accent" numberOfLines={1}>
        {credit ?? artist}
      </Text>
    </Tappable>
  );
}

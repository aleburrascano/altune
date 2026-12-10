import { Image } from 'expo-image';

import { radius as radiusTokens } from '@shared/ui/core/theme/tokens';
import { ARTWORK_PLACEHOLDER } from '@shared/ui/view/primitives/artworkPlaceholder';
import { useTheme } from '@shared/ui/view/theme/useTheme';

export interface ArtworkProps {
  uri: string | null;
  size?: number;
  radius?: number;
  accessibilityLabel?: string;
}

const DEFAULT_ARTWORK_SIZE = 56;

function artworkSource(uri: string | null) {
  return uri != null ? { uri } : ARTWORK_PLACEHOLDER;
}

export function Artwork({
  uri,
  size = DEFAULT_ARTWORK_SIZE,
  radius = radiusTokens.md,
  accessibilityLabel,
}: ArtworkProps) {
  const theme = useTheme();
  return (
    <Image
      key={uri ?? 'placeholder'}
      testID="artwork"
      source={artworkSource(uri)}
      placeholder={ARTWORK_PLACEHOLDER}
      style={{
        width: size,
        height: size,
        borderRadius: radius,
        backgroundColor: theme.color.surface2,
      }}
      contentFit="cover"
      transition={150}
      {...(accessibilityLabel != null ? { accessibilityLabel } : undefined)}
    />
  );
}

import type { ReactElement } from 'react';
import { Heart } from 'lucide-react-native';

import type { FavoriteTarget } from '@features/search/core/favorites';
import { tapFeedback, IconButton, useTheme } from '@shared/ui';
import { useFavorites } from '@features/search/view/useFavorites';

const DEFAULT_ICON_SIZE = 18;

export interface FavoriteButtonProps {
  target: FavoriteTarget;
  testID?: string;
  size?: number;
}

export function FavoriteButton({
  target,
  testID,
  size = DEFAULT_ICON_SIZE,
}: FavoriteButtonProps): ReactElement {
  const theme = useTheme();
  const favorites = useFavorites();
  const saved = favorites.isFavorite(target);

  return (
    <IconButton
      {...(testID != null && { testID })}
      action="favorites.toggle"
      icon={Heart}
      size={size}
      color={saved ? theme.color.accent : theme.color.textTertiary}
      onPress={() => {
        tapFeedback();
        favorites.toggle(target);
      }}
      accessibilityLabel={saved ? `Unfavorite ${target.title}` : `Favorite ${target.title}`}
    />
  );
}

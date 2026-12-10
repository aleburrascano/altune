import type { ReactElement } from 'react';
import { Heart } from 'lucide-react-native';

import { toFavoriteTarget } from '@features/search/core/favorites';
import type { FavoriteModel } from '@features/search/core/resultRow';
import { tapFeedback, IconButton, useTheme } from '@shared/ui';
import { useFavorites } from '@features/search/view/useFavorites';

const DEFAULT_ICON_SIZE = 18;

export interface FavoriteButtonProps {
  favorite: FavoriteModel;
  testID?: string;
  size?: number;
}

export function FavoriteButton({
  favorite,
  testID,
  size = DEFAULT_ICON_SIZE,
}: FavoriteButtonProps): ReactElement {
  const theme = useTheme();
  const favorites = useFavorites();
  const target = toFavoriteTarget(favorite);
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
      accessibilityLabel={saved ? `Unfavorite ${favorite.title}` : `Favorite ${favorite.title}`}
    />
  );
}

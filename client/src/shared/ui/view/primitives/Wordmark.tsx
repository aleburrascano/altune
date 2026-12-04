import { Text as RNText, View } from 'react-native';

import { fontFamily } from '@shared/ui/core/theme/tokens';
import { useTheme } from '@shared/ui/view/theme/useTheme';

export interface WordmarkProps {
  size?: number;
}

export function Wordmark({ size = 28 }: WordmarkProps) {
  const theme = useTheme();
  const dot = Math.max(4, Math.round(size * 0.13));
  return (
    <View
      accessibilityRole="header"
      accessibilityLabel="altune"
      style={{ flexDirection: 'row', alignItems: 'flex-end' }}
    >
      <RNText
        style={{
          fontFamily: fontFamily.displaySemiBold,
          fontSize: size,
          color: theme.color.textPrimary,
        }}
      >
        altune
      </RNText>
      <View
        style={{
          width: dot,
          height: dot,
          borderRadius: dot / 2,
          backgroundColor: theme.color.accent,
          marginLeft: 3,
          marginBottom: size * 0.2,
        }}
      />
    </View>
  );
}

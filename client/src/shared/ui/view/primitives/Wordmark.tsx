import { Text as RNText, View } from 'react-native';

import { fontFamily, halved } from '@shared/ui/core/theme/tokens';
import { useTheme } from '@shared/ui/view/theme/useTheme';

export interface WordmarkProps {
  size?: number;
}

const DEFAULT_WORDMARK_SIZE = 28;
const MIN_DOT_SIZE = 4;
const DOT_SIZE_RATIO = 0.13;
const DOT_BASELINE_LIFT_RATIO = 0.2;

export function Wordmark({ size = DEFAULT_WORDMARK_SIZE }: WordmarkProps) {
  const theme = useTheme();
  const dot = Math.max(MIN_DOT_SIZE, Math.round(size * DOT_SIZE_RATIO));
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
          borderRadius: halved(dot),
          backgroundColor: theme.color.accent,
          marginLeft: 3,
          marginBottom: size * DOT_BASELINE_LIFT_RATIO,
        }}
      />
    </View>
  );
}

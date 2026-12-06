import { ActivityIndicator, Animated, Pressable, StyleSheet } from 'react-native';
import type { StyleProp, ViewStyle } from 'react-native';

import { useTapFeedback } from '@shared/ui/view/haptics/TapFeedbackProvider';
import { usePressScale } from '@shared/ui/view/motion/useMotion';
import type { Theme } from '@shared/ui/core/theme/theme';
import { minInteractiveHeight, opacity, radius, spacing } from '@shared/ui/core/theme/tokens';
import { useTheme } from '@shared/ui/view/theme/useTheme';
import type { TrackId } from '@shared/catalog';
import { useUiTelemetry } from '@shared/telemetry';
import { tapAction } from '@shared/ui/core/telemetry/tapAction';
import { Text } from '@shared/ui/view/primitives/Text';
import type { TextTone } from '@shared/ui/view/primitives/Text';

export type ButtonVariant = 'primary' | 'secondary' | 'ghost';

export interface ButtonProps {
  action: string;
  trackId?: TrackId;
  label: string;
  onPress: () => void;
  variant?: ButtonVariant;
  disabled?: boolean;
  loading?: boolean;
  haptic?: boolean;
  testID?: string;
  style?: StyleProp<ViewStyle>;
}

function restingBackground(theme: Theme, variant: ButtonVariant): string {
  if (variant === 'primary') return theme.color.accent;
  if (variant === 'secondary') return theme.color.surface1;
  return 'transparent';
}

function pressedBackground(theme: Theme, variant: ButtonVariant): string {
  if (variant === 'primary') return theme.color.accentPressed;
  if (variant === 'secondary') return theme.color.surface2;
  return 'transparent';
}

function labelTone(variant: ButtonVariant): TextTone {
  if (variant === 'primary') {
    return 'onAccent';
  }
  if (variant === 'ghost') {
    return 'accent';
  }
  return 'primary';
}

export function Button({
  action,
  trackId,
  label,
  onPress,
  variant = 'primary',
  disabled = false,
  loading = false,
  haptic = false,
  testID,
  style,
}: ButtonProps) {
  const theme = useTheme();
  const tapFeedback = useTapFeedback();
  const { recordUserAction } = useUiTelemetry();
  const { onPressIn, onPressOut, animatedStyle } = usePressScale();
  const isDisabled = disabled || loading;

  function handlePress() {
    if (isDisabled) {
      return;
    }
    if (haptic) {
      tapFeedback();
    }
    recordUserAction(tapAction(action, trackId));
    onPress();
  }

  return (
    <Animated.View style={animatedStyle}>
      <Pressable
        testID={testID}
        onPress={handlePress}
        onPressIn={onPressIn}
        onPressOut={onPressOut}
        disabled={isDisabled}
        accessibilityRole="button"
        accessibilityState={{ disabled: isDisabled, busy: loading }}
        style={({ pressed }) => [
          styles.base,
          {
            backgroundColor: pressed
              ? pressedBackground(theme, variant)
              : restingBackground(theme, variant),
            opacity: isDisabled ? opacity.disabled : 1,
          },
          style,
        ]}
      >
        {loading ? (
          <ActivityIndicator
            color={variant === 'primary' ? theme.color.onAccent : theme.color.accent}
          />
        ) : (
          <Text variant="bodyStrong" tone={labelTone(variant)}>
            {label}
          </Text>
        )}
      </Pressable>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  base: {
    minHeight: minInteractiveHeight,
    borderRadius: radius.lg,
    paddingHorizontal: spacing.xl,
    alignItems: 'center',
    justifyContent: 'center',
    flexDirection: 'row',
  },
});

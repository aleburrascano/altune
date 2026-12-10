import type { ComponentType } from 'react';
import { Pressable } from 'react-native';

import { useTheme } from '@shared/ui/view/theme/useTheme';
import type { TrackId } from '@shared/catalog';
import { useUiTelemetry } from '@shared/telemetry';
import { tapAction } from '@shared/ui/core/telemetry/tapAction';

export interface IconButtonProps {
  action: string;
  trackId?: TrackId | undefined;
  icon: ComponentType<{ size?: number; color?: string }>;
  onPress: () => void;
  accessibilityLabel: string;
  size?: number;
  color?: string;
  disabled?: boolean;
  testID?: string;
}

const DEFAULT_ICON_SIZE = 24;

export function IconButton({
  action,
  trackId,
  icon: Icon,
  onPress,
  accessibilityLabel,
  size = DEFAULT_ICON_SIZE,
  color,
  disabled = false,
  testID,
}: IconButtonProps) {
  const theme = useTheme();
  const { recordUserAction } = useUiTelemetry();
  function handlePress() {
    if (disabled) {
      return;
    }
    recordUserAction(tapAction(action, trackId));
    onPress();
  }
  return (
    <Pressable
      testID={testID}
      onPress={handlePress}
      disabled={disabled}
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      accessibilityState={{ disabled }}
      hitSlop={12}
      style={({ pressed }) => [
        { minWidth: 44, minHeight: 44, alignItems: 'center', justifyContent: 'center' },
        pressed ? { opacity: 0.6 } : null,
      ]}
    >
      <Icon
        size={size}
        color={color ?? (disabled ? theme.color.textTertiary : theme.color.textPrimary)}
      />
    </Pressable>
  );
}

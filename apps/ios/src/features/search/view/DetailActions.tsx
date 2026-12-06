import type { ComponentType, ReactElement, ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import {
  tapFeedback,
  Tappable,
  Text,
  minInteractiveHeight,
  radius,
  spacing,
  useTheme,
} from '@shared/ui';
type Glyph = ComponentType<{ size?: number; color?: string; fill?: string }>;

export interface PrimaryAction {
  label: string;
  icon: Glyph;
  onPress: () => void;
  disabled?: boolean;
  testID?: string;
  accessibilityLabel: string;
}

interface DetailActionsProps {
  primary: PrimaryAction;
  secondary?: ReactNode;
}

export function DetailActions({ primary, secondary }: DetailActionsProps): ReactElement {
  return (
    <View style={styles.row}>
      <PrimaryPill {...primary} />
      {secondary}
    </View>
  );
}

interface PillState {
  disabled: boolean;
  pressed: boolean;
}

function pillBackground(color: ReturnType<typeof useTheme>['color'], state: PillState): string {
  if (state.disabled) return color.surface2;
  return state.pressed ? color.accentPressed : color.accent;
}

function PrimaryPill({
  label,
  icon: Icon,
  onPress,
  disabled = false,
  testID,
  accessibilityLabel,
}: PrimaryAction): ReactElement {
  const theme = useTheme();

  return (
    <Tappable
      action="search.detail.primary_action"
      testID={testID}
      onPress={() => {
        tapFeedback();
        onPress();
      }}
      disabled={disabled}
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      accessibilityState={{ disabled, busy: false }}
      style={({ pressed }) => [
        styles.pill,
        {
          backgroundColor: pillBackground(theme.color, { disabled, pressed }),
        },
      ]}
    >
      <Icon
        size={18}
        color={disabled ? theme.color.textTertiary : theme.color.onAccent}
        fill={disabled ? theme.color.textTertiary : theme.color.onAccent}
      />
      <Text variant="bodyStrong" tone={disabled ? 'tertiary' : 'onAccent'}>
        {label}
      </Text>
    </Tappable>
  );
}

interface SecondaryActionProps {
  icon: Glyph;
  onPress: () => void;
  accessibilityLabel: string;
  testID?: string;
}

export function SecondaryAction({
  icon: Icon,
  onPress,
  accessibilityLabel,
  testID,
}: SecondaryActionProps): ReactElement {
  const theme = useTheme();
  return (
    <Tappable
      action="search.detail.secondary_action"
      testID={testID}
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      style={({ pressed }) => [
        styles.circle,
        {
          borderColor: theme.color.border,
          backgroundColor: pressed ? theme.color.surface2 : theme.color.surface1,
        },
      ]}
    >
      <Icon size={20} color={theme.color.textPrimary} />
    </Tappable>
  );
}

const CIRCLE = 48;

const styles = StyleSheet.create({
  row: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm, marginTop: spacing.lg },
  pill: {
    flex: 1,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: spacing.sm,
    minHeight: minInteractiveHeight,
    paddingHorizontal: spacing.lg,
    borderRadius: radius.full,
  },
  circle: {
    width: CIRCLE,
    height: CIRCLE,
    borderRadius: radius.full,
    borderWidth: StyleSheet.hairlineWidth,
    alignItems: 'center',
    justifyContent: 'center',
    flexShrink: 0,
  },
});

import type { ReactNode } from 'react';
import { Pressable, View } from 'react-native';

import type { TapFeedback } from '@shared/ui/ports/tapFeedback';
import { useTapFeedback } from '@shared/ui/view/haptics/TapFeedbackProvider';
import { radius, spacing } from '@shared/ui/core/theme/tokens';
import { useTheme } from '@shared/ui/view/theme/useTheme';
import { PRESSED_STYLE } from '@shared/ui/view/primitives/pressedStyle';
import { Text } from '@shared/ui/view/primitives/Text';
import type { TextTone } from '@shared/ui/view/primitives/Text';
import type { TrackId } from '@shared/catalog';
import { useUiTelemetry, type UiTelemetry } from '@shared/telemetry';
import { tapAction } from '@shared/ui/core/telemetry/tapAction';

interface ChipBase {
  label: string;
  selected?: boolean;
  icon?: ReactNode;
  testID?: string;
}

export type ChipProps =
  | (ChipBase & { onPress?: undefined; action?: undefined; trackId?: undefined })
  | (ChipBase & { onPress: () => void; action: string; trackId?: TrackId });

type PressableChipProps = ChipBase & { onPress: () => void; action: string; trackId?: TrackId };

const bodyStyle = {
  flexDirection: 'row',
  alignItems: 'center',
  gap: spacing.xs,
  paddingVertical: spacing.md,
  paddingHorizontal: spacing.lg,
  borderRadius: radius.full,
  minHeight: 44,
} as const;

type ChipTheme = ReturnType<typeof useTheme>;

function selectedChipColors(theme: ChipTheme) {
  return { backgroundColor: theme.color.accent, tone: 'onAccent' as const };
}

function idleChipColors(theme: ChipTheme) {
  return { backgroundColor: theme.color.surface2, tone: 'secondary' as const };
}

interface ChipLabelProps {
  label: string;
  tone: TextTone;
}

function ChipLabel({ label, tone }: ChipLabelProps) {
  return (
    <Text variant="label" tone={tone}>
      {label}
    </Text>
  );
}

function ChipBody({ label, selected = false, icon }: ChipBase) {
  const theme = useTheme();
  const { backgroundColor, tone } = selected ? selectedChipColors(theme) : idleChipColors(theme);
  return (
    <View style={[bodyStyle, { backgroundColor }]}>
      {icon ?? null}
      <ChipLabel label={label} tone={tone} />
    </View>
  );
}

function handleChipPress(
  { onPress, action, trackId }: PressableChipProps,
  tapFeedback: TapFeedback,
  { recordUserAction }: UiTelemetry,
) {
  tapFeedback();
  recordUserAction(tapAction(action, trackId));
  onPress();
}

interface PressState {
  pressed: boolean;
}

const pressableBase = {
  accessibilityRole: 'button',
  hitSlop: 8,
  style: ({ pressed }: PressState) => (pressed ? PRESSED_STYLE : null),
} as const;

function chipPressProps(
  props: PressableChipProps,
  tapFeedback: TapFeedback,
  telemetry: UiTelemetry,
) {
  return {
    ...pressableBase,
    testID: props.testID,
    onPress: () => handleChipPress(props, tapFeedback, telemetry),
    accessibilityLabel: props.label,
    accessibilityState: { selected: props.selected ?? false },
  };
}

function PressableChip(props: PressableChipProps) {
  const tapFeedback = useTapFeedback();
  const telemetry = useUiTelemetry();
  return (
    <Pressable {...chipPressProps(props, tapFeedback, telemetry)}>
      <ChipBody {...props} />
    </Pressable>
  );
}

export function Chip(props: ChipProps) {
  if (props.onPress) {
    return <PressableChip {...props} />;
  }
  return (
    <View testID={props.testID}>
      <ChipBody {...props} />
    </View>
  );
}

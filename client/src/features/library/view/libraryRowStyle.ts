import {
  StyleSheet,
  type PressableStateCallbackType,
  type StyleProp,
  type ViewStyle,
} from 'react-native';
import { PRESSED_STYLE, spacing, type Theme, borderWidth } from '@shared/ui';

export function rowSurfaceStyle(
  theme: Theme,
  highlight: ViewStyle | null,
): (state: PressableStateCallbackType) => StyleProp<ViewStyle> {
  return ({ pressed }) => [
    styles.row,
    { borderBottomColor: theme.color.border },
    highlight,
    pressed ? PRESSED_STYLE : null,
  ];
}

const styles = StyleSheet.create({
  row: {
    paddingVertical: spacing.sm,
    paddingHorizontal: spacing.lg,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
});

interface WideRowPressableState {
  pressed: boolean;
  hovered?: boolean;
  focused?: boolean;
}

function wideRowBaseStyle(theme: Theme, state: WideRowPressableState) {
  return {
    borderBottomColor: theme.color.border,
    borderColor: state.focused === true ? theme.color.accent : 'transparent',
  };
}

interface WideRowArgs {
  theme: Theme;
  isPlaying: boolean;
  state: WideRowPressableState;
}

function wideRowHoverStyle({ theme, isPlaying, state }: WideRowArgs) {
  return [
    state.hovered === true ? { backgroundColor: theme.color.surface2 } : null,
    isPlaying ? { backgroundColor: theme.color.accentTint } : null,
    state.pressed ? PRESSED_STYLE : null,
  ];
}

function wideRowState(args: WideRowArgs): StyleProp<ViewStyle> {
  return [wideStyles.row, wideRowBaseStyle(args.theme, args.state), ...wideRowHoverStyle(args)];
}

export function libraryRowWideStyle(
  theme: Theme,
  isPlaying: boolean,
): (state: WideRowPressableState) => StyleProp<ViewStyle> {
  return (state) => wideRowState({ theme, isPlaying, state });
}

const wideStyles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    paddingVertical: spacing.sm,
    paddingHorizontal: spacing.lg,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderWidth: borderWidth.emphasis,
  },
});

export const WIDE_TRACK_COLUMNS = { artwork: 48, duration: 64, status: 96 };

import type { ReactElement, ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { ChevronDown } from 'lucide-react-native';

import { IconButton, useTheme, spacing } from '@shared/ui';

interface SheetScreenProps {
  testID?: string;
  children: ReactNode;
}

export function SheetScreen({ testID, children }: SheetScreenProps): ReactElement {
  const theme = useTheme();
  const insets = useSafeAreaInsets();
  return (
    <View
      testID={testID}
      style={[styles.container, { backgroundColor: theme.color.canvas, paddingTop: insets.top }]}
    >
      {children}
    </View>
  );
}

interface SheetHeaderProps {
  onClose: () => void;
  closeLabel: string;
  children: ReactNode;
}

export function SheetHeader({ onClose, closeLabel, children }: SheetHeaderProps): ReactElement {
  return (
    <View style={styles.header}>
      <View style={styles.leading}>
        <IconButton
          action="playback.sheet.close"
          icon={ChevronDown}
          size={28}
          onPress={onClose}
          accessibilityLabel={closeLabel}
        />
      </View>
      {children}
    </View>
  );
}

interface SheetHeaderCenterProps {
  children: ReactNode;
}

export function SheetHeaderCenter({ children }: SheetHeaderCenterProps): ReactElement {
  return <View style={styles.center}>{children}</View>;
}

interface SheetHeaderTrailingProps {
  children?: ReactNode;
}

export function SheetHeaderTrailing({ children }: SheetHeaderTrailingProps): ReactElement {
  return <View style={styles.trailing}>{children}</View>;
}

const SIDE_MIN_WIDTH = 44;

const styles = StyleSheet.create({
  container: { flex: 1 },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingHorizontal: spacing.lg,
    paddingBottom: spacing.lg,
    gap: spacing.md,
  },
  leading: { flex: 1, minWidth: SIDE_MIN_WIDTH, alignItems: 'flex-start' },
  center: { flexShrink: 1, alignItems: 'center' },
  trailing: {
    flex: 1,
    minWidth: SIDE_MIN_WIDTH,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'flex-end',
    gap: spacing.xs,
  },
});

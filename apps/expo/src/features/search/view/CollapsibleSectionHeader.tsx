import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { ChevronDown, ChevronRight } from 'lucide-react-native';

import { Tappable, Text, minInteractiveHeight, spacing, useTheme } from '@shared/ui';
import { sharedStyles } from '@features/search/view/detailStyles';

export interface CollapsibleSectionHeaderProps {
  label: string;
  expanded: boolean;
  onToggle?: () => void;
  testID?: string;
  accessibilityLabel?: string;
}

interface HeaderLabelProps {
  label: string;
}

interface HeaderChevronProps {
  expanded: boolean;
}

interface HeaderContentProps {
  label: string;
  expanded: boolean;
}

interface PressedState {
  pressed: boolean;
}

function HeaderLabel({ label }: HeaderLabelProps): ReactElement {
  return (
    <Text variant="label" tone="accent">
      {label}
    </Text>
  );
}

function HeaderChevron({ expanded }: HeaderChevronProps): ReactElement {
  const theme = useTheme();
  return expanded ? (
    <ChevronDown size={18} color={theme.color.accent} />
  ) : (
    <ChevronRight size={18} color={theme.color.accent} />
  );
}

function HeaderContent({ label, expanded }: HeaderContentProps): ReactElement {
  return (
    <>
      <HeaderLabel label={label} />
      <HeaderChevron expanded={expanded} />
    </>
  );
}

function StaticHeader({ label }: HeaderLabelProps): ReactElement {
  return (
    <View style={styles.header}>
      <HeaderLabel label={label} />
    </View>
  );
}

function headerPressableProps(props: CollapsibleSectionHeaderProps, onToggle: () => void) {
  return {
    action: 'search.detail.section.toggle',
    testID: props.testID,
    onPress: onToggle,
    accessibilityRole: 'button' as const,
    accessibilityLabel: props.accessibilityLabel,
  };
}

function pressedHeaderStyle({ pressed }: PressedState) {
  return [styles.header, pressed ? sharedStyles.pressed : null];
}

type InteractiveHeaderProps = CollapsibleSectionHeaderProps & { onToggle: () => void };

function InteractiveHeader(props: InteractiveHeaderProps): ReactElement {
  return (
    <Tappable {...headerPressableProps(props, props.onToggle)} style={pressedHeaderStyle}>
      <HeaderContent label={props.label} expanded={props.expanded} />
    </Tappable>
  );
}

export function CollapsibleSectionHeader(props: CollapsibleSectionHeaderProps): ReactElement {
  if (props.onToggle == null) {
    return <StaticHeader label={props.label} />;
  }
  return <InteractiveHeader {...props} onToggle={props.onToggle} />;
}

const styles = StyleSheet.create({
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingVertical: spacing.md,
    minHeight: minInteractiveHeight,
  },
});

import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import type { DiscoveryResult } from '@shared/catalog';
import { Tappable, Text, radius, spacing, useTheme } from '@shared/ui';
import { useDiscographyFilter } from '@features/search/view/useDiscographyFilter';
import { AlbumRail } from '@features/search/view/AlbumRail';
import { sharedStyles } from '@features/search/view/detailStyles';

interface DiscographySectionsProps {
  albums: readonly DiscoveryResult[];
  onAlbumPress: (album: DiscoveryResult) => void;
}

export function DiscographySections({
  albums,
  onAlbumPress,
}: DiscographySectionsProps): ReactElement | null {
  const filter = useDiscographyFilter(albums);

  if (filter === null) {
    return null;
  }

  const { present, active, items, capped, hasMore, select, expand } = filter;

  return (
    <View>
      <FilterChips
        groups={present}
        activeType={active.type}
        onSelect={select}
        action="search.detail.discography.select"
        testIDPrefix="detail-discography"
      />
      <AlbumRail
        items={capped}
        total={items.length}
        hasMore={hasMore}
        typeKey={active.type}
        typeLabel={active.label}
        onAlbumPress={onAlbumPress}
        onSeeAll={expand}
      />
    </View>
  );
}

export interface ChipGroup {
  type: string;
  label: string;
  count: number;
}

interface FilterChipsProps {
  groups: readonly ChipGroup[];
  activeType: string;
  onSelect: (type: string) => void;
  action: string;
  testIDPrefix: string;
  isActionPerChip?: boolean | undefined;
}

type ChipProps = Omit<FilterChipsProps, 'groups' | 'activeType'> & {
  group: ChipGroup;
  on: boolean;
};

interface PressState {
  pressed: boolean;
}

function chipStyle(theme: ReturnType<typeof useTheme>, chip: ChipProps) {
  return ({ pressed }: PressState) => [
    styles.chip,
    {
      backgroundColor: chip.on ? theme.color.accent : theme.color.surface2,
      borderColor: chip.on ? 'transparent' : theme.color.border,
    },
    pressed ? sharedStyles.pressed : null,
  ];
}

function chipPressableProps(props: ChipProps, theme: ReturnType<typeof useTheme>) {
  return {
    action: props.isActionPerChip === true ? `${props.action}.${props.group.type}` : props.action,
    testID: `${props.testIDPrefix}-${props.group.type}`,
    onPress: () => props.onSelect(props.group.type),
    accessibilityRole: 'button' as const,
    accessibilityLabel: `${props.group.label}, ${props.group.count}`,
    accessibilityState: { selected: props.on },
    style: chipStyle(theme, props),
  };
}

function Chip(props: ChipProps): ReactElement {
  const theme = useTheme();
  return (
    <Tappable {...chipPressableProps(props, theme)}>
      <Text variant="label" tone={props.on ? 'onAccent' : 'secondary'}>
        {props.group.label} {props.group.count}
      </Text>
    </Tappable>
  );
}

const MIN_GROUPS_FOR_CHIPS = 2;

function chipPropsFor(props: FilterChipsProps, group: ChipGroup): ChipProps {
  const { action, testIDPrefix, onSelect, isActionPerChip } = props;
  const on = group.type === props.activeType;
  return { group, on, onSelect, action, testIDPrefix, isActionPerChip };
}

export function FilterChips(props: FilterChipsProps): ReactElement | null {
  if (props.groups.length < MIN_GROUPS_FOR_CHIPS) return null;
  return (
    <View style={styles.chips}>
      {props.groups.map((group) => (
        <Chip key={group.type} {...chipPropsFor(props, group)} />
      ))}
    </View>
  );
}

const CHIP_MIN_HEIGHT = 36;

const styles = StyleSheet.create({
  chips: { flexDirection: 'row', gap: spacing.sm, marginBottom: spacing.md, flexWrap: 'wrap' },
  chip: {
    minHeight: CHIP_MIN_HEIGHT,
    paddingHorizontal: spacing.md,
    justifyContent: 'center',
    borderRadius: radius.full,
    borderWidth: StyleSheet.hairlineWidth,
  },
});

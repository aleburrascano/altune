import type { ReactElement } from 'react';
import { View, StyleSheet, type PressableStateCallbackType } from 'react-native';

import { ChevronRight } from 'lucide-react-native';

import { radius, spacing, useTheme, Artwork, Text, Tappable } from '@shared/ui';
import type { LateralNavHandle } from '@features/search/view/detail/useNavigation';
import type {
  FeaturedRowModel,
  TrackActionsView,
} from '@features/search/view/track/useDetailActions';
import { Section } from '@features/search/view/Section';
import { sharedStyles } from '@features/search/view/detailStyles';

interface AlbumRowProps {
  albumName: string;
  imageUri: string | null;
  searching: boolean;
  onPress: () => void;
}

function albumInteraction({ albumName, searching, onPress }: AlbumRowProps) {
  return {
    testID: 'detail-info-album',
    onPress,
    disabled: searching,
    accessibilityLabel: `View album ${albumName}`,
    accessibilityHint: 'Opens album detail',
  };
}

function AlbumRow(props: AlbumRowProps): ReactElement {
  const { albumName, imageUri } = props;
  const nav = { overline: 'ALBUM', title: albumName, imageUri, imageRadius: radius.sm };
  return <TrackNavRow nav={nav} interaction={albumInteraction(props)} />;
}

interface FeaturedRowProps {
  featuredRow: FeaturedRowModel;
}

function FeaturedRow({ featuredRow }: FeaturedRowProps): ReactElement {
  const { name, onPress } = featuredRow;
  const nav = { overline: 'FEATURING', title: name, imageUri: null, imageRadius: radius.full };
  const interaction = { onPress, accessibilityLabel: `Tracks featuring ${name}` };
  return <TrackNavRow nav={nav} interaction={interaction} />;
}

interface FeaturedRowsProps {
  featuredRows: readonly FeaturedRowModel[];
}

function FeaturedRows({ featuredRows }: FeaturedRowsProps): ReactElement {
  return (
    <View testID="detail-info-featuring">
      {featuredRows.map((row) => (
        <FeaturedRow key={row.key} featuredRow={row} />
      ))}
    </View>
  );
}

interface TrackInfoSectionProps {
  actions: Pick<TrackActionsView, 'albumName' | 'albumImageUrl' | 'featuredRows' | 'onAlbumPress'>;
  lateralNav: LateralNavHandle;
}

function albumSlot(props: AlbumRowProps | null): ReactElement | null {
  return props === null ? null : <AlbumRow {...props} />;
}

function featuredSlot(props: FeaturedRowsProps | null): ReactElement | null {
  return props === null ? null : <FeaturedRows {...props} />;
}

function albumSlotProps(props: TrackInfoSectionProps): AlbumRowProps | null {
  const { albumName, onAlbumPress } = props.actions;
  if (albumName === null) return null;
  const searching = props.lateralNav.state === 'searching';
  return { albumName, imageUri: props.actions.albumImageUrl, searching, onPress: onAlbumPress };
}

function featuredSlotProps(props: TrackInfoSectionProps): FeaturedRowsProps | null {
  const { featuredRows } = props.actions;
  if (featuredRows.length === 0) return null;
  return { featuredRows };
}

export function TrackInfoSection(props: TrackInfoSectionProps): ReactElement | null {
  const album = albumSlotProps(props);
  const featured = featuredSlotProps(props);
  return album === null && featured === null ? null : (
    <Section label="Details">
      {albumSlot(album)}
      {featuredSlot(featured)}
    </Section>
  );
}

interface TrackNavRowNav {
  overline: string;
  title: string;
  imageUri: string | null;
  imageRadius: number;
}

interface TrackNavRowInteraction {
  onPress: () => void;
  disabled?: boolean;
  testID?: string;
  accessibilityLabel: string;
  accessibilityHint?: string;
}

interface TrackNavRowProps {
  nav: TrackNavRowNav;
  interaction: TrackNavRowInteraction;
}

function pressableStyle(borderColor: string) {
  return ({ pressed }: PressableStateCallbackType) => [
    styles.navRow,
    { borderBottomColor: borderColor },
    pressed ? sharedStyles.pressed : null,
  ];
}

const NAV_ARTWORK_SIZE = 36;
const NAV_CHEVRON_SIZE = 16;

function TrackNavRow({ nav, interaction }: TrackNavRowProps): ReactElement {
  const { color } = useTheme();
  return (
    <Tappable
      action="search.detail.track_nav.open"
      {...interaction}
      accessibilityRole="link"
      style={pressableStyle(color.border)}
    >
      <Artwork uri={nav.imageUri} size={NAV_ARTWORK_SIZE} radius={nav.imageRadius} />
      <NavRowText overline={nav.overline} title={nav.title} />
      <ChevronRight size={NAV_CHEVRON_SIZE} color={color.textTertiary} />
    </Tappable>
  );
}

const overlineTextProps = { variant: 'overline', tone: 'tertiary' } as const;
const titleTextProps = { variant: 'body', numberOfLines: 1 } as const;

interface NavRowTextProps {
  overline: string;
  title: string;
}

function NavRowText({ overline, title }: NavRowTextProps): ReactElement {
  return (
    <View style={styles.navText}>
      <Text {...overlineTextProps}>{overline}</Text>
      <Text {...titleTextProps}>{title}</Text>
    </View>
  );
}

const TRACK_INFO_MIN_HEIGHT = 56;

const styles = StyleSheet.create({
  navRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    minHeight: TRACK_INFO_MIN_HEIGHT,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
  navText: { flex: 1 },
});

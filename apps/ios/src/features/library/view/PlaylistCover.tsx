import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import { Image } from 'expo-image';
import { Music } from 'lucide-react-native';

import { radius, useTheme } from '@shared/ui';

interface PlaylistCoverProps {
  artworkUrls: readonly string[];
  size: number;
}

interface CoverCellProps {
  url: string | undefined;
  half: number;
}
interface EmptyCellProps {
  half: number;
}

const HALVES = 2;
const EMPTY_ICON_SCALE = 0.3;
const EMPTY_ICON_PROPS = { strokeWidth: 1.5, style: { opacity: EMPTY_ICON_SCALE } };

function EmptyCell({ half }: EmptyCellProps): ReactElement {
  const theme = useTheme();
  const size = half * EMPTY_ICON_SCALE;
  return (
    <View style={[styles.iconCell, { width: half, height: half }]}>
      <Music size={size} color={theme.color.textTertiary} {...EMPTY_ICON_PROPS} />
    </View>
  );
}

function CellArt({ url, half }: CoverCellProps): ReactElement {
  if (url == null) return <EmptyCell half={half} />;
  return <Image source={{ uri: url }} style={{ width: half, height: half }} contentFit="cover" />;
}

function CoverCell({ url, half }: CoverCellProps): ReactElement {
  const theme = useTheme();
  const style = { width: half, height: half, backgroundColor: theme.color.surface2 };
  return (
    <View style={style}>
      <CellArt url={url} half={half} />
    </View>
  );
}

interface CoverSizeProps {
  size: number;
}

function EmptyCover({ size }: CoverSizeProps): ReactElement {
  const theme = useTheme();
  return (
    <View
      style={[
        styles.container,
        {
          width: size,
          height: size,
          borderRadius: radius.sm,
          backgroundColor: theme.color.surface2,
        },
      ]}
    >
      <Music
        size={size * EMPTY_ICON_SCALE}
        color={theme.color.textTertiary}
        {...EMPTY_ICON_PROPS}
      />
    </View>
  );
}

interface SingleCoverProps extends CoverSizeProps {
  url: string;
}

function SingleCover({ url, size }: SingleCoverProps): ReactElement {
  return (
    <View style={{ width: size, height: size, borderRadius: radius.sm, overflow: 'hidden' }}>
      <Image source={{ uri: url }} style={{ width: size, height: size }} contentFit="cover" />
    </View>
  );
}

interface SplitCoverProps extends CoverSizeProps {
  left: string;
  right: string;
}

function SplitCover({ left, right, size }: SplitCoverProps): ReactElement {
  const half = size / HALVES;
  return (
    <View
      style={[
        styles.splitContainer,
        { width: size, height: size, borderRadius: radius.sm, overflow: 'hidden' },
      ]}
    >
      <Image source={{ uri: left }} style={{ width: half, height: size }} contentFit="cover" />
      <Image source={{ uri: right }} style={{ width: half, height: size }} contentFit="cover" />
    </View>
  );
}

export function PlaylistCover({ artworkUrls, size }: PlaylistCoverProps): ReactElement {
  const urls = artworkUrls.filter(Boolean);
  const [first, second, third, fourth] = urls;

  if (first === undefined) return <EmptyCover size={size} />;
  if (second === undefined) return <SingleCover url={first} size={size} />;
  if (third === undefined) return <SplitCover left={first} right={second} size={size} />;

  const half = size / HALVES;
  const cells = [
    { id: 'top-left', url: first },
    { id: 'top-right', url: second },
    { id: 'bottom-left', url: third },
    { id: 'bottom-right', url: fourth },
  ];

  return (
    <View
      style={[
        styles.gridContainer,
        { width: size, height: size, borderRadius: radius.sm, overflow: 'hidden' },
      ]}
    >
      {cells.map(({ id, url }) => (
        <CoverCell key={id} url={url} half={half} />
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    alignItems: 'center',
    justifyContent: 'center',
  },
  splitContainer: {
    flexDirection: 'row',
  },
  gridContainer: {
    flexDirection: 'row',
    flexWrap: 'wrap',
  },
  iconCell: {
    alignItems: 'center',
    justifyContent: 'center',
  },
});

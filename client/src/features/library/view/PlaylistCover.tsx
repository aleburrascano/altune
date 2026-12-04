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

export function PlaylistCover({ artworkUrls, size }: PlaylistCoverProps): ReactElement {
  const theme = useTheme();
  const urls = artworkUrls.filter(Boolean);

  if (urls.length === 0) {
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
          size={size * 0.3}
          color={theme.color.textTertiary}
          strokeWidth={1.5}
          style={{ opacity: 0.3 }}
        />
      </View>
    );
  }

  if (urls.length === 1) {
    return (
      <View style={{ width: size, height: size, borderRadius: radius.sm, overflow: 'hidden' }}>
        <Image
          source={{ uri: urls[0]! }}
          style={{ width: size, height: size }}
          contentFit="cover"
        />
      </View>
    );
  }

  if (urls.length === 2) {
    const half = size / 2;
    return (
      <View
        style={[
          styles.splitContainer,
          { width: size, height: size, borderRadius: radius.sm, overflow: 'hidden' },
        ]}
      >
        <Image
          source={{ uri: urls[0]! }}
          style={{ width: half, height: size }}
          contentFit="cover"
        />
        <Image
          source={{ uri: urls[1]! }}
          style={{ width: half, height: size }}
          contentFit="cover"
        />
      </View>
    );
  }

  const half = size / 2;
  const cells = [
    { id: 'top-left', url: urls[0] },
    { id: 'top-right', url: urls[1] },
    { id: 'bottom-left', url: urls[2] },
    { id: 'bottom-right', url: urls[3] },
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

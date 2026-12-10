import { useRef, type ReactElement } from 'react';
import { StyleSheet, useWindowDimensions, type View } from 'react-native';
import { MoreVertical } from 'lucide-react-native';
import type { TrackId } from '@shared/catalog';
import { useTheme, Tappable, touchTarget } from '@shared/ui';
import type { MenuAnchor } from '@shared/ui';
import type { PinnedStatus } from '@features/library/core/offlineTypes';
import { PINNED_GLYPH, PINNED_GLYPH_LABEL } from '@features/library/view/pinnedGlyphs';
import { stopRowPress } from '@features/library/view/stopRowPress';
import { pinnedStatusDisplay } from '@features/library/core/pinnedStatusDisplay';

interface LibraryRowMoreButtonProps {
  trackId: TrackId;
  title: string;
  onMore: (anchor: MenuAnchor) => void;
}

export function LibraryRowMoreButton({
  trackId,
  title,
  onMore,
}: LibraryRowMoreButtonProps): ReactElement {
  const theme = useTheme();
  const buttonRef = useRef<View>(null);
  const { width: windowWidth } = useWindowDimensions();

  function openMenuAtButton(): void {
    const node = buttonRef.current;
    if (node == null) return;
    node.measureInWindow((x, y, width, height) => {
      onMore({ top: y, bottom: y + height, right: windowWidth - (x + width) });
    });
  }

  return (
    <Tappable
      action="library.row.more"
      trackId={trackId}
      ref={buttonRef}
      testID={`library-row-more-${trackId}`}
      onPress={(e) => {
        stopRowPress(e);
        openMenuAtButton();
      }}
      hitSlop={8}
      accessibilityRole="button"
      accessibilityLabel={`More options for ${title}`}
      style={styles.moreBtn}
    >
      <MoreVertical size={18} color={theme.color.textTertiary} />
    </Tappable>
  );
}

const styles = StyleSheet.create({
  moreBtn: {
    minWidth: touchTarget,
    minHeight: touchTarget,
    alignItems: 'center',
    justifyContent: 'center',
  },
});

interface LibraryRowPinnedIconProps {
  trackId: TrackId;
  status: PinnedStatus | undefined;
}

export function LibraryRowPinnedIcon({
  trackId,
  status,
}: LibraryRowPinnedIconProps): ReactElement | null {
  const theme = useTheme();
  const { icon } = pinnedStatusDisplay(status);
  if (icon === null) return null;
  const Glyph = PINNED_GLYPH[icon.kind];
  return (
    <Glyph
      testID={`${icon.testIdPrefix}-${trackId}`}
      accessibilityLabel={PINNED_GLYPH_LABEL[icon.kind]}
      size={14}
      color={theme.color[icon.color]}
    />
  );
}

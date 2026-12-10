import { type ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Button, Text, spacing } from '@shared/ui';
import type { TrackRowModel } from '@features/search/core/detailRows';
import { type ContentFailure } from '@features/search/core/contentStatus';
import { type LastBatch } from '@features/search/view/album/useSaveAll';

import { AlbumTrackRow } from '@features/search/view/album/TrackRow';
import { CollapsibleSectionHeader } from '@features/search/view/CollapsibleSectionHeader';
import { SectionError } from '@features/search/view/Section';

interface AlbumMoreTracksProps {
  rows: readonly TrackRowModel[];
  expanded: boolean;
  onToggle: () => void;
  savingAll: boolean;
  onSaveAll: () => void;
  lastBatch?: LastBatch | null | undefined;
  failure: ContentFailure | null;
  onRetry: () => void;
}

interface MoreTracksFailureProps {
  failure: ContentFailure;
  onRetry: () => void;
}

function moreTracksErrorProps(props: MoreTracksFailureProps) {
  return {
    testIDPrefix: 'detail-more-from-album',
    message: "Couldn't load more tracks.",
    onRetry: props.onRetry,
    failure: props.failure,
  };
}

function MoreTracksFailure(props: MoreTracksFailureProps): ReactElement {
  return (
    <View style={styles.moreSection}>
      <CollapsibleSectionHeader label="More from this album" expanded={false} />
      <SectionError {...moreTracksErrorProps(props)} />
    </View>
  );
}

function MoreTrackRows(props: AlbumMoreTracksProps): ReactElement[] {
  return props.rows.map((row) => <AlbumTrackRow key={row.key} row={row} />);
}

function moreSaveAllProps(props: AlbumMoreTracksProps) {
  return {
    action: 'search.detail.album.save_all_more',
    testID: 'detail-save-all-more',
    label: props.savingAll ? 'Saving…' : 'Save all',
    variant: 'secondary' as const,
    onPress: props.onSaveAll,
    disabled: props.savingAll,
    style: styles.moreSaveAll,
  };
}

interface SaveAllFailureProps {
  batch: LastBatch | null | undefined;
}

function SaveAllFailure({ batch }: SaveAllFailureProps): ReactElement | null {
  if (!batch || batch.failed === 0) return null;
  return (
    <Text variant="body" tone="danger" testID="detail-save-all-more-failed">
      {`${batch.failed} couldn't be saved`}
    </Text>
  );
}

function MoreTracksExpanded(props: AlbumMoreTracksProps): ReactElement {
  return (
    <>
      <MoreTrackRows {...props} />
      <SaveAllFailure batch={props.lastBatch} />
      <Button {...moreSaveAllProps(props)} />
    </>
  );
}

function moreTracksHeaderProps(props: AlbumMoreTracksProps) {
  return {
    label: 'More from this album',
    expanded: props.expanded,
    onToggle: props.onToggle,
    testID: 'detail-more-from-album',
    accessibilityLabel: props.expanded ? 'Collapse more tracks' : 'Show more from this album',
  };
}

function MoreTracksReady(props: AlbumMoreTracksProps): ReactElement {
  return (
    <View style={styles.moreSection}>
      <CollapsibleSectionHeader {...moreTracksHeaderProps(props)} />
      {props.expanded ? <MoreTracksExpanded {...props} /> : null}
    </View>
  );
}

export function AlbumMoreTracks(props: AlbumMoreTracksProps): ReactElement | null {
  if (props.failure !== null) {
    return <MoreTracksFailure failure={props.failure} onRetry={props.onRetry} />;
  }
  if (props.rows.length === 0) return null;
  return <MoreTracksReady {...props} />;
}

const styles = StyleSheet.create({
  moreSaveAll: { marginTop: spacing.lg },
  moreSection: { marginTop: spacing.xl },
});

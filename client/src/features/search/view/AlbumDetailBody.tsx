import { type ReactElement } from 'react';

import { View } from 'react-native';

import { Play } from 'lucide-react-native';

import { Text } from '@shared/ui';
import type { DiscoveryResult } from '@shared/catalog';
import {
  useAlbumDetailState,
  type AlbumDetailState,
} from '@features/search/view/useAlbumDetailState';
import type { DetailRoute } from '@features/search/core/detailNavigation';

import { albumYear } from '@features/search/core/formatters';
import { DetailFacts } from '@features/search/view/DetailFacts';
import { buildAlbumFacts } from '@features/search/core/buildDetailFacts';
import { AlbumTrackList } from '@features/search/view/AlbumTrackList';
import { DetailActions } from '@features/search/view/DetailActions';
import { DetailScaffold, type DetailChrome } from '@features/search/view/DetailScaffold';
import { SaveAllPill } from '@features/search/view/SaveControls';

interface AlbumDetailBodyProps {
  chrome: DetailChrome;
  picked: DiscoveryResult;
  detailRoute: DetailRoute;
  mbYear?: number;
}

function albumYearFor(discoveryResult: DiscoveryResult, mbYear?: number): string | null {
  return mbYear != null && mbYear > 0 ? String(mbYear) : albumYear(discoveryResult);
}

function albumPrimaryAction(album: AlbumDetailState) {
  return {
    label: album.playButton.label,
    icon: Play,
    onPress: album.onPlayOwned,
    disabled: album.playButton.disabled,
    testID: 'detail-album-play',
    accessibilityLabel: album.playButton.label,
  };
}

function albumSecondary(album: AlbumDetailState) {
  return (
    <SaveAllPill
      unownedCount={album.owned.unownedCount}
      saving={album.savingAll}
      onSave={album.onSaveAll}
    />
  );
}

interface SaveAllFailureProps {
  album: AlbumDetailState;
}

function SaveAllFailure({ album }: SaveAllFailureProps): ReactElement | null {
  const failed = album.lastBatch?.failed ?? 0;
  if (failed === 0) return null;
  return (
    <Text variant="body" tone="danger" testID="detail-save-all-failed">
      {`${failed} couldn't be saved`}
    </Text>
  );
}

function albumActions(album: AlbumDetailState) {
  return (
    <View>
      <DetailActions primary={albumPrimaryAction(album)} secondary={albumSecondary(album)} />
      <SaveAllFailure album={album} />
    </View>
  );
}

function albumFacts(album: AlbumDetailState, discoveryResult: DiscoveryResult, mbYear?: number) {
  return (
    <DetailFacts
      facts={buildAlbumFacts(album.tracks, albumYearFor(discoveryResult, mbYear))}
      testID="detail-album-meta"
    />
  );
}

interface ScaffoldArgs {
  album: AlbumDetailState;
  discoveryResult: DiscoveryResult;
  mbYear?: number | undefined;
}

function scaffoldContentProps({ album, discoveryResult, mbYear }: ScaffoldArgs) {
  return {
    facts: albumFacts(album, discoveryResult, mbYear),
    actions: albumActions(album),
  };
}

export function AlbumDetailBody(props: AlbumDetailBodyProps): ReactElement {
  const album = useAlbumDetailState(props.picked, props.detailRoute);
  const scaffoldProps = scaffoldContentProps({
    album,
    discoveryResult: props.picked,
    mbYear: props.mbYear,
  });
  return (
    <DetailScaffold {...props.chrome} {...scaffoldProps}>
      <AlbumTrackList album={album} />
    </DetailScaffold>
  );
}

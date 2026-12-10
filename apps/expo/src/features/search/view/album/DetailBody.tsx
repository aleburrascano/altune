import { type ReactElement } from 'react';

import { View } from 'react-native';

import { Play } from 'lucide-react-native';

import { Text } from '@shared/ui';
import {
  useAlbumDetailState,
  type AlbumViewState,
} from '@features/search/view/album/useDetailState';
import type { DetailRoute } from '@features/search/core/detailNavigation';
import { useDetailSubject } from '@features/search/view/detail/useEntity';

import { DetailFacts } from '@features/search/view/detail/Facts';
import { AlbumTrackList } from '@features/search/view/album/TrackList';
import { DetailActions } from '@features/search/view/detail/Actions';
import { DetailScaffold, type DetailChrome } from '@features/search/view/detail/Scaffold';
import { SaveAllPill } from '@features/search/view/SaveControls';

interface AlbumDetailBodyProps {
  chrome: DetailChrome;
  detailRoute: DetailRoute;
}

function albumPrimaryAction(album: AlbumViewState) {
  return {
    label: album.playButton.label,
    icon: Play,
    onPress: album.onPlayOwned,
    disabled: album.playButton.disabled,
    testID: 'detail-album-play',
    accessibilityLabel: album.playButton.label,
  };
}

function albumSecondary(album: AlbumViewState) {
  return (
    <SaveAllPill
      unownedCount={album.owned.unownedCount}
      saving={album.savingAll}
      onSave={album.onSaveAll}
    />
  );
}

interface SaveAllFailureProps {
  album: AlbumViewState;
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

function albumActions(album: AlbumViewState) {
  return (
    <View>
      <DetailActions primary={albumPrimaryAction(album)} secondary={albumSecondary(album)} />
      <SaveAllFailure album={album} />
    </View>
  );
}

function scaffoldContentProps(album: AlbumViewState) {
  return {
    facts: <DetailFacts facts={album.facts} testID="detail-album-meta" />,
    actions: albumActions(album),
  };
}

export function AlbumDetailBody(props: AlbumDetailBodyProps): ReactElement {
  const { entity, mbYear } = useDetailSubject();
  const album = useAlbumDetailState(entity, props.detailRoute, mbYear);
  return (
    <DetailScaffold {...props.chrome} {...scaffoldContentProps(album)}>
      <AlbumTrackList album={album} />
    </DetailScaffold>
  );
}

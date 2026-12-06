import { type ComponentProps, type ReactElement } from 'react';
import { View } from 'react-native';
import { ListPlus, Pause, Play } from 'lucide-react-native';

import type { DiscoveryResult, FeaturedArtist } from '@shared/catalog';
import {
  useTrackDetailActions,
  type TrackDetailActions,
} from '@features/search/view/useTrackDetailActions';
import type { LateralNavHandle } from '@features/search/view/useDetailNavigation';
import { type DetailRoute } from '@features/search/core/detailNavigation';

import {
  DetailActions,
  SecondaryAction,
  type PrimaryAction,
} from '@features/search/view/DetailActions';
import { PlaylistSheetSlot } from '@features/search/view/DetailProvider';
import { DetailFacts } from '@features/search/view/DetailFacts';
import { buildTrackFacts } from '@features/search/core/buildDetailFacts';
import { DetailScaffold, type DetailChrome } from '@features/search/view/DetailScaffold';
import { RelatedTracksSection } from '@features/search/view/RelatedTracksSection';
import { TrackInfoSection } from '@features/search/view/TrackInfoSection';
import { TrackSavePill } from '@features/search/view/SaveControls';
import { TrackStatusBanners } from '@features/search/view/TrackStatusBanners';

interface WrongAlbumMenuItem {
  label: string;
  onPress: () => void;
}

function wrongAlbumMenu(actions: TrackDetailActions): WrongAlbumMenuItem[] {
  if (actions.albumName === null) return [];
  const label = actions.wrongAlbumReported ? 'Thanks — noted' : 'Wrong album?';
  return [{ label, onPress: actions.onReportWrongAlbum }];
}

function playlistLabel(track: DiscoveryResult): string {
  return `${track.title}${track.subtitle != null ? ` — ${track.subtitle}` : ''}`;
}

interface TrackActionsProps {
  actions: TrackDetailActions;
  title: string;
}

const ADD_TO_PLAYLIST = { testID: 'detail-add-to-playlist', icon: ListPlus } as const;

function AddToPlaylistAction({ actions, title }: TrackActionsProps): ReactElement | null {
  if (actions.save.state === 'disabled') return null;
  return (
    <SecondaryAction
      {...ADD_TO_PLAYLIST}
      onPress={() => actions.setPlaylistSheetVisible(true)}
      accessibilityLabel={`Add ${title} to a playlist`}
    />
  );
}

function TrackSecondary(props: TrackActionsProps): ReactElement {
  return (
    <>
      <TrackSavePill
        save={props.actions.save.state}
        onSave={props.actions.onSave}
        title={props.title}
      />
      <AddToPlaylistAction {...props} />
    </>
  );
}

function primaryAction(actions: TrackDetailActions): PrimaryAction {
  return {
    label: actions.playLabel,
    icon: actions.playing ? Pause : Play,
    onPress: actions.onTogglePlay,
    disabled: actions.source === null || actions.playLoading,
    testID: actions.isPreview ? 'detail-preview' : 'detail-play',
    accessibilityLabel: actions.playLabel,
  };
}

function TrackPrimary(props: TrackActionsProps): ReactElement {
  const secondary = <TrackSecondary {...props} />;
  return <DetailActions primary={primaryAction(props.actions)} secondary={secondary} />;
}

interface TrackDetailBodyProps {
  chrome: DetailChrome;
  picked: DiscoveryResult;
  lateralNav: LateralNavHandle;
  detailRoute: DetailRoute;
  deezerFeatured?: readonly FeaturedArtist[];
  mbYear?: number;
}

type ScaffoldSlots = Pick<ComponentProps<typeof DetailScaffold>, 'facts' | 'menuItems' | 'actions'>;

interface ContentProps {
  props: TrackDetailBodyProps;
  actions: TrackDetailActions;
}

function TrackInfoBlock({ props, actions }: ContentProps): ReactElement {
  return (
    <>
      <TrackInfoSection track={props.picked} actions={actions} lateralNav={props.lateralNav} />
      <TrackStatusBanners saveFailure={actions.save.failure} lateralNav={props.lateralNav} />
    </>
  );
}

function TrackPlaylistSheet({ props, actions }: ContentProps): ReactElement {
  return (
    <PlaylistSheetSlot
      visible={actions.playlistSheetVisible}
      label={playlistLabel(props.picked)}
      resolveTrackIds={actions.resolveTrackIds}
      onClose={() => actions.setPlaylistSheetVisible(false)}
    />
  );
}

function TrackContent({ props, actions }: ContentProps): ReactElement {
  return (
    <View testID="detail-track-info">
      <TrackInfoBlock props={props} actions={actions} />
      <RelatedTracksSection picked={props.picked} detailRoute={props.detailRoute} />
      <TrackPlaylistSheet props={props} actions={actions} />
    </View>
  );
}

function scaffoldSlots(actions: TrackDetailActions, title: string): ScaffoldSlots {
  return {
    facts: <DetailFacts facts={buildTrackFacts(actions)} testID="detail-track-facts" />,
    menuItems: wrongAlbumMenu(actions),
    actions: <TrackPrimary actions={actions} title={title} />,
  };
}

export function TrackDetailBody(props: TrackDetailBodyProps): ReactElement {
  const actions = useTrackDetailActions(props);
  return (
    <DetailScaffold {...props.chrome} {...scaffoldSlots(actions, props.picked.title)}>
      <TrackContent props={props} actions={actions} />
    </DetailScaffold>
  );
}

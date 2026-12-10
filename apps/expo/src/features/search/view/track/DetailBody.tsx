import { type ComponentProps, type ReactElement } from 'react';
import { View } from 'react-native';
import { ListPlus, Pause, Play } from 'lucide-react-native';

import { useDetailSubject } from '@features/search/view/detail/useEntity';
import {
  useTrackDetailActions,
  type TrackActionsView,
} from '@features/search/view/track/useDetailActions';
import type { LateralNavHandle } from '@features/search/view/detail/useNavigation';
import { type DetailRoute } from '@features/search/core/detailNavigation';

import {
  DetailActions,
  SecondaryAction,
  type PrimaryAction,
} from '@features/search/view/detail/Actions';
import { PlaylistSheetSlot } from '@features/search/view/detail/Provider';
import { DetailFacts } from '@features/search/view/detail/Facts';
import { buildTrackFacts } from '@features/search/core/buildDetailFacts';
import { DetailScaffold, type DetailChrome } from '@features/search/view/detail/Scaffold';
import { RelatedTracksSection } from '@features/search/view/related/TracksSection';
import { TrackInfoSection } from '@features/search/view/track/InfoSection';
import { TrackSavePill } from '@features/search/view/SaveControls';
import { TrackStatusBanners } from '@features/search/view/track/StatusBanners';

interface WrongAlbumMenuItem {
  label: string;
  onPress: () => void;
}

function wrongAlbumMenu(actions: TrackActionsView): WrongAlbumMenuItem[] {
  if (actions.albumName === null) return [];
  const label = actions.wrongAlbumReported ? 'Thanks — noted' : 'Wrong album?';
  return [{ label, onPress: actions.onReportWrongAlbum }];
}

interface TrackActionsProps {
  actions: TrackActionsView;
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

function primaryAction(actions: TrackActionsView): PrimaryAction {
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
  lateralNav: LateralNavHandle;
  detailRoute: DetailRoute;
}

type ScaffoldSlots = Pick<ComponentProps<typeof DetailScaffold>, 'facts' | 'menuItems' | 'actions'>;

interface ContentProps {
  props: TrackDetailBodyProps;
  actions: TrackActionsView;
}

function TrackInfoBlock({ props, actions }: ContentProps): ReactElement {
  return (
    <>
      <TrackInfoSection actions={actions} lateralNav={props.lateralNav} />
      <TrackStatusBanners saveFailure={actions.save.failure} lateralNav={props.lateralNav} />
    </>
  );
}

function TrackPlaylistSheet({ actions }: Pick<ContentProps, 'actions'>): ReactElement {
  return (
    <PlaylistSheetSlot
      visible={actions.playlistSheetVisible}
      label={actions.playlistLabel}
      resolveTrackIds={actions.resolveTrackIds}
      onClose={() => actions.setPlaylistSheetVisible(false)}
    />
  );
}

function TrackContent({ props, actions }: ContentProps): ReactElement {
  return (
    <View testID="detail-track-info">
      <TrackInfoBlock props={props} actions={actions} />
      <RelatedTracksSection detailRoute={props.detailRoute} />
      <TrackPlaylistSheet actions={actions} />
    </View>
  );
}

function scaffoldSlots(actions: TrackActionsView, title: string): ScaffoldSlots {
  return {
    facts: <DetailFacts facts={buildTrackFacts(actions)} testID="detail-track-facts" />,
    menuItems: wrongAlbumMenu(actions),
    actions: <TrackPrimary actions={actions} title={title} />,
  };
}

export function TrackDetailBody(props: TrackDetailBodyProps): ReactElement {
  const { entity, deezerFeatured, mbYear } = useDetailSubject();
  const actions = useTrackDetailActions({
    picked: entity,
    lateralNav: props.lateralNav,
    detailRoute: props.detailRoute,
    deezerFeatured,
    mbYear,
  });
  return (
    <DetailScaffold {...props.chrome} {...scaffoldSlots(actions, entity.title)}>
      <TrackContent props={props} actions={actions} />
    </DetailScaffold>
  );
}

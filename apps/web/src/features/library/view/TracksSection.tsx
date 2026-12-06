import { useInfiniteQuery } from '@tanstack/react-query';
import { ActionMessages, countLabel } from '@shared/ui';
import type { LibrarySort } from '@features/library/core/libraryView';
import { loadedItems, tracksOptions } from '@features/library/core/queries';
import type { TrackScope } from '@features/library/ports/libraryPorts';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { PagedBody } from '@features/library/view/PagedBody';
import { TrackRows } from '@features/library/view/TrackRows';
import { useDeleteDanger, useTrackActions } from '@features/library/view/useTrackActions';

interface TracksSectionProps {
  scope: TrackScope;
  q: string;
  sort: LibrarySort | null;
  emptyText: string;
}

export function TracksSection({ scope, q, sort, emptyText }: TracksSectionProps) {
  const { library } = useLibraryPorts();
  const query = useInfiniteQuery(tracksOptions(library, scope, q, sort));
  const tracks = loadedItems(query.data);
  const total = query.data?.pages[0]?.total ?? 0;
  const actions = useTrackActions(tracks, useDeleteDanger());
  return (
    <div className="grid gap-3">
      <PagedBody query={query} count={tracks.length} noun="tracks" emptyText={emptyText}>
        <p className="muted" aria-live="polite">
          {countLabel(total, 'track')}
        </p>
        <TrackRows tracks={tracks} actions={actions.rows} />
      </PagedBody>
      <ActionMessages failure={actions.failure} notice={actions.notice} />
      {actions.overlay}
    </div>
  );
}

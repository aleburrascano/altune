import type { DetailRow } from '@features/library/core/details';
import { factRows, trackRows } from '@features/library/core/details';
import { trackLabel } from '@features/library/core/display';
import { trackFactsOptions } from '@features/library/core/queries';
import type { LibraryTrack } from '@features/library/core/types';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { Dialog, failureReason, Loading, RetryNotice } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';

interface DetailsSheetProps {
  track: LibraryTrack;
  onClose: () => void;
}

interface RowListProps {
  rows: readonly DetailRow[];
}

function RowList({ rows }: RowListProps) {
  return (
    <dl className="facts">
      {rows.map((row) => (
        <div key={row.key}>
          <dt>{row.label}</dt>
          <dd className="wrap">{row.value}</dd>
        </div>
      ))}
    </dl>
  );
}

interface FileFactsProps {
  trackId: string;
}

function FileFacts({ trackId }: FileFactsProps) {
  const { library } = useLibraryPorts();
  const query = useQuery(trackFactsOptions(library, trackId));
  if (query.isPending) return <Loading label={strings.library.track.details.loading.status} />;
  if (query.isError) {
    return (
      <RetryNotice
        text={strings.library.track.details.failed({
          reason: failureReason(failureKindOf(query.error)),
        })}
        action="library-browse.track-details.retry"
        error={query.error}
        onRetry={() => {
          void query.refetch();
        }}
      />
    );
  }
  if (query.data === null) {
    return <p className="muted">{strings.library.track.details.none.empty}</p>;
  }
  return <RowList rows={factRows(query.data)} />;
}

export function DetailsSheet({ track, onClose }: DetailsSheetProps) {
  return (
    <Dialog
      title={strings.library.track.details.title}
      subtitle={trackLabel(track)}
      onClose={onClose}
    >
      <RowList rows={trackRows(track)} />
      <FileFacts trackId={track.id} />
      <div className="dialog-actions">
        <ActionButton
          action="library-browse.track-details.close"
          className="btn btn-quiet"
          onAct={onClose}
        >
          {strings.library.track.details.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}

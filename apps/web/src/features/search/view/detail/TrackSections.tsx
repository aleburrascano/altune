import type { ListView } from '@features/search/core/listView';
import { groupView } from '@features/search/core/listView';
import { discSections } from '@features/search/core/releases';
import { HitListSection, ListCaptions } from '@features/search/view/hit/ListSection';
import type { RowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import type { ActionName } from '@shared/telemetry';

interface TrackSectionsProps {
  view: ListView;
  actions: RowActions;
  emptyText: string;
  retryAction: ActionName;
  onRetry: () => void;
}

export function TrackSections({
  view,
  actions,
  emptyText,
  retryAction,
  onRetry,
}: TrackSectionsProps) {
  const discs = view.kind === 'items' ? discSections(view.items) : null;
  if (view.kind !== 'items' || discs === null || discs.length <= 1) {
    return (
      <HitListSection
        title={strings.library.chip.tracks.title}
        view={view}
        emptyText={emptyText}
        actions={actions}
        retryAction={retryAction}
        onRetry={onRetry}
      />
    );
  }
  return (
    <>
      {discs.map((section, index) => (
        <HitListSection
          key={`${String(index)}:${String(section.disc)}`}
          title={
            section.disc === null
              ? strings.library.chip.tracks.title
              : strings.search.album.disc.title({ number: section.disc })
          }
          view={groupView(section.items)}
          emptyText={emptyText}
          actions={actions}
          retryAction={retryAction}
          onRetry={onRetry}
        />
      ))}
      <ListCaptions view={view} />
    </>
  );
}

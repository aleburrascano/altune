import { relatedTitle } from '@features/search/core/display';
import type { RelatedGroup } from '@features/search/core/resultPage';
import { HitList } from '@features/search/view/hit/List';
import type { RowActions } from '@features/search/view/useRowActions';

interface RelatedGroupsProps {
  groups: readonly RelatedGroup[];
  actions: RowActions;
}

export function RelatedGroups({ groups, actions }: RelatedGroupsProps) {
  return groups
    .filter((group) => group.items.length > 0)
    .map((group, index) => {
      const title = relatedTitle(group);
      return (
        <section
          key={`${group.relationship}:${group.relatedTo}:${String(index)}`}
          aria-label={title}
          className="section"
        >
          <div className="section-head">
            <h2 className="section-title">{title}</h2>
          </div>
          <HitList hits={group.items} actions={actions} />
        </section>
      );
    });
}

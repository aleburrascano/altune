import type { UnreleasedHit } from '@features/search/core/hit';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Dialog } from '@shared/ui';

interface VersionsSheetProps {
  hit: UnreleasedHit;
  onClose: () => void;
}

export function VersionsSheet({ hit, onClose }: VersionsSheetProps) {
  return (
    <Dialog title={hit.title} onClose={onClose}>
      <ul
        className="sx-versions"
        aria-label={strings.search.versions.list.label({ title: hit.title })}
      >
        {hit.versions.map((version, index) => (
          <li key={`${String(index)}:${version.title}`}>
            <div>
              <span className="ver-name ellipsis">{version.label ?? version.title}</span>
              {version.label !== null && <span className="ver-sub ellipsis">{version.title}</span>}
            </div>
            {version.quality !== null && <span className="pill">{version.quality}</span>}
          </li>
        ))}
      </ul>
      <div className="dialog-actions">
        <ActionButton action="artist-unreleased.versions.close" className="btn" onAct={onClose}>
          {strings.search.versions.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}

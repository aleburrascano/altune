import { Dialog } from '@shared/ui';
import type { UnreleasedHit } from '@features/search/core/hit';

interface VersionsSheetProps {
  hit: UnreleasedHit;
  onClose: () => void;
}

export function VersionsSheet({ hit, onClose }: VersionsSheetProps) {
  return (
    <Dialog title={hit.title} onClose={onClose}>
      <ul className="result-list" aria-label={`Versions of ${hit.title}`}>
        {hit.versions.map((version, index) => (
          <li key={`${String(index)}:${version.title}`} className="grid gap-1">
            <span>{version.label ?? version.title}</span>
            {version.quality !== null && (
              <span className="muted result-line">{version.quality}</span>
            )}
          </li>
        ))}
      </ul>
      <div className="dialog-actions">
        <button type="button" className="button" onClick={onClose}>
          Close
        </button>
      </div>
    </Dialog>
  );
}

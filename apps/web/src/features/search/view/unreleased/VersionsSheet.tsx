import { providerName } from '@features/search/core/providers';
import type { UnreleasedHit, UnreleasedVersion } from '@features/search/core/unreleased';
import { versionLine } from '@features/search/core/unreleased';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Dialog } from '@shared/ui';

interface VersionsSheetProps {
  hit: UnreleasedHit;
  onClose: () => void;
}

interface VersionLinksProps {
  version: UnreleasedVersion;
}

function VersionLinks({ version }: VersionLinksProps) {
  if (version.openUrl === null && version.audioLinks.length === 0) return null;
  return (
    <span className="ver-links">
      {version.openUrl !== null && (
        <a href={version.openUrl} target="_blank" rel="noreferrer noopener" className="link">
          {version.openHost === null
            ? strings.search.unreleased.openWeb.label({ title: version.title })
            : strings.search.versions.open.action({ host: version.openHost })}
        </a>
      )}
      {version.audioLinks.map((link) => (
        <a
          key={`${link.provider}:${link.url}`}
          href={link.url}
          target="_blank"
          rel="noreferrer noopener"
          className="link"
        >
          {strings.search.versions.listen.action({ provider: providerName(link.provider) })}
        </a>
      ))}
    </span>
  );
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
              {versionLine(version) !== null && (
                <span className="ver-sub ellipsis">{versionLine(version)}</span>
              )}
              <VersionLinks version={version} />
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

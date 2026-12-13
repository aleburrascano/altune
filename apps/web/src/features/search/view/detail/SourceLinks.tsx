import type { SourceLink } from '@features/search/core/hit';
import { providerName } from '@features/search/core/providers';
import { strings } from '@generated/strings';

interface SourceLinksProps {
  links: readonly SourceLink[];
}

export function SourceLinks({ links }: SourceLinksProps) {
  if (links.length === 0) return null;
  return (
    <p className="sx-links">
      {links.map((link) => (
        <a
          key={`${link.provider}:${link.url}`}
          href={link.url}
          target="_blank"
          rel="noreferrer noopener"
          className="link"
        >
          {strings.search.source.open.action({ provider: providerName(link.provider) })}
        </a>
      ))}
    </p>
  );
}

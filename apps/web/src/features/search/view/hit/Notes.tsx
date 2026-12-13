import type { Hit } from '@features/search/core/hit';
import { collapsedText, libraryCountText } from '@features/search/core/owned';
import { strings } from '@generated/strings';

interface HitNotesProps {
  hit: Hit;
  variant: 'line' | 'sub';
  withOwned?: boolean;
}

export function HitNotes({ hit, variant, withOwned = true }: HitNotesProps) {
  const owned = withOwned ? libraryCountText(hit) : null;
  const collapsed = collapsedText(hit);
  const Tag = variant === 'line' ? 'p' : 'span';
  const textClass = variant === 'line' ? 'hit-line owned-note' : 'sub num';
  return (
    <>
      {owned !== null && <Tag className={textClass}>{owned}</Tag>}
      {collapsed !== null && <Tag className={textClass}>{collapsed}</Tag>}
      {(hit.inLibrary || hit.hasLyrics) && (
        <Tag className="sx-marks">
          {hit.inLibrary && <span className="pill">{strings.search.mark.inLibrary.status}</span>}
          {hit.hasLyrics && <span className="pill">{strings.search.mark.lyrics.status}</span>}
        </Tag>
      )}
    </>
  );
}

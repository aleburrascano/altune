import type { Hit } from '@features/search/core/hit';
import { collapsedText, libraryCountText } from '@features/search/core/owned';
import { strings } from '@generated/strings';

interface HitNotesProps {
  hit: Hit;
  variant: 'line' | 'sub';
}

function tagOf(variant: HitNotesProps['variant']) {
  return variant === 'line' ? 'p' : 'span';
}

function textClassOf(variant: HitNotesProps['variant']): string {
  return variant === 'line' ? 'hit-line owned-note' : 'sub num';
}

export function OwnedNote({ hit, variant }: HitNotesProps) {
  const owned = libraryCountText(hit);
  const Tag = tagOf(variant);
  return owned === null ? null : <Tag className={textClassOf(variant)}>{owned}</Tag>;
}

function HitMarks({ hit, variant }: HitNotesProps) {
  const Tag = tagOf(variant);
  return (
    <Tag className="sx-marks">
      {hit.inLibrary && <span className="pill">{strings.search.mark.inLibrary.status}</span>}
      {hit.hasLyrics && <span className="pill">{strings.search.mark.lyrics.status}</span>}
    </Tag>
  );
}

export function HitNotes({ hit, variant }: HitNotesProps) {
  const collapsed = collapsedText(hit);
  const Tag = tagOf(variant);
  return (
    <>
      {collapsed !== null && <Tag className={textClassOf(variant)}>{collapsed}</Tag>}
      {(hit.inLibrary || hit.hasLyrics) && <HitMarks hit={hit} variant={variant} />}
    </>
  );
}

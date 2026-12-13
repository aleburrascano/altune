import { strings } from '@generated/strings';
import { useId } from 'react';

interface BioProps {
  text: string | null;
}

export function Bio({ text }: BioProps) {
  const headingId = useId();
  if (text === null || text.trim() === '') return null;
  return (
    <section aria-labelledby={headingId} className="section">
      <div className="section-head">
        <h2 id={headingId} className="section-title">
          {strings.search.artist.bio.title}
        </h2>
      </div>
      <p className="sx-bio">{text}</p>
    </section>
  );
}

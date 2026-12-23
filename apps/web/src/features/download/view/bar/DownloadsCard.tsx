import { phaseLabel } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { cardRows, errorText } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { useDock } from '@features/download/view/dockContext';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { RetryButton } from '@features/download/view/RetryButton';
import { Steps } from '@features/download/view/Steps';
import { useFocusHome } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { useCallback, useId } from 'react';

const SMALL_ICON_PX = 16;

function titleAndArtist(entry: ShownDownload): string {
  const { title } = trackWords(entry.title);
  return entry.artist === null ? title : `${title} · ${entry.artist}`;
}

interface CardRowProps {
  entry: ShownDownload;
  focusHome: () => void;
}

function CardRowFoot({ entry, focusHome }: CardRowProps) {
  const { isOpen } = useDock();
  const { error } = entry;
  if (error === null) return <Steps phase={entry.phase} />;
  if (error.kind === 'replace') return <p className="dl-reason">{errorText(error)}</p>;
  return (
    <RetryButton entry={entry} refusal={error.refusal} spoken={!isOpen} focusHome={focusHome} />
  );
}

function CardRow({ entry, focusHome }: CardRowProps) {
  return (
    <li className="dl">
      <div className="dl-row">
        <span>{titleAndArtist(entry)}</span>
        {entry.error !== null ? (
          <span className="bad">
            <Icon name="errorCircle" size={SMALL_ICON_PX} />
            {phaseLabel(entry.phase)}
          </span>
        ) : (
          <span>{phaseLabel(entry.phase)}</span>
        )}
      </div>
      <CardRowFoot entry={entry} focusHome={focusHome} />
    </li>
  );
}

interface CardProps {
  heading: string;
}

function Card({ heading }: CardProps) {
  const { openList, focusHome } = useDock();
  const headingId = useId();
  const card = useFocusHome<HTMLElement>(focusHome);
  const focusCard = useCallback(() => card.current?.focus(), [card]);
  const { items } = useDownloads();
  return (
    <section ref={card} tabIndex={-1} className="downloads" aria-labelledby={headingId}>
      <header>
        <h2 className="label" id={headingId}>
          {heading}
        </h2>
        <ActionButton action="acquisition.list.open" className="link" onAct={openList}>
          {strings.download.card.seeAll.action}
        </ActionButton>
      </header>
      <InterruptedNotice />
      <ul>
        {cardRows(items).map((entry) => (
          <CardRow key={entry.trackId} entry={entry} focusHome={focusCard} />
        ))}
      </ul>
    </section>
  );
}

export function DownloadsCard() {
  const { display } = useDock();
  return display === null ? null : <Card heading={display.heading} />;
}

import { deriveBarDisplay } from '@features/download/core/barDisplay';
import { failureText } from '@features/download/core/failureReason';
import { phaseLabel } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { cardRows } from '@features/download/core/shownDownloads';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { useDownloadsList } from '@features/download/view/ListControl';
import { RetryButton } from '@features/download/view/RetryButton';
import { Steps } from '@features/download/view/Steps';
import { useFocusHome } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { useCallback, useId } from 'react';

const SMALL_ICON_PX = 16;

function nameOf(entry: ShownDownload): string {
  const title = entry.title ?? strings.download.entry.untitled.title;
  return entry.artist === null ? title : `${title} · ${entry.artist}`;
}

interface CardRowProps {
  entry: ShownDownload;
  focusHome: () => void;
}

function CardRowFoot({ entry, focusHome }: CardRowProps) {
  const { isOpen } = useDownloadsList();
  const { failure } = entry;
  if (failure === null) return <Steps phase={entry.phase} />;
  if (failure.kind === 'replace') return <p className="dl-reason">{failureText(failure)}</p>;
  return (
    <RetryButton entry={entry} refusal={failure.refusal} spoken={!isOpen} focusHome={focusHome} />
  );
}

function CardRow({ entry, focusHome }: CardRowProps) {
  return (
    <li className="dl">
      <div className="dl-row">
        <span>{nameOf(entry)}</span>
        {entry.failure !== null ? (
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
  items: readonly ShownDownload[];
}

function Card({ items }: CardProps) {
  const { openList, focusHome } = useDownloadsList();
  const headingId = useId();
  const card = useFocusHome<HTMLElement>(focusHome);
  const focusCard = useCallback(() => card.current?.focus(), [card]);
  const { heading } = deriveBarDisplay(items);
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
      <ul className="grid gap-2">
        {cardRows(items).map((entry) => (
          <CardRow key={entry.trackId} entry={entry} focusHome={focusCard} />
        ))}
      </ul>
    </section>
  );
}

export function DownloadsCard() {
  const { items } = useDownloads();
  return items.length === 0 ? null : <Card items={items} />;
}

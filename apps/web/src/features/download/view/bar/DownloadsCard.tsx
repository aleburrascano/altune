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

function titleAndArtist(item: ShownDownload): string {
  const { title } = trackWords(item.title);
  return item.artist === null ? title : `${title} · ${item.artist}`;
}

interface CardRowProps {
  item: ShownDownload;
  focusHome: () => void;
}

function CardRowFoot({ item, focusHome }: CardRowProps) {
  const { isOpen } = useDock();
  const { error } = item;
  if (error === null) return <Steps phase={item.phase} />;
  const isRefused = error.kind === 'download' && error.refusal !== null;
  return (
    <>
      {!isRefused && <p className="dl-reason">{errorText(error)}</p>}
      {error.kind === 'download' && (
        <RetryButton item={item} refusal={error.refusal} spoken={!isOpen} focusHome={focusHome} />
      )}
    </>
  );
}

function CardRow({ item, focusHome }: CardRowProps) {
  return (
    <li className="dl">
      <div className="dl-row">
        <span className="two-lines">{titleAndArtist(item)}</span>
        {item.error !== null ? (
          <span className="bad">
            <Icon name="errorCircle" size={SMALL_ICON_PX} />
            {phaseLabel(item.phase)}
          </span>
        ) : (
          <span>{phaseLabel(item.phase)}</span>
        )}
      </div>
      <CardRowFoot item={item} focusHome={focusHome} />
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
        <h2 className="label two-lines" id={headingId}>
          {heading}
        </h2>
        <ActionButton action="acquisition.list.open" className="link" onAct={openList}>
          {strings.download.card.seeAll.action}
        </ActionButton>
      </header>
      <div className="dl-scroll">
        <InterruptedNotice />
        <ul>
          {cardRows(items).map((item) => (
            <CardRow key={item.trackId} item={item} focusHome={focusCard} />
          ))}
        </ul>
      </div>
    </section>
  );
}

export function DownloadsCard() {
  const { display } = useDock();
  return display === null ? null : <Card heading={display.heading} />;
}

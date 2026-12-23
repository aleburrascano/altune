import type { BarDisplay } from '@features/download/core/barDisplay';
import { headingText } from '@features/download/core/barDisplay';
import { phaseLabel } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { cardRows } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { BarHeading } from '@features/download/view/bar/BarHeading';
import { DownloadError } from '@features/download/view/DownloadError';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { useDock } from '@features/download/view/dockContext';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { Steps } from '@features/download/view/Steps';
import { useFocusHome, useFocusNext } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { useCallback } from 'react';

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
  const { error } = item;
  if (error === null) return <Steps phase={item.phase} />;
  return <DownloadError item={item} error={error} focusHome={focusHome} />;
}

function CardRow({ item, focusHome }: CardRowProps) {
  const row = useFocusNext<HTMLLIElement>(focusHome);
  return (
    <li ref={row} tabIndex={-1} className="dl">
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
  display: BarDisplay;
}

function Card({ display }: CardProps) {
  const { openList, focusHome } = useDock();
  const card = useFocusHome<HTMLElement>(focusHome);
  const focusCard = useCallback(() => card.current?.focus(), [card]);
  const { items } = useDownloads();
  return (
    <section ref={card} tabIndex={-1} className="downloads" aria-label={headingText(display)}>
      <header>
        <h2 className="label dl-heading">
          <BarHeading display={display} />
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
  return display === null ? null : <Card display={display} />;
}

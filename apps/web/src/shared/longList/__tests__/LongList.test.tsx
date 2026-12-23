import type { RowPlace } from '@shared/longList';
import { LongList } from '@shared/longList';
import { expectAccessible } from '@testing/axe';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { useRef } from 'react';
import { describe, expect, it } from 'vitest';

const THOUSAND = 1000;
const FAR_DOWN_PX = 24_000;
const MOST_DRAWN = 80;
const TALL_ROW_PX = 100;
const GAP_PX = 12;
const THREE = 3;
const NEAR = 5;
const MIDDLE = 400;
const SOON_AFTER = 402;
const LATER = 600;
const LAST = 900;
const TALL_SCREEN_PX = 2000;
const ROW_PX = 48;
const BURST = 300;

interface Song {
  readonly title: string;
  readonly failed: boolean;
}

function songs(count: number, failed: readonly number[] = []): Song[] {
  return Array.from({ length: count }, (_, index) => ({
    title: `Song ${String(index)}`,
    failed: failed.includes(index),
  }));
}

function titleOf({ title }: Song): string {
  return title;
}

function hasFailed({ failed }: Song): boolean {
  return failed;
}

interface SongRowProps {
  song: Song;
  place: RowPlace;
}

function SongRow({ song, place }: SongRowProps) {
  return (
    <li {...place} tabIndex={-1}>
      {song.title}
    </li>
  );
}

interface PanelProps {
  rows: readonly Song[];
}

function Panel({ rows }: PanelProps) {
  const panel = useRef<HTMLDivElement>(null);
  return (
    <main ref={panel} data-testid="panel">
      <h1>Songs</h1>
      <LongList
        className="songs"
        rows={rows}
        rowId={titleOf}
        hasControls={hasFailed}
        scroller={panel}
      >
        {(song, place) => <SongRow song={song} place={place} />}
      </LongList>
    </main>
  );
}

function shown(rows: readonly Song[]) {
  const view = render(<Panel rows={rows} />);
  const list = screen.getByRole('list');
  return {
    list,
    show: (next: readonly Song[]) => {
      view.rerender(<Panel rows={next} />);
    },
    scrollTo: (px: number) => {
      list.getBoundingClientRect = () => new DOMRect(0, -px);
      fireEvent.scroll(screen.getByTestId('panel'));
    },
    titles: () => screen.queryAllByRole('listitem').map((row) => row.textContent),
    strips: () =>
      Array.from(list.children)
        .filter((child) => child.getAttribute('aria-hidden') === 'true')
        .map((strip) => (strip instanceof HTMLElement ? strip.style.height : '')),
  };
}

function layOut(list: HTMLElement, scrolled: number): Element | undefined {
  let top = -scrolled;
  for (const child of list.children) {
    const strip = child instanceof HTMLElement ? parseFloat(child.style.height) : NaN;
    const box = new DOMRect(0, top, 0, Number.isNaN(strip) ? ROW_PX : strip);
    child.getBoundingClientRect = () => box;
    top = box.bottom + GAP_PX;
  }
  return Array.from(list.children).find((child) => child.getBoundingClientRect().bottom > 0);
}

describe('a list of any length', () => {
  it('draws all of a short list, with no empty strip', () => {
    const { titles, strips } = shown(songs(THREE));

    expect(titles()).toEqual(['Song 0', 'Song 1', 'Song 2']);
    expect(strips()).toEqual([]);
  });

  it('draws only the first rows of a thousand', () => {
    const { titles } = shown(songs(THOUSAND));

    expect(titles().length).toBeLessThan(MOST_DRAWN);
    expect(titles()[0]).toBe('Song 0');
  });

  it('draws the rows at the place the person scrolls to, and no longer the first ones', () => {
    const { titles, scrollTo } = shown(songs(THOUSAND));

    scrollTo(FAR_DOWN_PX);

    expect(titles()).toContain('Song 500');
    expect(titles()).not.toContain('Song 0');
    expect(titles().length).toBeLessThan(MOST_DRAWN);
  });

  it('draws more rows when the window becomes taller', () => {
    const { titles } = shown(songs(THOUSAND));
    expect(titles()).not.toContain('Song 40');
    Object.defineProperty(screen.getByTestId('panel'), 'clientHeight', { value: TALL_SCREEN_PX });

    fireEvent(window, new Event('resize'));

    expect(titles()).toContain('Song 40');
  });

  it('tells a screen reader the place of each row and how many there are', () => {
    const { scrollTo } = shown(songs(THOUSAND));

    scrollTo(FAR_DOWN_PX);

    const row = screen.getByText('Song 500');
    expect(row).toHaveAttribute('aria-posinset', '501');
    expect(row).toHaveAttribute('aria-setsize', '1000');
  });

  it('gives a row that scrolled away the height it had', () => {
    const { strips, scrollTo } = shown(songs(THOUSAND));
    scrollTo(0);
    screen.getAllByRole('listitem').forEach((row, index) => {
      row.getBoundingClientRect = () =>
        new DOMRect(0, index * (TALL_ROW_PX + GAP_PX), 0, TALL_ROW_PX);
    });
    scrollTo(TALL_ROW_PX);

    scrollTo(FAR_DOWN_PX);

    const skipped = Number(screen.getAllByRole('listitem')[0]?.getAttribute('aria-posinset')) - 1;
    expect(strips()[0]).toBe(`${String(skipped * (TALL_ROW_PX + GAP_PX) - GAP_PX)}px`);
  });

  it('keeps the row that has the focus when it scrolls away', () => {
    const { scrollTo } = shown(songs(THOUSAND));
    act(() => {
      screen.getByText('Song 5').focus();
    });

    scrollTo(FAR_DOWN_PX);

    expect(screen.getByText('Song 5')).toHaveFocus();
    expect(screen.getByText('Song 6')).toBeInTheDocument();
  });

  it('keeps each row with controls that Tab goes to next', () => {
    const { titles } = shown(songs(THOUSAND, [MIDDLE, LATER, LAST]));

    expect(titles()).toEqual(expect.arrayContaining(['Song 400', 'Song 900']));
    expect(titles()).not.toContain('Song 600');

    act(() => {
      screen.getByText('Song 400').focus();
    });
    expect(titles()).toContain('Song 600');
  });

  it('never takes a row that stays out of the page, not even for a moment', () => {
    const { list, scrollTo } = shown(songs(THOUSAND, [MIDDLE, SOON_AFTER, LAST]));
    const changes = new MutationObserver(() => undefined);
    changes.observe(list, { childList: true });

    act(() => {
      screen.getByText('Song 400').focus();
    });
    scrollTo(FAR_DOWN_PX);

    const taken = changes.takeRecords().flatMap(({ removedNodes }) => Array.from(removedNodes));
    expect(taken.length).toBeGreaterThan(0);
    expect(taken.filter((row) => row.isConnected)).toEqual([]);
  });

  it('keeps the empty strip above a row that leaves, so nothing jumps', () => {
    const rows = songs(THOUSAND, [MIDDLE]);
    const { list, show } = shown(rows);
    const strip = screen.getByText('Song 400').previousElementSibling;
    expect(strip).toHaveAttribute('aria-hidden', 'true');

    show(rows.filter(({ title }) => title !== 'Song 400'));

    expect(list).toContainElement(strip instanceof HTMLElement ? strip : null);
  });

  it('keeps the row being read when three hundred rows above it leave at once', () => {
    const rows = songs(THOUSAND);
    const { list, show, scrollTo } = shown(rows);
    screen.getByTestId('panel').getBoundingClientRect = () => new DOMRect(0, 0, 0, TALL_ROW_PX);
    scrollTo(FAR_DOWN_PX);
    const beingRead = layOut(list, FAR_DOWN_PX);
    show([...rows]);

    show(rows.slice(BURST));

    expect(beingRead).toBeInTheDocument();
  });

  it('makes the browser choose again what to hold after a leap to a strip, and only then', () => {
    const { list, scrollTo } = shown(songs(THOUSAND));
    screen.getByTestId('panel').getBoundingClientRect = () => new DOMRect(0, 0, 0, TALL_ROW_PX);
    const styles = new MutationObserver(() => undefined);
    styles.observe(list, { attributes: true, attributeOldValue: true });
    function wasOff(): boolean {
      return styles
        .takeRecords()
        .some(({ oldValue }) => oldValue?.includes('overflow-anchor: none') === true);
    }

    scrollTo(FAR_DOWN_PX);
    expect(wasOff()).toBe(true);
    expect(list.style.getPropertyValue('overflow-anchor')).toBe('');

    layOut(list, FAR_DOWN_PX);
    scrollTo(FAR_DOWN_PX + TALL_ROW_PX);
    expect(wasOff()).toBe(false);
  });

  it('a11y: a long list in its middle has no axe violations', async () => {
    const { scrollTo } = shown(songs(THOUSAND, [NEAR]));
    scrollTo(FAR_DOWN_PX);

    await expectAccessible();
  });
});

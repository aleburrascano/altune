import { act, render, screen, fireEvent } from '@testing-library/react-native';

import { DownloadsSheet } from '@features/acquisition/view/DownloadsSheet';
import type { DownloadEntry } from '@features/acquisition/core/downloadStore';
import { acquisitionWrapper, freshAcquisition } from '@features/acquisition/__tests__/fakes';
import { asTrackId } from '@shared/catalog';

const acquisition = freshAcquisition();
const useDownloadStore = acquisition.downloads;
const wrapper = acquisitionWrapper(acquisition);

function entry(overrides: Partial<DownloadEntry>): DownloadEntry {
  return {
    trackId: asTrackId('t1'),
    phase: 'finding',
    title: 'Track title',
    artist: 'Some artist',
    artworkUrl: null,
    ...overrides,
  };
}

describe('DownloadsSheet', () => {
  beforeEach(() => {
    act(() => {
      useDownloadStore.getState().reset();
    });
  });

  afterEach(() => {
    act(() => {
      useDownloadStore.getState().reset();
    });
  });

  it('shows the number of items in progress', () => {
    const items = [entry({ trackId: asTrackId('t1') }), entry({ trackId: asTrackId('t2') })];

    render(<DownloadsSheet visible items={items} onClose={jest.fn()} />, { wrapper });

    expect(screen.getByText('2 in progress')).toBeTruthy();
  });

  it("renders a row's phase from the live store rather than the item prop", () => {
    act(() => {
      useDownloadStore.getState().start(asTrackId('t1'), { title: 'Live track' });
      useDownloadStore.getState().progress(asTrackId('t1'), 'downloading');
    });
    const items = [entry({ trackId: asTrackId('t1'), phase: 'done', title: 'Live track' })];

    render(<DownloadsSheet visible items={items} onClose={jest.fn()} />, { wrapper });

    expect(screen.getByText('Downloading…')).toBeTruthy();
    expect(screen.queryByText('Done')).toBeNull();
  });

  it('updates the rendered phase when the store changes, without new props', () => {
    act(() => {
      useDownloadStore.getState().start(asTrackId('t1'), { title: 'Live track' });
      useDownloadStore.getState().progress(asTrackId('t1'), 'downloading');
    });
    const items = [entry({ trackId: asTrackId('t1'), title: 'Live track' })];
    render(<DownloadsSheet visible items={items} onClose={jest.fn()} />, { wrapper });
    expect(screen.getByText('Downloading…')).toBeTruthy();

    act(() => {
      useDownloadStore.getState().progress(asTrackId('t1'), 'finishing');
    });

    expect(screen.getByText('Finishing up…')).toBeTruthy();
    expect(screen.queryByText('Downloading…')).toBeNull();
  });

  it('falls back to a working label when the store has no entry for the track', () => {
    const items = [entry({ trackId: asTrackId('unknown'), phase: 'finding' })];

    render(<DownloadsSheet visible items={items} onClose={jest.fn()} />, { wrapper });

    expect(screen.getByText('Working…')).toBeTruthy();
  });

  it('falls back to generic title and blank artist when the entry has none yet', () => {
    const items = [entry({ trackId: asTrackId('t1'), title: null, artist: null })];

    render(<DownloadsSheet visible items={items} onClose={jest.fn()} />, { wrapper });

    expect(screen.getByText('Track')).toBeTruthy();
  });

  it('exposes an accessible close button that calls onClose when pressed', () => {
    const onClose = jest.fn();
    render(<DownloadsSheet visible items={[]} onClose={onClose} />, { wrapper });

    fireEvent.press(screen.getByRole('button', { name: 'Close downloads' }));

    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('virtualizes a long queue instead of mounting every row', () => {
    const items = Array.from({ length: 200 }, (_, i) =>
      entry({ trackId: asTrackId(`t${i}`), title: `Queued ${i}` }),
    );

    render(<DownloadsSheet visible items={items} onClose={jest.fn()} />, { wrapper });

    expect(screen.getByText('Queued 0')).toBeTruthy();
    expect(screen.queryByText('Queued 199')).toBeNull();
    expect(screen.getByText('200 in progress')).toBeTruthy();
  });
});

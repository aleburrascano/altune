import { fireEvent, render, screen } from '@testing-library/react-native';

import { formatSeconds, type QueueItem } from '@features/playback/core/upNextQueue';
import { QueueRow } from '@features/playback/view/queue/Row';

const QUEUE_INDEX = 6;
const FRACTIONAL_SECONDS = 61.9;

const item: QueueItem = {
  trackIndex: 4,
  queueIndex: QUEUE_INDEX,
  title: 'Song',
  artist: 'Band',
  artworkUrl: null,
  durationSeconds: 185,
  featuredArtists: undefined,
};

function renderRow() {
  const props = { onSkip: jest.fn(), onRemove: jest.fn(), onOpenMenu: jest.fn() };
  render(<QueueRow item={item} {...props} />);
  return props;
}

describe('QueueRow', () => {
  it('skips to its queue index when pressed', () => {
    const props = renderRow();
    fireEvent.press(screen.getByLabelText('Song by Band'));
    expect(props.onSkip).toHaveBeenCalledWith(QUEUE_INDEX);
    expect(props.onOpenMenu).not.toHaveBeenCalled();
  });

  it('opens the menu for its item from the options button', () => {
    const props = renderRow();
    fireEvent.press(screen.getByLabelText('Options for Song'));
    expect(props.onOpenMenu).toHaveBeenCalledWith(item);
  });

  it('shows the formatted duration', () => {
    renderRow();
    expect(screen.getByText('3:05')).toBeTruthy();
  });
});

describe('formatSeconds', () => {
  it('renders nothing for missing or zero durations', () => {
    expect(formatSeconds(undefined)).toBe('');
    expect(formatSeconds(0)).toBe('');
  });

  it('pads seconds and floors fractions', () => {
    expect(formatSeconds(FRACTIONAL_SECONDS)).toBe('1:01');
  });
});

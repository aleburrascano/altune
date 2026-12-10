import { act, renderHook } from '@testing-library/react-native';

import { useLibrarySearch } from '@features/library/view/library/useSearch';

const DEBOUNCE_MS = 300;
const TWO_THIRDS_OF_DEBOUNCE_MS = 200;
const ONE_THIRD_OF_DEBOUNCE_MS = 100;

describe('useLibrarySearch — a 300ms debounce over a 2-character minimum', () => {
  beforeEach(() => jest.useFakeTimers());
  afterEach(() => jest.useRealTimers());

  it('starts with an empty input and no committed query', () => {
    const { result } = renderHook(() => useLibrarySearch());
    expect(result.current.inputValue).toBe('');
    expect(result.current.query).toBe('');
    expect(result.current.hasQuery).toBe(false);
  });

  it('reflects keystrokes in inputValue immediately, before any query is committed', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('da'));
    expect(result.current.inputValue).toBe('da');
    expect(result.current.query).toBe('');
  });

  it('holds the query empty through the debounce window and commits it only once the window elapses', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('daft'));

    act(() => jest.advanceTimersByTime(DEBOUNCE_MS - 1));
    expect(result.current.query).toBe('');

    act(() => jest.advanceTimersByTime(1));
    expect(result.current.query).toBe('daft');
    expect(result.current.hasQuery).toBe(true);
  });

  it('never commits a single character, the boundary just below the two-character minimum', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('d'));
    act(() => jest.advanceTimersByTime(DEBOUNCE_MS));
    expect(result.current.query).toBe('');
  });

  it('commits at exactly two characters, the minimum', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('da'));
    act(() => jest.advanceTimersByTime(DEBOUNCE_MS));
    expect(result.current.query).toBe('da');
  });

  it('commits the trimmed text, so surrounding whitespace neither counts toward the minimum nor reaches the server', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('  daft  '));
    act(() => jest.advanceTimersByTime(DEBOUNCE_MS));
    expect(result.current.query).toBe('daft');
  });

  it('restarts the debounce on each keystroke, committing once for the final value rather than for each', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('da'));
    act(() => jest.advanceTimersByTime(TWO_THIRDS_OF_DEBOUNCE_MS));
    act(() => result.current.onChangeText('daft'));
    act(() => jest.advanceTimersByTime(TWO_THIRDS_OF_DEBOUNCE_MS));
    expect(result.current.query).toBe('');
    act(() => jest.advanceTimersByTime(ONE_THIRD_OF_DEBOUNCE_MS));
    expect(result.current.query).toBe('daft');
  });

  it('clears a committed query the moment the input falls back below the minimum', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('daft'));
    act(() => jest.advanceTimersByTime(DEBOUNCE_MS));
    expect(result.current.query).toBe('daft');

    act(() => result.current.onChangeText('d'));
    expect(result.current.query).toBe('');
    act(() => jest.advanceTimersByTime(DEBOUNCE_MS));
    expect(result.current.query).toBe('');
  });

  it('onSubmit commits the trimmed input at once, bypassing the debounce', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('  daft  '));
    act(() => result.current.onSubmit());
    expect(result.current.query).toBe('daft');
  });

  it('onSubmit on a single character commits nothing, matching onChangeText', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('a'));
    act(() => result.current.onSubmit());
    expect(result.current.query).toBe('');
    expect(result.current.hasQuery).toBe(false);
  });

  it('onSubmit on two characters commits at once, without waiting for the debounce', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('ab'));
    act(() => result.current.onSubmit());
    expect(result.current.query).toBe('ab');
  });

  it('onSubmit cancels a pending debounce so a stale timer cannot overwrite the submitted query', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('daft'));
    act(() => result.current.onSubmit());
    act(() => result.current.onChangeText('daftx'));
    act(() => result.current.onSubmit());
    act(() => jest.advanceTimersByTime(DEBOUNCE_MS));
    expect(result.current.query).toBe('daftx');
  });

  it('onClear resets the input and the committed query and cancels a pending debounce', () => {
    const { result } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('daft'));
    act(() => result.current.onClear());
    expect(result.current.inputValue).toBe('');
    expect(result.current.query).toBe('');
    expect(result.current.hasQuery).toBe(false);
    act(() => jest.advanceTimersByTime(DEBOUNCE_MS));
    expect(result.current.query).toBe('');
  });

  it('releases a pending debounce when the owning screen unmounts, so no timer outlives the hook (#794)', () => {
    const { result, unmount } = renderHook(() => useLibrarySearch());
    act(() => result.current.onChangeText('daft'));
    expect(jest.getTimerCount()).toBe(1);

    unmount();

    expect(jest.getTimerCount()).toBe(0);
  });
});

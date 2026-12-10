import { describe, expect, it } from 'vitest';
import { createHtmlAudioEngine } from '@features/playback/adapters/audio/htmlAudio';

const FAST = 1.5;
const QUIET = 0.3;

describe('the audio element engine', () => {
  it('sets the speed now and as the default, so it survives loading the next track', () => {
    const audio = new Audio();
    const engine = createHtmlAudioEngine(audio);

    engine.setRate(FAST);

    expect(audio.playbackRate).toBe(FAST);
    expect(audio.defaultPlaybackRate).toBe(FAST);
  });

  it('sets the volume on the element', () => {
    const audio = new Audio();
    const engine = createHtmlAudioEngine(audio);

    engine.setVolume(QUIET);

    expect(audio.volume).toBe(QUIET);
  });
});

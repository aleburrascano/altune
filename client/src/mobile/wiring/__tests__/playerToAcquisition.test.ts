import { asTrackId } from '@shared/catalog';
import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { playerAudioReplacements } from '@/mobile/wiring/bridges/playerToAcquisition';

const TRACK = asTrackId('t1');

describe('the player bridge to acquisition', () => {
  it('hands the player the track whose audio acquisition replaced', () => {
    const heard: string[] = [];
    playerAudioReplacements(testAcquisition).subscribe((trackId) => heard.push(trackId));

    testAcquisition.audioReplaced.notify(TRACK);

    expect(heard).toEqual(['t1']);
  });

  it('stops handing the player tracks once it unsubscribes', () => {
    const heard: string[] = [];
    const stop = playerAudioReplacements(testAcquisition).subscribe((trackId) =>
      heard.push(trackId),
    );

    stop();
    testAcquisition.audioReplaced.notify(TRACK);

    expect(heard).toEqual([]);
  });
});

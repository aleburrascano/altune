import { asTrackId, toReady, toTrackStatus } from '@shared/catalog';
import {
  testAcquisition,
  testAcquisitionEffects,
} from '@testing/fakes/acquisition/testAcquisition';

const TRACK = asTrackId('t1');
const META = { title: 'Song', artist: 'Artist', artworkUrl: null };

beforeEach(() => {
  testAcquisition.trackStatus.getState().reset();
  testAcquisition.downloads.getState().reset();
});

describe('the events bridge to acquisition', () => {
  it('records a status a server event reported in the status store', () => {
    testAcquisitionEffects.statusReported(TRACK, toTrackStatus(toReady()));

    expect(testAcquisition.trackStatus.getState().statuses['t1']).toEqual({
      acquisitionStatus: 'ready',
      failureMessage: null,
    });
  });

  it('links a track to its identity and forgets the status with the track', () => {
    testAcquisitionEffects.statusReported(TRACK, toTrackStatus(toReady()));
    testAcquisitionEffects.trackIdentified(TRACK, 'identity');
    expect(testAcquisition.trackStatus.getState().trackIdOf('identity')).toBe(TRACK);

    testAcquisitionEffects.trackForgotten(TRACK);

    expect(testAcquisition.trackStatus.getState().statuses['t1']).toBeUndefined();
  });

  it('reports a start as stale once the track is ready', () => {
    expect(testAcquisitionEffects.isStaleStart(TRACK)).toBe(false);

    testAcquisitionEffects.statusReported(TRACK, toTrackStatus(toReady()));

    expect(testAcquisitionEffects.isStaleStart(TRACK)).toBe(true);
  });

  it('shows a started download with the remembered title, then moves it by stage', () => {
    testAcquisitionEffects.downloadMetaKnown(TRACK, META);
    testAcquisitionEffects.downloadStarted(TRACK, {});
    expect(testAcquisition.downloads.getState().entries['t1']).toMatchObject({
      phase: 'finding',
      title: 'Song',
    });

    testAcquisitionEffects.downloadProgressed(TRACK, 'download', {});

    expect(testAcquisition.downloads.getState().entries['t1']?.phase).toBe('downloading');
  });

  it('ignores a progress stage that maps to no phase', () => {
    testAcquisitionEffects.downloadStarted(TRACK, META);

    testAcquisitionEffects.downloadProgressed(TRACK, 'unknown-stage', {});

    expect(testAcquisition.downloads.getState().entries['t1']?.phase).toBe('finding');
  });

  it('finishes a completed download and fails a failed one', () => {
    testAcquisitionEffects.downloadStarted(TRACK, META);
    testAcquisitionEffects.downloadCompleted(TRACK);
    expect(testAcquisition.downloads.getState().entries['t1']?.phase).toBe('finishing');

    testAcquisitionEffects.downloadFailed(TRACK);

    expect(testAcquisition.downloads.getState().entries['t1']?.phase).toBe('failed');
  });

  it('tells the audio listeners a completed track changed', () => {
    const heard: string[] = [];
    const stop = testAcquisition.audioReplaced.subscribe((trackId) => heard.push(trackId));

    testAcquisitionEffects.audioInvalidated(TRACK);
    stop();
    testAcquisitionEffects.audioInvalidated(TRACK);

    expect(heard).toEqual(['t1']);
  });
});

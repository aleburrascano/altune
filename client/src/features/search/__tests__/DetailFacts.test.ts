import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { buildAlbumFacts } from '@features/search/core/buildDetailFacts';

const DREAMS_SECONDS = 1800;
const SONGBIRD_SECONDS = 1860;
const SHORT_TRACK_SECONDS = 125;
const THREE_FACTS = 3;
const TWO_FACTS = 2;

function track(title: string, durationSeconds?: number): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'track',
    title,
    subtitle: 'Fleetwood Mac',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras: { ...(durationSeconds !== undefined && { duration_seconds: durationSeconds }) },
  });
}

function shownValues(tracks: DiscoveryResult[], year: string | null): string[] {
  return buildAlbumFacts(tracks, year)
    .filter((fact): fact is NonNullable<typeof fact> => fact !== null)
    .map((fact) => fact.value);
}

describe('buildAlbumFacts', () => {
  it('adds every track into one runtime', () => {
    const values = shownValues(
      [track('Dreams', DREAMS_SECONDS), track('Songbird', SONGBIRD_SECONDS)],
      '1977',
    );

    expect(values).toHaveLength(THREE_FACTS);
    expect(values).toEqual(expect.arrayContaining(['2', '1 hr 1 min', '1977']));
  });

  it('counts a track with no duration but adds nothing to the runtime', () => {
    const values = shownValues([track('Dreams', SHORT_TRACK_SECONDS), track('Songbird')], '1977');

    expect(values).toHaveLength(THREE_FACTS);
    expect(values).toEqual(expect.arrayContaining(['2', '2 min', '1977']));
  });

  it('hides the runtime when no track has a duration', () => {
    const values = shownValues([track('Dreams'), track('Songbird')], '1977');

    expect(values).toHaveLength(TWO_FACTS);
    expect(values).toEqual(expect.arrayContaining(['2', '1977']));
  });

  it('hides the released year when the year is unknown', () => {
    const values = shownValues([track('Dreams', SHORT_TRACK_SECONDS)], null);

    expect(values).toHaveLength(TWO_FACTS);
    expect(values).toEqual(expect.arrayContaining(['1', '2 min']));
  });
});

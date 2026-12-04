import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { buildAlbumFacts } from '@features/search/core/buildDetailFacts';

function track(title: string, durationSeconds?: number): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'track',
    title,
    subtitle: 'Fleetwood Mac',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras: durationSeconds === undefined ? {} : { duration_seconds: durationSeconds },
  });
}

function shownValues(tracks: DiscoveryResult[], year: string | null): string[] {
  return buildAlbumFacts(tracks, year)
    .filter((fact): fact is NonNullable<typeof fact> => fact !== null)
    .map((fact) => fact.value);
}

describe('buildAlbumFacts', () => {
  it('adds every track into one runtime', () => {
    const values = shownValues([track('Dreams', 1800), track('Songbird', 1860)], '1977');

    expect(values).toHaveLength(3);
    expect(values).toEqual(expect.arrayContaining(['2', '1 hr 1 min', '1977']));
  });

  it('counts a track with no duration but adds nothing to the runtime', () => {
    const values = shownValues([track('Dreams', 125), track('Songbird')], '1977');

    expect(values).toHaveLength(3);
    expect(values).toEqual(expect.arrayContaining(['2', '2 min', '1977']));
  });

  it('hides the runtime when no track has a duration', () => {
    const values = shownValues([track('Dreams'), track('Songbird')], '1977');

    expect(values).toHaveLength(2);
    expect(values).toEqual(expect.arrayContaining(['2', '1977']));
  });

  it('hides the released year when the year is unknown', () => {
    const values = shownValues([track('Dreams', 125)], null);

    expect(values).toHaveLength(2);
    expect(values).toEqual(expect.arrayContaining(['1', '2 min']));
  });
});

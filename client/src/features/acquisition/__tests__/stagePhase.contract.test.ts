import { stageToPhase } from '@features/acquisition/core/stagePhase';
import type { WireComponents } from '@shared/apiClient';

type PublishedStage = WireComponents['schemas']['AcquisitionStage'];

const PUBLISHED: Record<PublishedStage, true> = {
  search: true,
  select: true,
  download: true,
  tag: true,
  store: true,
  update_track: true,
};

const publishedStages = Object.keys(PUBLISHED) as PublishedStage[];

describe('the acquisition stages go-api publishes, from the generated wire types', () => {
  it.each(publishedStages)(
    '%s maps to a phase of its own, not the unknown-stage fallback',
    (stage) => {
      expect(stageToPhase(stage)).not.toBe(stageToPhase('not-a-published-stage'));
    },
  );
});

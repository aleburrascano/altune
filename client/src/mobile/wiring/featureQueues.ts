import { detailQueue } from '@/mobile/bridges/detailToQueue';
import { libraryQueue } from '@/mobile/bridges/libraryToQueue';
import type { FeatureQueues } from '@/mobile/wiring/FeaturePorts';

export const featureQueues: FeatureQueues = {
  library: libraryQueue,
  detail: detailQueue,
};

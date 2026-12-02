import { detailQueue } from '@/mobile/wiring/bridges/detailToQueue';
import { libraryQueue } from '@/mobile/wiring/bridges/libraryToQueue';
import type { FeatureQueues } from '@/mobile/wiring/FeaturePorts';

export const featureQueues: FeatureQueues = {
  library: libraryQueue,
  detail: detailQueue,
};

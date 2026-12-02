import { detailPlayer } from '@/mobile/bridges/detailToPlayer';
import { discoveryPlayer } from '@/mobile/bridges/discoveryToPlayer';
import { libraryPlayer } from '@/mobile/bridges/libraryToPlayer';
import type { FeaturePlayers } from '@/mobile/wiring/FeaturePorts';

export const featurePlayers: FeaturePlayers = {
  library: libraryPlayer,
  detail: detailPlayer,
  discovery: discoveryPlayer,
};

import { detailPlayer } from '@/mobile/wiring/bridges/detailToPlayer';
import { discoveryPlayer } from '@/mobile/wiring/bridges/discoveryToPlayer';
import { libraryPlayer } from '@/mobile/wiring/bridges/libraryToPlayer';
import type { FeaturePlayers } from '@/mobile/wiring/FeaturePorts';

export const featurePlayers: FeaturePlayers = {
  library: libraryPlayer,
  detail: detailPlayer,
  discovery: discoveryPlayer,
};

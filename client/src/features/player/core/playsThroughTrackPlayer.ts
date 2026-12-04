import type { Device } from '@shared/device';

export function playsThroughTrackPlayer({
  isExpoGoRuntime,
}: Pick<Device, 'isExpoGoRuntime'>): boolean {
  return !isExpoGoRuntime();
}

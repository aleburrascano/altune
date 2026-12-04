import type { Device } from '@shared/device';

export function playsThroughTrackPlayer(_device: Pick<Device, 'isExpoGoRuntime'>): boolean {
  return false;
}

import { ApiError, failureKindOf } from '@shared/failure';

const AUDIO_ORPHANED_CODE = 'library.audio_orphaned';

export function isTrackGone(error: unknown): boolean {
  if (error instanceof ApiError && error.code === AUDIO_ORPHANED_CODE) return true;
  return failureKindOf(error) === 'not-found';
}

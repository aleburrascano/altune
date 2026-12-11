import { API_ERROR, ApiError, failureKindOf } from '@shared/failure';

export function isTrackGone(error: unknown): boolean {
  if (error instanceof ApiError && error.code === API_ERROR.libraryAudioOrphaned) return true;
  return failureKindOf(error) === 'not-found';
}

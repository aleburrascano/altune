import { ApiError, failureKindOf } from '@shared/failure';

export function failureHeading(error: unknown): string | null {
  if (!(error instanceof ApiError)) return null;
  const kind = failureKindOf(error);
  if (kind !== 'rejected' && kind !== 'unknown') return null;
  return error.title === undefined || error.title === '' ? null : error.title;
}

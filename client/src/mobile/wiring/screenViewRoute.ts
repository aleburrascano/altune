const AUTH_GROUP_SEGMENT = '(auth)';
const SHIPPED_UNGROUPED_ROUTES: ReadonlySet<string> = new Set(['reset-password']);

export function screenViewRoute(segments: readonly string[]): string {
  const [group, page, ...rest] = segments;
  const kept =
    group === AUTH_GROUP_SEGMENT && rest.length === 0 && SHIPPED_UNGROUPED_ROUTES.has(page ?? '')
      ? [page]
      : segments;
  return '/' + kept.join('/');
}

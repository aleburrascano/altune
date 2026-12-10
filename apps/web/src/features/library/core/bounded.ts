export const BULK_DELETE_CONCURRENCY = 4;

export async function settleBounded<Item>(
  items: readonly Item[],
  limit: number,
  work: (item: Item) => Promise<void>,
): Promise<readonly PromiseSettledResult<void>[]> {
  const outcomes: PromiseSettledResult<void>[] = [];
  let next = 0;

  async function worker(): Promise<void> {
    while (next < items.length) {
      const at = next;
      next += 1;
      const item = items[at];
      if (item === undefined) return;
      outcomes[at] = await work(item).then(
        (): PromiseSettledResult<void> => ({ status: 'fulfilled', value: undefined }),
        (reason: unknown): PromiseSettledResult<void> => ({ status: 'rejected', reason }),
      );
    }
  }

  await Promise.all(Array.from({ length: Math.min(limit, items.length) }, worker));
  return outcomes;
}

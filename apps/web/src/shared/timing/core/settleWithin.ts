export function settleWithin(work: Promise<unknown>, ms: number): Promise<void> {
  return new Promise<void>((resolve) => {
    const timer = setTimeout(resolve, ms);
    function done(): void {
      clearTimeout(timer);
      resolve();
    }
    work.then(done, done);
  });
}

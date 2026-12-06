export interface MapStorageFaults {
  readonly failReads?: boolean;
  readonly failWrites?: boolean;
  readonly failRemoves?: boolean;
}

export class MapStorage implements Storage {
  private readonly held = new Map<string, string>();

  constructor(private readonly faults: MapStorageFaults = {}) {}

  get length(): number {
    return this.held.size;
  }

  clear(): void {
    this.held.clear();
  }

  getItem(key: string): string | null {
    if (this.faults.failReads === true) throw new Error('storage read refused');
    return this.held.get(key) ?? null;
  }

  key(index: number): string | null {
    return [...this.held.keys()][index] ?? null;
  }

  removeItem(key: string): void {
    if (this.faults.failRemoves === true) throw new Error('storage remove refused');
    this.held.delete(key);
  }

  setItem(key: string, value: string): void {
    if (this.faults.failWrites === true) throw new Error('storage quota exceeded');
    this.held.set(key, value);
  }
}

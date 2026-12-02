export type StoredFile = {
  readonly uri: string;
  readonly exists: boolean;
  readonly size: number | null;
  textSync(): string;
  write(contents: string): void;
  delete(): void;
  moveTo(dest: StoredFile): void;
};

export type StoredDirectory = {
  readonly uri: string;
  readonly exists: boolean;
  create(): void;
  list(): readonly StoredFile[];
  openFile(name: string): StoredFile;
};

export type FileStore = {
  openDirectory(name: string): StoredDirectory;
  download(
    url: string,
    dest: StoredFile,
    signal: AbortSignal,
    onProgress?: (progress: { bytesWritten: number; totalBytes: number }) => void,
  ): Promise<string>;
  availableBytes(): number;
};

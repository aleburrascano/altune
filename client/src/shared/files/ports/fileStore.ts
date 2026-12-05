export interface StoredFile {
  readonly uri: string;
  readonly exists: boolean;
  readonly size: number | null;
  textSync(): string;
  write(contents: string): void;
  delete(): void;
  moveTo(dest: StoredFile): void;
}

export interface StoredDirectory {
  readonly uri: string;
  readonly exists: boolean;
  create(): void;
  list(): readonly StoredFile[];
  openFile(name: string): StoredFile;
}

export interface DownloadProgress {
  bytesWritten: number;
  totalBytes: number;
}

export interface FileStore {
  openDirectory(name: string): StoredDirectory;
  download(
    url: string,
    dest: StoredFile,
    signal: AbortSignal,
    onProgress?: (progress: DownloadProgress) => void,
  ): Promise<string>;
  availableBytes(): number;
}

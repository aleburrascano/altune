export interface PlaylistFrame {
  readonly event: string;
  readonly data: Readonly<Record<string, unknown>>;
}

export type PlaylistEvent =
  | { readonly kind: 'created'; readonly playlistId: string; readonly name: string }
  | { readonly kind: 'deleted'; readonly playlistId: string }
  | { readonly kind: 'renamed'; readonly playlistId: string; readonly name: string }
  | {
      readonly kind: 'reordered';
      readonly playlistId: string;
      readonly trackIds: readonly string[];
    }
  | {
      readonly kind: 'added';
      readonly playlistId: string;
      readonly trackIds: readonly string[];
    }
  | {
      readonly kind: 'removed';
      readonly playlistId: string;
      readonly trackIds: readonly string[];
    };

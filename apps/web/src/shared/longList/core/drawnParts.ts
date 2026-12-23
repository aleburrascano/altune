export interface ListInView {
  readonly heights: readonly number[];
  readonly gap: number;
  readonly from: number;
  readonly to: number;
  readonly tabStops: readonly number[];
  readonly focused: number | null;
}

export type DrawnPart =
  | { readonly kind: 'row'; readonly index: number }
  | { readonly kind: 'skipped'; readonly after: number; readonly height: number };

export function drawnParts(_list: ListInView): readonly DrawnPart[] {
  return [];
}

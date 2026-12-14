export type Attempt<Done> =
  | { readonly ok: true; readonly done: Done }
  | { readonly ok: false; readonly text: string; readonly lines?: readonly string[] };

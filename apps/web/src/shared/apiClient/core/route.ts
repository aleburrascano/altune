import type { paths } from '@generated/wire.generated';

export type ApiPath = keyof paths & string;

type ParamNames<P extends string> = P extends `${string}{${infer Name}}${infer Rest}`
  ? Name | ParamNames<Rest>
  : never;

type PlainPath = {
  [P in ApiPath]: [ParamNames<P>] extends [never] ? P : never;
}[ApiPath];

export type RouteParams<P extends string> = Readonly<Record<ParamNames<P>, string>>;

const PLACEHOLDER = /\{([^}]+)\}/g;

export function route(path: PlainPath): string;
export function route<P extends ApiPath>(path: P, params: RouteParams<P>): string;
export function route(path: ApiPath, params?: Readonly<Record<string, string>>): string {
  return path.replace(PLACEHOLDER, (_placeholder, name: string) => {
    const value = params?.[name];
    if (value === undefined) throw new RangeError(`route ${path} has no value for {${name}}`);
    return encodeURIComponent(value);
  });
}

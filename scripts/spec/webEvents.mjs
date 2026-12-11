import { transportOn } from "./events.mjs";

export const WEB_EVENTS_TS = "apps/web/src/generated/events.generated.ts";

function pascal(name) {
  return name
    .split("_")
    .map((word) => word[0].toUpperCase() + word.slice(1))
    .join("");
}

function quoted(text) {
  return `'${text}'`;
}

const FIXED_TYPES = [
  "export type Scalar = string | number | boolean | null;",
  "export type Row = Readonly<Record<string, Scalar>>;",
  "export type PayloadValue = Scalar | Row | readonly Scalar[] | readonly Row[];",
  "export type EventPayload = Readonly<Record<string, PayloadValue>>;",
  "export type EventChannel = 'discovery' | 'operational';",
];

const FIXED_EVENT = [
  "export interface ClientEvent<T extends ClientEventType = ClientEventType> {",
  "readonly type: T;",
  "readonly search_id?: string;",
  "readonly correlation_id?: string;",
  "readonly payload?: EventPayload;",
  "}",
  "declare const BUILT: unique symbol;",
  "type Branded<T extends ClientEventType> = ClientEvent<T> & {",
  "readonly [BUILT]: T;",
  "};",
  "export type BuiltEvent<T extends ClientEventType = ClientEventType> = {",
  "[K in T]: Branded<K>;",
  "}[T];",
  "function event<T extends ClientEventType>(type: T, payload?: EventPayload, searchId?: string): Branded<T> {",
  "return {",
  "type,",
  "...(searchId === undefined ? null : { search_id: searchId }),",
  "...(payload === undefined ? null : { payload }),",
  "} as Branded<T>;",
  "}",
];

function webScreensTs(catalog) {
  const screens = catalog.screens.filter((s) => s.access === "signed_in" && s.platforms.includes("web"));
  const lines = ["export const SCREEN_NAMES = ["];
  for (const screen of screens) lines.push(`${quoted(screen.name)},`);
  lines.push("] as const;", "export type ScreenName = (typeof SCREEN_NAMES)[number];", "");
  lines.push("const SCREEN_ROUTE: Readonly<Record<ScreenName, string>> = {");
  for (const screen of screens) lines.push(`${screen.name}: ${quoted(screen.route)},`);
  lines.push("};", "", "export function routeOfScreen(screen: ScreenName): string {", "return SCREEN_ROUTE[screen];", "}", "");
  lines.push("export const SCREEN_ROUTE_PATTERNS: readonly string[] = [");
  for (const screen of screens.filter((s) => s.route !== "*")) lines.push(`${quoted(screen.route)},`);
  lines.push("];", "", "export const WEB_SCREEN_ROUTES: readonly string[] = [");
  for (const screen of catalog.screens.filter((s) => s.platforms.includes("web"))) lines.push(`${quoted(screen.route)},`);
  lines.push("];", "", "export function screenOfRoute(pattern: string): ScreenName | undefined {", "return SCREEN_NAMES.find((screen) => SCREEN_ROUTE[screen] === pattern);", "}", "");
  return lines;
}

export function webEventsTs(catalog) {
  const lines = [...FIXED_TYPES, "", "export const EVENT_TYPES = ["];
  for (const event of catalog.events) lines.push(`${quoted(event.name)},`);
  lines.push("] as const;", "export type ClientEventType = (typeof EVENT_TYPES)[number];", "");
  lines.push("const EVENT_CHANNEL: Readonly<Record<ClientEventType, EventChannel>> = {");
  for (const event of catalog.events) lines.push(`${event.name}: ${quoted(event.channel)},`);
  lines.push("};", "", "export function channelOf(type: ClientEventType): EventChannel {", "return EVENT_CHANNEL[type];", "}", "");
  lines.push(...webScreensTs(catalog));
  lines.push(...FIXED_EVENT);
  for (const event of catalog.events.filter((e) => e.status === "live" && transportOn(e, "web") !== undefined)) {
    const name = `build${pascal(event.name)}`;
    if (event.channel === "discovery") {
      lines.push("", `export function ${name}(payload?: EventPayload, searchId?: string): BuiltEvent<${quoted(event.name)}> {`, `return event(${quoted(event.name)}, payload, searchId);`, "}");
    } else {
      lines.push("", `export function ${name}(payload?: EventPayload): BuiltEvent<${quoted(event.name)}> {`, `return event(${quoted(event.name)}, payload);`, "}");
    }
  }
  lines.push("");
  return lines.join("\n");
}

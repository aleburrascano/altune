import { readFileSync } from 'node:fs';

const [beforePath, afterPath] = process.argv.slice(2);
const { VERSION, BUNDLE_ID, MIN_OS } = process.env;

if (!beforePath || !afterPath || !VERSION || !BUNDLE_ID || !MIN_OS) {
  console.error(
    'usage: VERSION=… BUNDLE_ID=… MIN_OS=… check-altstore-source.mjs <apps.json before> <apps.json after>',
  );
  process.exit(2);
}

const read = (path) => JSON.parse(readFileSync(path, 'utf8'));
const before = read(beforePath);
const after = read(afterPath);
const problems = [];

const listed = after.apps?.filter((a) => a.bundleIdentifier === BUNDLE_ID) ?? [];
if (listed.length !== 1) {
  problems.push(`${afterPath} lists ${BUNDLE_ID} ${listed.length} times, want 1`);
} else {
  const [app] = listed;
  if (app.version !== VERSION) problems.push(`${BUNDLE_ID} is at ${app.version}, want ${VERSION}`);
  if (app.minOSVersion !== MIN_OS)
    problems.push(`${BUNDLE_ID} minOSVersion is ${app.minOSVersion}, want ${MIN_OS}`);
  if (app.versions?.[0]?.version !== VERSION)
    problems.push(`${BUNDLE_ID} versions[0] is not ${VERSION}`);
  if (app.versions?.[0]?.minOSVersion !== MIN_OS)
    problems.push(`${BUNDLE_ID} versions[0] minOSVersion is not ${MIN_OS}`);
  if (!/^https:\/\/github\.com\/.+\/releases\/download\/.+\.ipa$/.test(app.downloadURL ?? '')) {
    problems.push(`${BUNDLE_ID} downloadURL is not a release .ipa: ${app.downloadURL}`);
  }
}

const others = (source) => (source.apps ?? []).filter((a) => a.bundleIdentifier !== BUNDLE_ID);
const untouchedBefore = others(before).map((a) => JSON.stringify(a, null, 2));
const untouchedAfter = others(after).map((a) => JSON.stringify(a, null, 2));
if (untouchedBefore.length === 0)
  problems.push(
    `${beforePath} has no other app to compare, so nothing proves they stayed unchanged`,
  );
if (JSON.stringify(untouchedBefore) !== JSON.stringify(untouchedAfter)) {
  problems.push(`an app other than ${BUNDLE_ID} changed`);
}

const ownFields = (source) =>
  JSON.stringify(Object.entries(source).filter(([key]) => key !== 'apps'));
if (ownFields(before) !== ownFields(after)) problems.push("the source's own fields changed");

if (problems.length > 0) {
  for (const p of problems) console.error(`::error::${p}`);
  process.exit(1);
}
console.log(
  `${afterPath}: ${BUNDLE_ID} v${VERSION} (min iOS ${MIN_OS}) listed once; ${untouchedBefore.length} other app(s) unchanged`,
);

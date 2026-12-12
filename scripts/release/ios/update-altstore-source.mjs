import { readFileSync, writeFileSync } from 'node:fs';

const env = (name, fallback) => process.env[name] || fallback;

const VERSION = process.env.VERSION;
const SIZE = Number(process.env.SIZE);
const REPO = process.env.REPO;
const BUNDLE_ID = env('BUNDLE_ID', 'com.altune.app');
const MIN_OS = env('MIN_OS', '15.1');
const APP_NAME = env('APP_NAME', 'Altune');
const APP_SUBTITLE = env('APP_SUBTITLE', 'Self-hosted owned-library music streaming.');
const TAG_PREFIX = env('TAG_PREFIX', 'v');
const IPA_NAME = env('IPA_NAME', 'Altune.ipa');
const SOURCE = env('SOURCE', 'apps.json');

if (!VERSION || !Number.isFinite(SIZE) || SIZE <= 0 || !REPO) {
  console.error('Missing or invalid VERSION / SIZE / REPO env');
  process.exit(1);
}

const date = new Date().toISOString().slice(0, 10);
const downloadURL = `https://github.com/${REPO}/releases/download/${TAG_PREFIX}${VERSION}/${IPA_NAME}`;

const source = JSON.parse(readFileSync(SOURCE, 'utf8'));
if (!Array.isArray(source.apps)) {
  console.error(`${SOURCE} has no apps array`);
  process.exit(1);
}

const matches = source.apps.filter((a) => a.bundleIdentifier === BUNDLE_ID);
if (matches.length > 1) {
  console.error(`${SOURCE} lists ${BUNDLE_ID} ${matches.length} times`);
  process.exit(1);
}

let app = matches[0];
let created = false;
if (!app) {
  const sibling = source.apps[0] ?? {};
  app = {
    name: APP_NAME,
    bundleIdentifier: BUNDLE_ID,
    developerName: sibling.developerName,
    subtitle: APP_SUBTITLE,
    localizedDescription: sibling.localizedDescription,
    iconURL: sibling.iconURL,
    tintColor: sibling.tintColor,
    category: sibling.category ?? 'music',
    screenshotURLs: [],
    versions: [],
  };
  source.apps.push(app);
  created = true;
}

const entry = {
  version: VERSION,
  date,
  localizedDescription: `${APP_NAME} v${VERSION}`,
  downloadURL,
  size: SIZE,
  minOSVersion: MIN_OS,
};

app.versions = Array.isArray(app.versions) ? app.versions : [];
app.versions = app.versions.filter((v) => v.version !== VERSION);
app.versions.unshift(entry);

app.version = VERSION;
app.versionDate = date;
app.versionDescription = entry.localizedDescription;
app.downloadURL = downloadURL;
app.size = SIZE;
app.minOSVersion = MIN_OS;

writeFileSync(SOURCE, `${JSON.stringify(source, null, 2)}\n`);
console.log(
  `${SOURCE} ${created ? 'gained' : 'updated'} ${BUNDLE_ID} → v${VERSION} (${SIZE} bytes, min iOS ${MIN_OS})`,
);

const expoConfig = require('eslint-config-expo/flat');
const tsPlugin = require('@typescript-eslint/eslint-plugin');
const tsParser = require('@typescript-eslint/parser');
const house = require('eslint-config-house-ts');
function noUnsafeRulesFor(files) {
  return {
    files,
    plugins: { '@typescript-eslint': tsPlugin },
    languageOptions: {
      parser: tsParser,
      parserOptions: { projectService: true, tsconfigRootDir: __dirname },
    },
    rules: {
      '@typescript-eslint/no-unsafe-assignment': 'error',
      '@typescript-eslint/no-unsafe-member-access': 'error',
      '@typescript-eslint/no-unsafe-return': 'error',
      '@typescript-eslint/no-unsafe-argument': 'error',
      '@typescript-eslint/no-unsafe-call': 'error',
    },
  };
}

const typedLinting = [
  {
    files: ['src/**/*.{ts,tsx}'],
    ignores: ['**/__tests__/**'],
    plugins: { '@typescript-eslint': tsPlugin },
    languageOptions: {
      parser: tsParser,
      parserOptions: { projectService: true, tsconfigRootDir: __dirname },
    },
    rules: {
      '@typescript-eslint/no-floating-promises': 'error',
      '@typescript-eslint/no-misused-promises': 'error',
      '@typescript-eslint/await-thenable': 'error',
      '@typescript-eslint/no-misused-spread': 'error',
      '@typescript-eslint/use-unknown-in-catch-callback-variable': 'error',
      '@typescript-eslint/no-unnecessary-type-assertion': 'error',
      '@typescript-eslint/ban-ts-comment': 'error',
      '@typescript-eslint/no-array-delete': 'error',
      '@typescript-eslint/no-base-to-string': 'error',
      '@typescript-eslint/no-duplicate-enum-values': 'error',
      '@typescript-eslint/no-extraneous-class': 'error',
      '@typescript-eslint/no-for-in-array': 'error',
      '@typescript-eslint/no-implied-eval': 'error',
      '@typescript-eslint/no-misused-new': 'error',
      '@typescript-eslint/no-mixed-enums': 'error',
      '@typescript-eslint/no-namespace': 'error',
      '@typescript-eslint/no-non-null-asserted-nullish-coalescing': 'error',
      '@typescript-eslint/no-non-null-asserted-optional-chain': 'error',
      '@typescript-eslint/no-redundant-type-constituents': 'error',
      '@typescript-eslint/no-this-alias': 'error',
      '@typescript-eslint/no-unnecessary-template-expression': 'error',
      '@typescript-eslint/no-unnecessary-type-constraint': 'error',
      '@typescript-eslint/no-unnecessary-type-conversion': 'error',
      '@typescript-eslint/no-unsafe-declaration-merging': 'error',
      '@typescript-eslint/no-unsafe-enum-comparison': 'error',
      '@typescript-eslint/no-unsafe-function-type': 'error',
      '@typescript-eslint/no-unsafe-unary-minus': 'error',
      'no-unused-expressions': 'off',
      '@typescript-eslint/no-unused-expressions': [
        'error',
        { allowShortCircuit: true, enforceForJSX: true },
      ],
      '@typescript-eslint/no-useless-default-assignment': 'error',
      '@typescript-eslint/prefer-as-const': 'error',
      '@typescript-eslint/prefer-literal-enum-member': 'error',
      '@typescript-eslint/prefer-namespace-keyword': 'error',
      '@typescript-eslint/prefer-promise-reject-errors': 'error',
      '@typescript-eslint/prefer-reduce-type-parameter': 'error',
      '@typescript-eslint/prefer-return-this-type': 'error',
      '@typescript-eslint/related-getter-setter-pairs': 'error',
      '@typescript-eslint/restrict-plus-operands': 'error',
      '@typescript-eslint/restrict-template-expressions': 'error',
      '@typescript-eslint/return-await': 'error',
      '@typescript-eslint/triple-slash-reference': 'error',
      '@typescript-eslint/unified-signatures': 'error',
      '@typescript-eslint/switch-exhaustiveness-check': 'error',
      '@typescript-eslint/adjacent-overload-signatures': 'error',
      '@typescript-eslint/ban-tslint-comment': 'error',
      '@typescript-eslint/class-literal-property-style': 'error',
      '@typescript-eslint/consistent-generic-constructors': 'error',
      '@typescript-eslint/consistent-indexed-object-style': 'error',
      '@typescript-eslint/no-confusing-non-null-assertion': 'error',
      '@typescript-eslint/prefer-find': 'error',
      '@typescript-eslint/prefer-for-of': 'error',
      '@typescript-eslint/prefer-function-type': 'error',
      '@typescript-eslint/prefer-includes': 'error',
      '@typescript-eslint/prefer-string-starts-ends-with': 'error',
      'react-hooks/void-use-memo': 'error',
      '@typescript-eslint/prefer-nullish-coalescing': 'error',
      '@typescript-eslint/prefer-regexp-exec': 'error',
      '@typescript-eslint/no-invalid-void-type': 'error',
      '@typescript-eslint/no-duplicate-type-constituents': 'error',
      '@typescript-eslint/no-unnecessary-type-arguments': 'error',
      '@typescript-eslint/no-unnecessary-type-parameters': 'error',
    },
  },
  noUnsafeRulesFor(['src/**/*.{ts,tsx}']),
];

const WITHOUT_TYPE_INFO = process.env.ESLINT_WITHOUT_TYPES === '1';

const needsTypeInfo = (ruleName) => {
  const prefix = '@typescript-eslint/';
  return (
    ruleName.startsWith(prefix) &&
    tsPlugin.rules[ruleName.slice(prefix.length)]?.meta.docs.requiresTypeChecking === true
  );
};

const withoutTypeInfo = (block) => {
  if (!WITHOUT_TYPE_INFO) return block;
  const { projectService, ...parserOptions } = block.languageOptions?.parserOptions ?? {};
  return {
    ...block,
    ...(block.languageOptions && {
      languageOptions: { ...block.languageOptions, parserOptions },
    }),
    ...(block.rules && {
      rules: Object.fromEntries(
        Object.entries(block.rules).filter(([name]) => !needsTypeInfo(name)),
      ),
    }),
  };
};

const TEST_FILES = ['**/__tests__/**'];

const FILES_WHERE_EXPO_GO_FORCES_CONDITIONAL_REQUIRE = [
  'src/features/playback/adapters/startPlaybackService.ts',
  'src/features/playback/view/PlaybackProvider.tsx',
];

const PLATFORM_HOOKS_THAT_READ_BROWSER_GLOBALS = ['src/features/playback/view/useMediaSession.ts'];

const typeScriptPluginRegisteredDirectlyRatherThanViaExpoConfig = {
  files: ['**/*.{ts,tsx}'],
  plugins: { '@typescript-eslint': tsPlugin },
  languageOptions: { parser: tsParser },
  rules: {
    '@typescript-eslint/no-explicit-any': 'error',
    '@typescript-eslint/no-unused-vars': ['error', { argsIgnorePattern: '^_' }],
    '@typescript-eslint/consistent-type-imports': ['error', { prefer: 'type-imports' }],
    'react-hooks/exhaustive-deps': 'error',
  },
};

const rulesWrittenForTheWebAndWrongForReactNative = {
  rules: {
    'react/no-unescaped-entities': 'off',
  },
};

const HERMES_ABORT_MESSAGE =
  'Hermes uses the abort-controller polyfill, which lacks this. Check signal.aborted and throw an AbortError instead (see shared/apiClient/adapters/tracks.ts).';

const abortApisTheHermesPolyfillLacks = [
  { selector: "MemberExpression[property.name='throwIfAborted']", message: HERMES_ABORT_MESSAGE },
  {
    selector: "MemberExpression[object.name='AbortSignal'][property.name='any']",
    message: HERMES_ABORT_MESSAGE,
  },
  {
    selector: "MemberExpression[object.name='AbortSignal'][property.name='timeout']",
    message: HERMES_ABORT_MESSAGE,
  },
];

const DEADLINES_GO_THROUGH_WITH_DEADLINE =
  'Use withDeadline(work, ms, { onExpire }) from @shared/timing instead of Promise.race: it clears its timer and hands a late failure to onLate (see apps/expo/src/README.md).';

const HTTP_STATUS_BY_NAME =
  'Compare an HTTP status through failureKindOf(error) or a named constant from @shared/failure/core/httpStatus, never a bare number (see apps/expo/src/README.md).';

const STALE_BY_NAME =
  'Say when a query goes stale with a named policy from @shared/query: STALE.untilEvent, STALE.minute, STALE.halfHour, STALE.day, STALE.now or STALE.default, never a bare number, a sum or Infinity (see apps/expo/src/shared/query/README.md).';

const syntaxBannedEverywhere = [
  ...abortApisTheHermesPolyfillLacks,
  {
    selector:
      'CallExpression[callee.property.name=/^toLocale(Lower|Upper)Case$/][arguments.length=0]',
    message:
      'Case folding without a locale follows the device (Turkish folds I to a dotless i): pass the locale, or use toLowerCase / toUpperCase for text that is not shown to the user.',
  },
  {
    selector:
      'BinaryExpression:matches([operator="==="], [operator="!=="]):has(MemberExpression[property.name=/^acquisition(_s|S)tatus$/]) > Literal[value=/^(ready|pending|failed)$/]',
    message:
      'Ask the acquisition predicate, not the raw status: isReady, isPending, isFailed or canRetry from @shared/catalog; whether an acquisition event is stale is nextLifecycle in @features/download (see apps/expo/src/features/download/README.md).',
  },
  {
    selector:
      'BinaryExpression:matches([left.property.name=/[sS]tatus$/], [left.name=/[sS]tatus$/]) > Literal.right[value>=100][value<600]',
    message: HTTP_STATUS_BY_NAME,
  },
  {
    selector:
      'BinaryExpression:matches([right.property.name=/[sS]tatus$/], [right.name=/[sS]tatus$/]) > Literal.left[value>=100][value<600]',
    message: HTTP_STATUS_BY_NAME,
  },
  {
    selector:
      'SwitchStatement:matches([discriminant.property.name=/[sS]tatus$/], [discriminant.name=/[sS]tatus$/]) > SwitchCase > Literal.test[value>=100][value<600]',
    message: HTTP_STATUS_BY_NAME,
  },
  {
    selector:
      'VariableDeclarator[id.name=/(STATUSES|[sS]tatuses)$/] Literal[value>=100][value<600]',
    message: HTTP_STATUS_BY_NAME,
  },
  {
    selector:
      ":matches(Property[key.name='staleTime'], Property[key.value='staleTime']) > :matches(Literal, Identifier[name='Infinity'], BinaryExpression, UnaryExpression, MemberExpression[object.name='Number'])",
    message: STALE_BY_NAME,
  },
  {
    selector: "CallExpression[callee.object.name='Promise'][callee.property.name='race']",
    message: DEADLINES_GO_THROUGH_WITH_DEADLINE,
  },
];

const NO_MODULE_STATE = `Module-level state hides a dependency from the root: build the instance in src/mobile and pass it down (see apps/expo/src/mobile/README.md). A read-only lookup table is typed ReadonlySet or ReadonlyMap. Read apps/expo/src/README.md.`;

const MUTABLE_COLLECTION = '/^(Map|Set|WeakMap|WeakSet)$/';

const READONLY_TYPE =
  ':not([id.typeAnnotation.typeAnnotation.typeName.name=/^Readonly(Map|Set)$/])';

const moduleStateSelectors = [
  { selector: "Program > VariableDeclaration[kind='let']", message: NO_MODULE_STATE },
  {
    selector: "Program > ExportNamedDeclaration > VariableDeclaration[kind='let']",
    message: NO_MODULE_STATE,
  },
  {
    selector: `Program > VariableDeclaration > VariableDeclarator[init.type='NewExpression'][init.callee.name=${MUTABLE_COLLECTION}]${READONLY_TYPE}`,
    message: NO_MODULE_STATE,
  },
  {
    selector: `Program > ExportNamedDeclaration > VariableDeclaration > VariableDeclarator[init.type='NewExpression'][init.callee.name=${MUTABLE_COLLECTION}]${READONLY_TYPE}`,
    message: NO_MODULE_STATE,
  },
  {
    selector:
      "Program > :matches(VariableDeclaration, ExportNamedDeclaration > VariableDeclaration) > VariableDeclarator:matches([init.callee.name='create'], [init.callee.callee.name='create'])",
    message: NO_MODULE_STATE,
  },
];

const SERVER_OWNS_THE_RULES =
  'The server decides what matches and what comes first: read owned_count, identity_key and the sort parameter it sends, never fold, compare or order names here (see "What the client never derives" in apps/expo/src/shared/catalog/README.md).';

const SORT_BY_A_NUMBER =
  'The one sort allowed is an arrow comparator that subtracts two numbers: TypeScript rejects subtracting strings, so it cannot order by name.';

const rulesComeFromTheServer = [
  {
    selector: 'CallExpression[callee.property.name=/^(localeCompare|normalize)$/]',
    message: SERVER_OWNS_THE_RULES,
  },
  { selector: "Identifier[name='normalizeForCompare']", message: SERVER_OWNS_THE_RULES },
  {
    selector:
      "CallExpression[callee.property.name=/^(sort|toSorted)$/]:not([arguments.0.type='ArrowFunctionExpression'][arguments.0.body.operator='-'])",
    message: `${SERVER_OWNS_THE_RULES} ${SORT_BY_A_NUMBER}`,
  },
];

const compositionRootNeverDerivesTheRules = {
  name: 'compositionRootNeverDerivesTheRules',
  files: ['src/mobile/**/*.{ts,tsx}'],
  ignores: TEST_FILES,
  rules: {
    'no-restricted-syntax': ['error', ...syntaxBannedEverywhere, ...rulesComeFromTheServer],
  },
};

const noModuleLevelState = {
  name: 'noModuleLevelState',
  files: ['src/**/*.{ts,tsx}'],
  ignores: [...TEST_FILES, 'src/mobile/**'],
  rules: {
    'no-restricted-syntax': [
      'error',
      ...syntaxBannedEverywhere,
      ...moduleStateSelectors,
      ...rulesComeFromTheServer,
    ],
  },
};

const noAbortApisTheHermesPolyfillLacks = {
  name: 'noAbortApisTheHermesPolyfillLacks',
  files: ['src/**/*.{ts,tsx}'],
  rules: {
    'no-restricted-syntax': ['error', ...syntaxBannedEverywhere],
  },
};

const noEmptyBlocks = {
  name: 'noEmptyBlocks',
  files: ['**/*.{ts,tsx,js,mjs,cjs}'],
  rules: {
    'no-empty': ['error', { allowEmptyCatch: false }],
  },
};

const noInlinePlatformBranchesInFeatureUi = {
  name: 'noInlinePlatformBranchesInFeatureUi',
  files: [
    'src/features/*/ui/**/*.{ts,tsx}',
    'src/features/*/view/**/*.{ts,tsx}',
    'src/app/**/*.{ts,tsx}',
  ],
  ignores: TEST_FILES,
  rules: {
    'no-restricted-syntax': [
      'error',
      ...syntaxBannedEverywhere,
      ...moduleStateSelectors,
      ...rulesComeFromTheServer,
      {
        selector: "MemberExpression[object.name='Platform'][property.name='OS']",
        message:
          'Feature UI must stay platform-neutral: split this into Foo.tsx + Foo.web.tsx, or move the divergent capability behind a port in src/shared/.',
      },
      {
        selector: "MemberExpression[object.name='Keyboard'][property.name='dismiss']",
        message:
          'Feature UI must stay platform-neutral: split this into Foo.tsx + Foo.web.tsx, or move the divergent capability behind a port in src/shared/.',
      },
    ],
  },
};

const BROWSER_GLOBALS = ['window', 'document', 'localStorage', 'navigator'];

const browserGlobalsOnlyInWebCode = {
  name: 'browserGlobalsOnlyInWebCode',
  files: ['src/**/*.{ts,tsx}'],
  ignores: [
    ...TEST_FILES,
    ...PLATFORM_HOOKS_THAT_READ_BROWSER_GLOBALS,
    'src/**/web/**',
    'src/**/*.web.{ts,tsx}',
  ],
  rules: {
    'no-restricted-globals': [
      'error',
      ...BROWSER_GLOBALS.map((name) => ({
        name,
        message: 'Browser globals live only in .web.ts(x) files or web/ folders.',
      })),
    ],
  },
};

const reactCompilerRulesRestoredToErrors = {
  rules: {
    'react-hooks/refs': 'error',
    'react-hooks/purity': 'error',
    'react-hooks/set-state-in-effect': 'error',
  },
};

const relaxationsForJestModuleMockingAndInlineMockComponents = {
  files: TEST_FILES,
  rules: {
    '@typescript-eslint/no-require-imports': 'off',
    'react/display-name': 'off',
    'import/no-named-as-default-member': 'off',
  },
};

const relaxationForNativeModulesExpoGoDoesNotBundle = {
  files: FILES_WHERE_EXPO_GO_FORCES_CONDITIONAL_REQUIRE,
  rules: {
    '@typescript-eslint/no-require-imports': 'off',
  },
};

const mechanicalStyleEnforcedEverywhere = [
  {
    files: ['src/**/*.{ts,tsx}'],
    ignores: TEST_FILES,
    rules: {
      'no-else-return': ['error', { allowElseIf: false }],
      'id-match': ['error', '^(?!data$)', { properties: false, onlyDeclarations: true }],
      'id-denylist': [
        'error',
        'handler',
        'manager',
        'helper',
        'util',
        'process',
        'doWork',
        'result',
        'temp',
        'arr',
        'val',
        'foo',
      ],
      '@typescript-eslint/unbound-method': 'error',
      '@typescript-eslint/no-non-null-assertion': 'error',
      '@typescript-eslint/no-unnecessary-condition': 'error',
      '@typescript-eslint/strict-boolean-expressions': 'error',
    },
  },
  ...house.configs.recommended,
  ...house.configs.typed.map((block) => ({
    ...block,
    files: typedLinting[0].files,
    ignores: typedLinting[0].ignores,
    languageOptions: typedLinting[0].languageOptions,
  })),
].map(withoutTypeInfo);

const localPlugin = {
  rules: {
    'no-raw-style-numbers': require('./eslint/rules/no-raw-style-numbers'),
    'test-imports-through-doors': require('./eslint/rules/test-imports-through-doors'),
    'one-home-per-effect': require('./eslint/rules/one-home-per-effect'),
    'no-type-assertions': require('../web/eslint/rules/no-type-assertions.js').default,
    'no-boolean-flag-parameter': require('../web/eslint/rules/no-boolean-flag-parameter.js').default,
    'no-handwritten-wire-literals': require('../web/eslint/rules/no-handwritten-wire-literals.js').default,
    'readonly-array-inputs': require('../web/eslint/rules/readonly-array-inputs.js').default,
    'no-handwritten-wire-shape': require('./eslint/rules/no-handwritten-wire-shape'),
  },
};

const WIRE_AGGREGATES_BUILT_IN_JEST_FACTORIES = {
  TrackResponse: {
    keys: ['id', 'title', 'artist', 'added_at', 'acquisition_status'],
    builder: 'trackResponseFactory',
  },
  ListTracksResponse: {
    keys: ['items', 'total', 'limit', 'offset', 'has_more'],
    builder: 'listTracksResponseFactory',
  },
  PlaylistResponse: {
    keys: ['id', 'name', 'track_count', 'preview_artwork_urls', 'created_at', 'updated_at'],
    builder: 'playlistResponseFactory',
  },
  PlaylistDetailResponse: {
    keys: [
      'id',
      'name',
      'track_count',
      'preview_artwork_urls',
      'created_at',
      'updated_at',
      'tracks',
      'total_duration_seconds',
    ],
    builder: 'playlistDetailResponseFactory',
  },
  DiscoveryResult: {
    keys: ['kind', 'title', 'confidence', 'sources', 'extras'],
    builder: 'discoveryResultFactory',
  },
  DiscoverySearchResponse: {
    keys: ['query', 'query_norm', 'results', 'sections', 'providers'],
    builder: 'discoverySearchResponseFactory',
  },
};

const testsBuildWireAggregatesThroughFactories = {
  name: 'testsBuildWireAggregatesThroughFactories',
  files: ['**/__tests__/**/*.{ts,tsx,js}', 'jest/**/*.{ts,tsx}'],
  plugins: { local: localPlugin },
  languageOptions: { parser: tsParser, parserOptions: { ecmaFeatures: { jsx: true } } },
  rules: {
    'local/no-handwritten-wire-literals': [
      'error',
      { types: WIRE_AGGREGATES_BUILT_IN_JEST_FACTORIES },
    ],
  },
};

const noBooleanFlagParameters = {
  files: ['src/**/*.{ts,tsx}'],
  ignores: ['**/__tests__/**'],
  plugins: { local: localPlugin },
  languageOptions: { parser: tsParser },
  rules: { 'local/no-boolean-flag-parameter': 'error' },
};

const noTypeAssertionsAnywhere = {
  files: ['**/*.{ts,tsx}'],
  plugins: { local: localPlugin },
  languageOptions: { parser: tsParser },
  rules: { 'local/no-type-assertions': 'error' },
};

const oneFormForObjectShapes = {
  files: ['**/*.{ts,tsx}'],
  plugins: { '@typescript-eslint': tsPlugin },
  languageOptions: { parser: tsParser },
  rules: {
    '@typescript-eslint/consistent-type-definitions': ['error', 'interface'],
    '@typescript-eslint/array-type': ['error', { default: 'array', readonly: 'array' }],
  },
};

const arraysThatComeInAreReadonly = {
  files: ['src/**/*.{ts,tsx}'],
  ignores: TEST_FILES,
  plugins: { local: localPlugin },
  languageOptions: { parser: tsParser },
  rules: { 'local/readonly-array-inputs': 'error' },
};

const serverShapesComeFromTheSpec = {
  files: ['src/**/*.{ts,tsx}'],
  plugins: { local: localPlugin },
  languageOptions: { parser: tsParser },
  rules: { 'local/no-handwritten-wire-shape': 'error' },
};

const noInlineConfigAnywhere = {
  files: ['**/*.{ts,tsx,js,jsx,mjs,cjs}'],
  linterOptions: { noInlineConfig: true },
};

const noRawStyleNumbers = {
  files: ['src/**/*.{ts,tsx}'],
  ignores: [
    ...TEST_FILES,
    'src/shared/ui/theme/**',
    'src/shared/ui/core/theme/**',
    'src/shared/ui/view/theme/**',
  ],
  plugins: { local: localPlugin },
  rules: { 'local/no-raw-style-numbers': 'error' },
};

const AUTH_API_FETCH_HOME = ['src/shared/auth/adapters/http/authClient.ts'];

const EFFECT_HOMES = {
  clock: ['src/shared/timing/core/wallClock.ts'],
  http: ['src/shared/apiClient/adapters/http.ts', ...AUTH_API_FETCH_HOME],
  console: ['src/shared/log/shell/log.ts'],
  secureStore: ['src/shared/auth/adapters/storage/authStorage.ts'],
  webStorage: ['src/shared/files/adapters/storage/browserStorage.ts'],
  asyncStorage: [],
};

const oneHomePerEffect = {
  files: ['src/**/*.{ts,tsx}'],
  ignores: TEST_FILES,
  plugins: { local: localPlugin },
  rules: { 'local/one-home-per-effect': ['error', { homes: EFFECT_HOMES }] },
};

const consoleNeverInTests = {
  name: 'consoleNeverInTests',
  files: ['src/**/__tests__/**/*.{ts,tsx}'],
  rules: { 'no-console': 'error' },
};

const READ_THE_RULES = 'Read apps/expo/src/README.md.';

const PURE_PACKAGES = ['@tanstack/react-query', 'zustand'];

const UI_PACKAGES = [
  'react',
  'react-dom',
  'react-native',
  'react-native-web',
  'react-native-gesture-handler',
  'react-native-reanimated',
  'react-native-safe-area-context',
  'react-native-screens',
  'react-native-svg',
  'react-native-worklets',
  'expo-blur',
  'expo-image',
  'expo-linear-gradient',
  'expo-status-bar',
  'lucide-react-native',
  '@expo-google-fonts/',
];

const PROJECT_IMPORTS = ['\\.', '@/', '@features/', '@shared/'];

const IMAGE_IMPORTS = ['@assets/'];

const importPattern = (name) => (name.endsWith('/') ? name : `${name}(?:/|$)`);

const importsAnyOf = (names) => `^(?:${names.map(importPattern).join('|')})`;

const importsNoneOf = (names) => `^(?!${names.map(importPattern).join('|')})`;

const partFiles = (part) => [`src/{features,shared}/*/${part}/**/*.{ts,tsx}`];

const uiFrameworkOnlyInView = {
  regex: importsAnyOf(UI_PACKAGES),
  message: `Only view/ imports the UI framework. ${READ_THE_RULES}`,
};

const plainPartPatterns = [
  uiFrameworkOnlyInView,
  {
    regex: importsNoneOf([...PROJECT_IMPORTS, ...UI_PACKAGES, ...PURE_PACKAGES]),
    message: `core/, shell/ and ports/ import no package but ${PURE_PACKAGES.join(' and ')}: I/O belongs in adapters/. ${READ_THE_RULES}`,
  },
];

const plainPartsImportOnlyPurePackages = {
  name: 'plainPartsImportOnlyPurePackages',
  files: ['core', 'shell', 'ports'].flatMap(partFiles),
  ignores: TEST_FILES,
  rules: {
    'no-restricted-imports': ['error', { patterns: plainPartPatterns }],
  },
};

const coreNeverImportsView = {
  name: 'coreNeverImportsView',
  files: partFiles('core'),
  ignores: TEST_FILES,
  rules: {
    'no-restricted-imports': [
      'error',
      {
        patterns: [
          ...plainPartPatterns,
          {
            regex: '^(?:(?:@features|@shared)/[^/]+|\\.{1,2}(?:/.*)?)/view(?:/|$)',
            message: `core/ never imports view/: it is plain logic with no React. Move what core needs out of view/ into core/, and let view/ import it. ${READ_THE_RULES}`,
          },
        ],
      },
    ],
  },
};

const viewPackagePattern = {
  regex: importsNoneOf([...PROJECT_IMPORTS, ...IMAGE_IMPORTS, ...UI_PACKAGES, ...PURE_PACKAGES]),
  message: `view/ imports no package but the UI framework, ${PURE_PACKAGES.join(' and ')}: a package that does I/O belongs in adapters/. ${READ_THE_RULES}`,
};

const viewImportsOnlyTheUiFramework = {
  name: 'viewImportsOnlyTheUiFramework',
  files: partFiles('view'),
  ignores: TEST_FILES,
  rules: {
    'no-restricted-imports': ['error', { patterns: [viewPackagePattern] }],
  },
};

const SCREEN_FILES = ['src/app/**/*.{ts,tsx}', 'src/mobile/view/**/*.tsx'];

const networkLayerPatterns = [
  {
    regex: '^@shared/apiClient(?:/|$)',
    message: `A screen never imports the network layer: it asks a hook in view/ for data. ${READ_THE_RULES}`,
  },
  {
    regex: '^@(?:features|shared)/[^/]+/(?:adapters|shell)(?:/|$)',
    message: `A screen never imports adapters/ or shell/: it asks a hook in view/ for data. ${READ_THE_RULES}`,
  },
];

const networkLayerPaths = [
  {
    name: '@shared/auth',
    importNames: [
      'createAppAuth',
      'createAuthClient',
      'appAuthParts',
      'AppAuth',
      'AuthClient',
      'withAuthDeadline',
      'withinAuthDeadline',
    ],
    message: `A screen never calls the auth network layer: it uses a hook in view/. ${READ_THE_RULES}`,
  },
];

const SERVER_TYPE_NAMES = [
  'AcquisitionTransition',
  'AddTracksToPlaylistRequest',
  'AddTracksToPlaylistResponse',
  'AlbumGroup',
  'ArtistContentResponse',
  'ArtistGroup',
  'CatalogSourceRef',
  'ContentFetchResponse',
  'CreatePlaylistRequest',
  'CreateTrackRequest',
  'DeezerEnrichmentResponse',
  'DiscoveryProviderInfo',
  'DiscoveryResult',
  'DiscoverySearchHistoryResponse',
  'DiscoverySearchResponse',
  'DiscoverySource',
  'DiscoverySuggestResponse',
  'DiscoverySuggestion',
  'EnrichmentResponse',
  'FailedAcquisition',
  'FeaturedArtist',
  'Favorite',
  'FavoriteRef',
  'FavoriteTarget',
  'FavoritesResponse',
  'ListPlaylistsResponse',
  'ListTracksResponse',
  'PlaylistDetailResponse',
  'PlaylistResponse',
  'RelatedGroup',
  'RemoveTracksFromPlaylistRequest',
  'RemoveTracksFromPlaylistResponse',
  'ResultSection',
  'SearchHistoryItem',
  'TrackAcquisition',
  'TrackFields',
  'TrackResponse',
  'UnreleasedAudioLink',
  'UnreleasedSearchHit',
  'UnreleasedSearchResponse',
  'UnreleasedTrack',
  'UnreleasedTracksResponse',
  'UnreleasedVersion',
];

const componentsTakePlainPropsPatterns = [
  {
    regex: '^@shared/wire(?:/|$)',
    message: `A component never imports the server's types: it takes plain props, and a hook or core/ presenter maps the server data to them. ${READ_THE_RULES}`,
  },
  {
    regex: '^@(?:features|shared)/',
    importNames: SERVER_TYPE_NAMES,
    message: `A component never takes a server type: it takes plain props, and a hook or core/ presenter maps the server data to them. ${READ_THE_RULES}`,
  },
];

const screensNeverImportTheNetworkLayer = {
  name: 'screensNeverImportTheNetworkLayer',
  files: SCREEN_FILES,
  ignores: TEST_FILES,
  rules: {
    'no-restricted-imports': [
      'error',
      {
        paths: networkLayerPaths,
        patterns: [...networkLayerPatterns, ...componentsTakePlainPropsPatterns],
      },
    ],
  },
};

const viewComponentsKeepTheViewPackageRule = {
  name: 'viewComponentsKeepTheViewPackageRule',
  files: ['src/{features,shared}/*/view/**/*.tsx'],
  ignores: TEST_FILES,
  rules: {
    'no-restricted-imports': [
      'error',
      {
        paths: networkLayerPaths,
        patterns: [
          viewPackagePattern,
          ...networkLayerPatterns,
          ...componentsTakePlainPropsPatterns,
        ],
      },
    ],
  },
};

const adaptersDrawNothing = {
  name: 'adaptersDrawNothing',
  files: partFiles('adapters'),
  ignores: TEST_FILES,
  rules: {
    'no-restricted-imports': ['error', { patterns: [uiFrameworkOnlyInView] }],
  },
};

const JSX_ONLY_IN_VIEW = `Only view/ draws JSX. ${READ_THE_RULES}`;

const jsxOnlyInView = {
  name: 'jsxOnlyInView',
  files: ['core', 'shell', 'ports', 'adapters'].flatMap(partFiles),
  ignores: TEST_FILES,
  rules: {
    'no-restricted-syntax': [
      'error',
      ...syntaxBannedEverywhere,
      ...moduleStateSelectors,
      ...rulesComeFromTheServer,
      { selector: 'JSXElement', message: JSX_ONLY_IN_VIEW },
      { selector: 'JSXFragment', message: JSX_ONLY_IN_VIEW },
    ],
  },
};

const testsImportThroughDoors = {
  name: 'testsImportThroughDoors',
  files: ['src/**/__tests__/**/*.{ts,tsx}'],
  plugins: { local: localPlugin },
  rules: { 'local/test-imports-through-doors': 'error' },
};

const PATCHES = [
  ['jest', 'mock'],
  ['jest', 'doMock'],
  ['jest', 'spyOn'],
  ['jest', 'unstable_mockModule'],
  ['vi', 'mock'],
  ['vi', 'doMock'],
  ['vi', 'spyOn'],
];

const NO_CLOCK_WAITS =
  'A test never waits on the real clock (setTimeout, setInterval, setImmediate, node:timers): it flushes with flushPromises from @testing/flushPromises, waits on the condition with waitFor, or runs jest.useFakeTimers and advances time (see apps/expo/src/README.md).';

const TIMER_NAMES = '/^(setTimeout|setInterval|setImmediate)$/';
const TIMER_HOSTS = '/^(global|globalThis|window|self)$/';
const NODE_TIMERS = '/^(node:)?timers(.promises)?$/';

const clockWaitSelectors = [
  { selector: `CallExpression[callee.name=${TIMER_NAMES}]`, message: NO_CLOCK_WAITS },
  { selector: `ImportExpression[source.value=${NODE_TIMERS}]`, message: NO_CLOCK_WAITS },
  { selector: `ExportNamedDeclaration[source.value=${NODE_TIMERS}]`, message: NO_CLOCK_WAITS },
  { selector: `ExportAllDeclaration[source.value=${NODE_TIMERS}]`, message: NO_CLOCK_WAITS },
  {
    selector: `CallExpression[callee.object.name=${TIMER_HOSTS}][callee.property.name=${TIMER_NAMES}]`,
    message: NO_CLOCK_WAITS,
  },
  { selector: `ImportDeclaration[source.value=${NODE_TIMERS}]`, message: NO_CLOCK_WAITS },
  {
    selector: `CallExpression[callee.name='require'][arguments.0.value=${NODE_TIMERS}]`,
    message: NO_CLOCK_WAITS,
  },
];

const testsNeverWaitOnTheClock = {
  name: 'testsNeverWaitOnTheClock',
  files: ['src/**/__tests__/**/*.{ts,tsx}', '__tests__/**/*.{ts,tsx}'],
  rules: { 'no-restricted-syntax': ['error', ...syntaxBannedEverywhere, ...clockWaitSelectors] },
};

const setupTestsNeverWaitOnTheClock = {
  name: 'setupTestsNeverWaitOnTheClock',
  files: ['jest/__tests__/**/*.{ts,tsx}'],
  rules: { 'no-restricted-syntax': ['error', ...clockWaitSelectors] },
};

const testsPassFakesInNeverPatch = {
  name: 'testsPassFakesInNeverPatch',
  files: ['**/__tests__/**/*.{ts,tsx,js}', 'jest/**/*.{ts,tsx,js}'],
  rules: {
    'no-restricted-properties': [
      'error',
      ...PATCHES.map(([object, property]) => ({
        object,
        property,
        message: `Tests pass fakes in through the module's create*(deps) door and never patch what it imports. ${READ_THE_RULES}`,
      })),
    ],
  },
};

const ENV_READ_BAN = {
  object: 'process',
  property: 'env',
  message: `Only src/mobile, the composition root, reads process.env and passes the values down. ${READ_THE_RULES}`,
};

const INVALIDATION_BAN = {
  property: 'invalidateQueries',
  message: `A server event is the one home for what changed (EVENT_INVALIDATES in src/shared/events); a mutation patches and rolls back, and where no event exists it names the keys with refetchWithoutEvent from @shared/query. ${READ_THE_RULES}`,
};

const INVALIDATION_HOMES = ['src/shared/events/**', 'src/shared/query/shell/**'];

const invalidationOnlyInItsHomes = {
  name: 'invalidationOnlyInItsHomes',
  files: ['src/**/*.{ts,tsx}'],
  ignores: [...TEST_FILES, ...INVALIDATION_HOMES],
  rules: { 'no-restricted-properties': ['error', INVALIDATION_BAN] },
};

const onlyTheCompositionRootReadsTheEnvironment = {
  name: 'onlyTheCompositionRootReadsTheEnvironment',
  files: ['src/**/*.{ts,tsx}'],
  ignores: [...TEST_FILES, 'src/mobile/**', ...INVALIDATION_HOMES],
  rules: { 'no-restricted-properties': ['error', ENV_READ_BAN, INVALIDATION_BAN] },
};

const compositionRootRuleInTheInvalidationHomes = {
  name: 'compositionRootRuleInTheInvalidationHomes',
  files: INVALIDATION_HOMES.map((home) => `${home}/*.{ts,tsx}`),
  ignores: TEST_FILES,
  rules: { 'no-restricted-properties': ['error', ENV_READ_BAN] },
};

const SRC_ONLY = 'src/**/*';

const onlyWithinSrc = (block) => {
  const isGlobalIgnores = Object.keys(block).every((key) => key === 'ignores' || key === 'name');
  if (isGlobalIgnores) return block;
  const files = block.files ?? ['**/*'];
  return { ...block, files: files.map((pattern) => [SRC_ONLY, ...[pattern].flat()]) };
};

const WARNING_SEVERITIES = new Set(['warn', 1]);

const warningsAreErrors = (block) => {
  if (!block.rules) return block;
  const rules = Object.fromEntries(
    Object.entries(block.rules).map(([name, setting]) => {
      const [severity, ...options] = [setting].flat();
      return [name, WARNING_SEVERITIES.has(severity) ? ['error', ...options] : setting];
    }),
  );
  return { ...block, rules };
};

const importsResolveFromThisFolder = {
  settings: {
    'import/resolver': {
      typescript: { project: `${__dirname}/tsconfig.json` },
    },
  },
};

const styleRulesConfig = [
  ...expoConfig.map(warningsAreErrors),
  ...typedLinting.map(withoutTypeInfo),
  typeScriptPluginRegisteredDirectlyRatherThanViaExpoConfig,
  rulesWrittenForTheWebAndWrongForReactNative,
  noAbortApisTheHermesPolyfillLacks,
  noModuleLevelState,
  compositionRootNeverDerivesTheRules,
  noInlinePlatformBranchesInFeatureUi,
  browserGlobalsOnlyInWebCode,
  reactCompilerRulesRestoredToErrors,
  relaxationsForJestModuleMockingAndInlineMockComponents,
  relaxationForNativeModulesExpoGoDoesNotBundle,
  ...mechanicalStyleEnforcedEverywhere,
];

const typedHelpersCheckedLikeSrc = withoutTypeInfo(noUnsafeRulesFor(['jest/**/*.{ts,tsx}']));

module.exports = [
  ...styleRulesConfig.map(onlyWithinSrc),
  typedHelpersCheckedLikeSrc,
  importsResolveFromThisFolder,
  noInlineConfigAnywhere,
  noTypeAssertionsAnywhere,
  oneFormForObjectShapes,
  arraysThatComeInAreReadonly,
  serverShapesComeFromTheSpec,
  noBooleanFlagParameters,
  noEmptyBlocks,
  noRawStyleNumbers,
  oneHomePerEffect,
  consoleNeverInTests,
  plainPartsImportOnlyPurePackages,
  coreNeverImportsView,
  viewImportsOnlyTheUiFramework,
  viewComponentsKeepTheViewPackageRule,
  screensNeverImportTheNetworkLayer,
  adaptersDrawNothing,
  jsxOnlyInView,
  testsImportThroughDoors,
  testsPassFakesInNeverPatch,
  testsBuildWireAggregatesThroughFactories,
  testsNeverWaitOnTheClock,
  setupTestsNeverWaitOnTheClock,
  invalidationOnlyInItsHomes,
  onlyTheCompositionRootReadsTheEnvironment,
  compositionRootRuleInTheInvalidationHomes,
  {
    ignores: ['node_modules/**', '.expo/**', 'dist/**', 'web-build/**', 'coverage/**'],
  },
];

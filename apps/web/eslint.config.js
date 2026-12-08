import js from '@eslint/js';
import globals from 'globals';
import jsxA11y from 'eslint-plugin-jsx-a11y';
import reactHooks from 'eslint-plugin-react-hooks';
import tseslint from 'typescript-eslint';
import house from './eslint/house.js';
import noBannedNoun from './eslint/rules/no-banned-noun.js';
import noBooleanFlagParameter from './eslint/rules/no-boolean-flag-parameter.js';
import noComments from './eslint/rules/no-comments.js';
import noDroppedCatchError from './eslint/rules/no-dropped-catch-error.js';
import noHandwrittenWireLiterals from './eslint/rules/no-handwritten-wire-literals.js';
import noParentRelativeImports from './eslint/rules/no-parent-relative-imports.js';
import noTestCodeInApp from './eslint/rules/no-test-code-in-app.js';
import noTypeAssertions from './eslint/rules/no-type-assertions.js';
import oneAliasPerFolder from './eslint/rules/one-alias-per-folder.js';
import oneHomePerEffect from './eslint/rules/one-home-per-effect.js';
import readonlyArrayInputs from './eslint/rules/readonly-array-inputs.js';
import readonlyProperties from './eslint/rules/readonly-properties.js';
import testImportsThroughDoors from './eslint/rules/test-imports-through-doors.js';
import topLevelFunctionDeclarations from './eslint/rules/top-level-function-declarations.js';

const tsPlugin = tseslint.plugin;
const tsParser = tseslint.parser;

const typeAwareProject = { projectService: true, tsconfigRootDir: import.meta.dirname };

function noUnsafeRulesFor(files) {
  return {
    files,
    plugins: { '@typescript-eslint': tsPlugin },
    languageOptions: { parser: tsParser, parserOptions: typeAwareProject },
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
    languageOptions: { parser: tsParser, parserOptions: typeAwareProject },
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

function needsTypeInfo(ruleName) {
  const prefix = '@typescript-eslint/';
  return (
    ruleName.startsWith(prefix) &&
    tsPlugin.rules[ruleName.slice(prefix.length)]?.meta.docs.requiresTypeChecking === true
  );
}

function withoutTypeInfo(block) {
  if (!WITHOUT_TYPE_INFO) return block;
  const parserOptions = Object.fromEntries(
    Object.entries(block.languageOptions?.parserOptions ?? {}).filter(
      ([name]) => name !== 'projectService',
    ),
  );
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
}

const TEST_FILES = ['**/__tests__/**', 'testing/**'];

const typeScriptPluginRegisteredDirectly = {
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

const DEADLINES_GO_THROUGH_START_DEADLINE =
  'Bound work with startDeadline(signal, ms) from @shared/timing instead of Promise.race: it owns the timer and clears it when the work settles (see apps/web/src/README.md).';

const HTTP_STATUS_BY_NAME =
  'Compare an HTTP status through kindOfStatus(status) or a named constant from @shared/failure, never a bare number (see apps/web/src/README.md).';

const SERVER_OWNS_THE_RULES =
  'The server decides what matches and what comes first: read the fields and the sort parameter it sends, never fold, compare or order names here (see apps/web/src/README.md).';

const SORT_BY_A_NUMBER =
  'The one sort allowed is an arrow comparator that subtracts two numbers: TypeScript rejects subtracting strings, so it cannot order by name.';

const NO_MODULE_STATE =
  'Module-level state hides a dependency from the root: build the instance in src/web and pass it down. A read-only lookup table is typed ReadonlySet or ReadonlyMap. Read apps/web/src/README.md.';

const COLOURS_COME_FROM_TOKENS =
  'No hard-coded colour: take it from the design tokens (src/generated/tokens.css), or a system colour keyword such as Canvas or CanvasText. Read apps/web/src/README.md.';

const NO_INLINE_STYLE = 'Inline style={} is banned. Use Tailwind classes and the design tokens.';

const NO_RAW_HTML = 'dangerouslySetInnerHTML is banned. Render text through React.';

const ENV_IN_THE_ROOT_ONLY =
  'Only src/web, the composition root, reads import.meta.env and passes the values down. Read apps/web/src/README.md.';

const MUTABLE_COLLECTION = '/^(Map|Set|WeakMap|WeakSet)$/';

const READONLY_TYPE =
  ':not([id.typeAnnotation.typeAnnotation.typeName.name=/^Readonly(Map|Set)$/])';

const HEX_COLOUR = '/(^|[^&\\w])#[0-9a-fA-F]{3,8}\\b/';
const COLOUR_FUNCTION = '/\\b(rgb|hsl|hwb|lab|lch|oklab|oklch)a?\\(/';
const PALETTE_UTILITY =
  '/\\b(bg|text|border|ring|outline|fill|stroke|from|via|to|divide|placeholder|accent|caret|decoration|shadow)-(slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose|white|black)\\b/';

const hardCodedColours = [HEX_COLOUR, COLOUR_FUNCTION, PALETTE_UTILITY].map((pattern) => ({
  selector: `Literal[value=${pattern}]`,
  message: COLOURS_COME_FROM_TOKENS,
}));

const markupSelectors = [
  { selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']", message: NO_RAW_HTML },
  { selector: "JSXAttribute[name.name='style']", message: NO_INLINE_STYLE },
];

const syntaxBannedEverywhere = [
  {
    selector:
      'CallExpression[callee.property.name=/^toLocale(Lower|Upper)Case$/][arguments.length=0]',
    message:
      'Case folding without a locale follows the device (Turkish folds I to a dotless i): pass the locale, or use toLowerCase / toUpperCase for text that is not shown to the user.',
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
    selector: "CallExpression[callee.object.name='Promise'][callee.property.name='race']",
    message: DEADLINES_GO_THROUGH_START_DEADLINE,
  },
  ...hardCodedColours,
  ...markupSelectors,
];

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
];

const environmentReadSelector = {
  selector:
    "MemberExpression[object.type='MetaProperty'][object.meta.name='import'][property.name='env']",
  message: ENV_IN_THE_ROOT_ONLY,
};

const JSX_ONLY_IN_VIEW = 'Only view/ draws JSX. Read apps/web/src/README.md.';

const jsxSelectors = [
  { selector: 'JSXElement', message: JSX_ONLY_IN_VIEW },
  { selector: 'JSXFragment', message: JSX_ONLY_IN_VIEW },
];

const sharedSyntax = [
  ...syntaxBannedEverywhere,
  ...rulesComeFromTheServer,
  environmentReadSelector,
];

const noModuleLevelState = {
  name: 'noModuleLevelState',
  files: ['src/**/*.{ts,tsx}'],
  ignores: [...TEST_FILES, 'src/web/**'],
  rules: { 'no-restricted-syntax': ['error', ...sharedSyntax, ...moduleStateSelectors] },
};

const compositionRootNeverDerivesTheRules = {
  name: 'compositionRootNeverDerivesTheRules',
  files: ['src/web/**/*.{ts,tsx}', 'src/main.tsx'],
  ignores: TEST_FILES,
  rules: {
    'no-restricted-syntax': ['error', ...syntaxBannedEverywhere, ...rulesComeFromTheServer],
  },
};

const noEmptyBlocks = {
  name: 'noEmptyBlocks',
  files: ['**/*.{ts,tsx,js,mjs,cjs}'],
  rules: { 'no-empty': ['error', { allowEmptyCatch: false }] },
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
    'no-comments': noComments,
    'no-banned-noun': noBannedNoun,
    'one-alias-per-folder': oneAliasPerFolder,
    'no-parent-relative-imports': noParentRelativeImports,
    'top-level-function-declarations': topLevelFunctionDeclarations,
    'no-test-code-in-app': noTestCodeInApp,
    'test-imports-through-doors': testImportsThroughDoors,
    'no-dropped-catch-error': noDroppedCatchError,
    'one-home-per-effect': oneHomePerEffect,
    'no-type-assertions': noTypeAssertions,
    'no-boolean-flag-parameter': noBooleanFlagParameter,
    'no-handwritten-wire-literals': noHandwrittenWireLiterals,
    'readonly-array-inputs': readonlyArrayInputs,
    'readonly-properties': readonlyProperties,
  },
};

const WIRE_AGGREGATES_BUILT_IN_FACTORIES = {
  TokenBody: {
    keys: ['access_token', 'token_type', 'expires_in', 'expires_at', 'user'],
    builder: 'tokenBodyFactory',
  },
  UserBody: {
    keys: ['id', 'aud', 'role', 'email', 'app_metadata'],
    builder: 'userBodyFactory',
  },
  ErrorBody: {
    keys: ['code', 'error_code', 'msg'],
    builder: 'errorBodyFactory',
  },
  SearchResultDTO: {
    keys: ['confidence', 'extras', 'favorite_key', 'kind', 'result_signature', 'sources', 'title'],
    builder: 'searchResultFactory',
  },
  DiscoverySearchResponse: {
    keys: ['cache', 'has_more', 'offset', 'partial', 'providers', 'query', 'results', 'sections'],
    builder: 'discoverySearchResponseFactory',
  },
  TrackDTO: {
    keys: [
      'acquisition_status',
      'added_at',
      'artist',
      'artwork_url',
      'id',
      'identity_key',
      'title',
    ],
    builder: 'trackDtoFactory',
  },
};

const testsBuildWireAggregatesThroughFactories = {
  name: 'testsBuildWireAggregatesThroughFactories',
  files: ['src/**/__tests__/**/*.{ts,tsx}', 'testing/**/*.{ts,tsx}'],
  plugins: { local: localPlugin },
  languageOptions: { parser: tsParser, parserOptions: { ecmaFeatures: { jsx: true } } },
  rules: {
    'local/no-handwritten-wire-literals': ['error', { types: WIRE_AGGREGATES_BUILT_IN_FACTORIES }],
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

const wireDataIsReadonly = {
  files: ['src/generated/wire.generated.ts'],
  plugins: { local: localPlugin },
  languageOptions: { parser: tsParser },
  rules: { 'local/readonly-properties': 'error' },
};

const noCommentsAnywhere = {
  files: ['**/*.{ts,tsx,js,jsx,mjs,cjs}'],
  linterOptions: { noInlineConfig: true },
  plugins: { local: localPlugin },
  languageOptions: {
    parser: tsParser,
    parserOptions: { ecmaFeatures: { jsx: true } },
  },
  rules: { 'local/no-comments': 'error' },
};

const theNounIsTrackNeverSong = {
  files: ['src/**/*.{ts,tsx}'],
  ignores: TEST_FILES,
  plugins: { local: localPlugin },
  rules: { 'local/no-banned-noun': 'error' },
};

const oneAliasPerFolderRule = {
  files: ['{src,testing}/**/*.{ts,tsx,js,mjs}'],
  plugins: { local: localPlugin },
  rules: { 'local/one-alias-per-folder': 'error' },
};

const noParentRelativeImportsRule = {
  files: ['{src,testing}/**/*.{ts,tsx,js,mjs}'],
  plugins: { local: localPlugin },
  rules: { 'local/no-parent-relative-imports': 'error' },
};

const topLevelFunctionDeclarationsRule = {
  files: ['src/**/*.{ts,tsx}'],
  ignores: TEST_FILES,
  plugins: { local: localPlugin },
  rules: { 'local/top-level-function-declarations': 'error' },
};

const noTestCodeInAppRule = {
  files: ['src/**/*.{ts,tsx,js,mjs}'],
  ignores: [...TEST_FILES, 'src/**/*.test.{ts,tsx}'],
  plugins: { local: localPlugin },
  rules: { 'local/no-test-code-in-app': 'error' },
};

const noDroppedCatchErrorRule = {
  files: ['src/**/*.{ts,tsx}'],
  ignores: TEST_FILES,
  plugins: { local: localPlugin },
  rules: { 'local/no-dropped-catch-error': 'error' },
};

const EFFECT_HOMES = {
  clock: ['src/shared/timing/core/wallClock.ts'],
  http: ['src/shared/auth/adapters/http/authClient.ts'],
  console: ['src/shared/log/shell/log.ts'],
  secureStore: [],
  webStorage: [
    'src/shared/auth/adapters/storage/authStorage.ts',
    'src/shared/devicePrefs/adapters/storage/localPrefsStorage.ts',
  ],
  asyncStorage: [],
};

const oneHomePerEffectRule = {
  files: ['src/**/*.{ts,tsx}'],
  ignores: TEST_FILES,
  plugins: { local: localPlugin },
  rules: { 'local/one-home-per-effect': ['error', { homes: EFFECT_HOMES }] },
};

const consoleNeverInTests = {
  name: 'consoleNeverInTests',
  files: ['src/**/__tests__/**/*.{ts,tsx}', 'testing/**/*.{ts,tsx}'],
  rules: { 'no-console': 'error' },
};

const READ_THE_RULES = 'Read apps/web/src/README.md.';

const PURE_PACKAGES = ['@tanstack/react-query'];

const UI_PACKAGES = ['react', 'react-dom', 'react-router', 'react-router-dom'];

const PROJECT_IMPORTS = ['\\.', '@/', '@features/', '@shared/', '@generated/'];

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
  rules: { 'no-restricted-imports': ['error', { patterns: plainPartPatterns }] },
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

const NETWORK_LAYER_MESSAGE = `A screen never imports the network layer: it asks a hook or a port, and the composition root in src/web wires the adapter. ${READ_THE_RULES}`;

const screensNeverImportTheNetworkLayer = {
  name: 'screensNeverImportTheNetworkLayer',
  files: partFiles('view'),
  ignores: TEST_FILES,
  rules: {
    'no-restricted-imports': [
      'error',
      {
        patterns: [
          {
            regex: importsNoneOf([...PROJECT_IMPORTS, ...UI_PACKAGES, ...PURE_PACKAGES]),
            message: `view/ imports no package but the UI framework and ${PURE_PACKAGES.join(' and ')}: a package that does I/O belongs in adapters/. ${READ_THE_RULES}`,
          },
          {
            regex: '^(?:@features|@shared)/[^/]+/adapters(?:/|$)',
            message: NETWORK_LAYER_MESSAGE,
          },
          { regex: '^@shared/apiClient(?:/|$)', message: NETWORK_LAYER_MESSAGE },
        ],
        paths: [
          {
            name: '@shared/auth',
            importNames: ['createAuthClient', 'appAuthParts', 'createAuthStorage'],
            message: NETWORK_LAYER_MESSAGE,
          },
        ],
      },
    ],
  },
};

const adaptersDrawNothing = {
  name: 'adaptersDrawNothing',
  files: partFiles('adapters'),
  ignores: TEST_FILES,
  rules: { 'no-restricted-imports': ['error', { patterns: [uiFrameworkOnlyInView] }] },
};

const jsxOnlyInView = {
  name: 'jsxOnlyInView',
  files: ['core', 'shell', 'ports', 'adapters'].flatMap(partFiles),
  ignores: TEST_FILES,
  rules: {
    'no-restricted-syntax': ['error', ...sharedSyntax, ...moduleStateSelectors, ...jsxSelectors],
  },
};

const testsImportThroughDoors = {
  name: 'testsImportThroughDoors',
  files: ['src/**/__tests__/**/*.{ts,tsx}'],
  plugins: { local: localPlugin },
  rules: { 'local/test-imports-through-doors': 'error' },
};

const PATCHES = [
  ['vi', 'mock'],
  ['vi', 'doMock'],
  ['vi', 'spyOn'],
  ['vi', 'stubGlobal'],
  ['vi', 'stubEnv'],
];

const NO_CLOCK_WAITS =
  'A test never waits on the real clock (setTimeout, setInterval, setImmediate, node:timers): it flushes with flushPromises from @testing/flushPromises, waits on the condition with waitFor or findBy*, or runs vi.useFakeTimers and advances time (see apps/web/src/README.md).';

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
  files: ['src/**/__tests__/**/*.{ts,tsx}'],
  rules: { 'no-restricted-syntax': ['error', ...syntaxBannedEverywhere, ...clockWaitSelectors] },
};

const testsPassFakesInNeverPatch = {
  name: 'testsPassFakesInNeverPatch',
  files: ['src/**/__tests__/**/*.{ts,tsx}', 'testing/**/*.{ts,tsx}'],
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

const WARNING_SEVERITIES = new Set(['warn', 1]);

function warningsAreErrors(block) {
  if (!block.rules) return block;
  const rules = Object.fromEntries(
    Object.entries(block.rules).map(([name, setting]) => {
      const [severity, ...options] = [setting].flat();
      return [name, WARNING_SEVERITIES.has(severity) ? ['error', ...options] : setting];
    }),
  );
  return { ...block, rules };
}

const baseConfig = [
  js.configs.recommended,
  ...tseslint.configs.recommended,
  reactHooks.configs['recommended-latest'],
  jsxA11y.flatConfigs.recommended,
].map(warningsAreErrors);

const environments = [
  { files: ['src/**/*.{ts,tsx}'], languageOptions: { globals: { ...globals.browser } } },
  {
    files: ['testing/**/*.{ts,tsx}', 'scripts/**/*.ts', 'vite.config.ts', '**/*.js'],
    languageOptions: { globals: { ...globals.node } },
  },
];

const typedHelpersCheckedLikeSrc = withoutTypeInfo(noUnsafeRulesFor(['testing/**/*.{ts,tsx}']));

export default [
  { ignores: ['node_modules/**', 'dist/**', 'coverage/**'] },
  ...baseConfig,
  ...environments,
  ...withoutTypeInfoAll(typedLinting),
  typeScriptPluginRegisteredDirectly,
  ...mechanicalStyleEnforcedEverywhere,
  typedHelpersCheckedLikeSrc,
  noCommentsAnywhere,
  noTypeAssertionsAnywhere,
  oneFormForObjectShapes,
  arraysThatComeInAreReadonly,
  wireDataIsReadonly,
  noBooleanFlagParameters,
  noEmptyBlocks,
  theNounIsTrackNeverSong,
  oneAliasPerFolderRule,
  noParentRelativeImportsRule,
  topLevelFunctionDeclarationsRule,
  noTestCodeInAppRule,
  noDroppedCatchErrorRule,
  oneHomePerEffectRule,
  consoleNeverInTests,
  noModuleLevelState,
  compositionRootNeverDerivesTheRules,
  plainPartsImportOnlyPurePackages,
  coreNeverImportsView,
  screensNeverImportTheNetworkLayer,
  adaptersDrawNothing,
  jsxOnlyInView,
  testsImportThroughDoors,
  testsPassFakesInNeverPatch,
  testsBuildWireAggregatesThroughFactories,
  testsNeverWaitOnTheClock,
];

function withoutTypeInfoAll(blocks) {
  return blocks.map(withoutTypeInfo);
}

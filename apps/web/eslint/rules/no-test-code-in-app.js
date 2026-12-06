import { importSourceVisitors, stringLiteralValue } from '../importSources.js';

const TEST_CODE_PATH = /(^|\/)__tests__(\/|$)|^@testing\//;

export default {
  meta: {
    type: 'problem',
    messages: {
      noTestCode:
        "App code must not import '{{path}}': Vite never ships __tests__ folders, and @testing/ holds test fakes. Import the fake in the test instead.",
    },
    schema: [],
  },
  create(context) {
    const check = (specifier) => {
      const path = stringLiteralValue(specifier);
      if (TEST_CODE_PATH.test(path)) {
        context.report({ node: specifier, messageId: 'noTestCode', data: { path } });
      }
    };
    return importSourceVisitors(check);
  },
};

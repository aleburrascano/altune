const { View } = require('react-native');

function nativeViewStub(exportedNames) {
  const stub = { __esModule: true, default: View };
  for (const name of exportedNames) stub[name] = View;
  return stub;
}

module.exports = { nativeViewStub };

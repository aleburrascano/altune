const { Platform } = require('react-native');

function isWebPlatform() {
  return Platform.OS === 'web';
}

module.exports = { isWebPlatform };

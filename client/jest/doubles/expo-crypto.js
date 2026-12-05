const { createHash, randomBytes, randomUUID: nodeRandomUUID } = require('node:crypto');

const queued = [];

function randomUUID() {
  return queued.length > 0 ? queued.shift() : nodeRandomUUID();
}

const CryptoDigestAlgorithm = { SHA256: 'SHA-256' };

const CryptoEncoding = { BASE64: 'base64', HEX: 'hex' };

function getRandomBytes(length) {
  return new Uint8Array(randomBytes(length));
}

async function digestStringAsync(algorithm, data, options) {
  if (algorithm !== CryptoDigestAlgorithm.SHA256) throw new Error(`unsupported ${algorithm}`);
  return createHash('sha256').update(data).digest(options.encoding);
}

const __crypto = {
  nextUuid(id) {
    queued.push(id);
  },
  reset() {
    queued.length = 0;
  },
};

module.exports = {
  CryptoDigestAlgorithm,
  CryptoEncoding,
  digestStringAsync,
  getRandomBytes,
  randomUUID,
  __crypto,
};

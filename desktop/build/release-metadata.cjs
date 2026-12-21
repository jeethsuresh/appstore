'use strict';
// Electron Builder writes this into the packaged app's own package.json.
module.exports = { extraMetadata: { releaseDate: new Date().toISOString().slice(0, 10) } };

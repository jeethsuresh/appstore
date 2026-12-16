'use strict';

// The protected runner checks out Bazaar only. Never run the submitted app or
// load signing hooks, package scripts or dependencies from the unsigned bundle.
const {createRequire} = require('node:module');
const path = require('node:path');
const sign = require('../desktop/macos-sign.cjs');
const helper = require.resolve('../desktop/node_modules/app-builder-lib/out/codeSign/macCodeSign.js');
const {createKeychain, findIdentity, removeKeychain} = require(helper);
const {TmpDir} = createRequire(helper)('temp-file');
const entitlements = require.resolve('../desktop/node_modules/app-builder-lib/templates/entitlements.mac.plist');

async function signSend() {
  const tmpDir = new TmpDir();
  let keychainFile;
  try {
    ({keychainFile} = await createKeychain({
      tmpDir, currentDir: __dirname,
      cscLink: process.env.MAC_CERTIFICATE_P12_BASE64,
      cscKeyPassword: process.env.MAC_CERTIFICATE_PASSWORD,
    }));
    const identity = await findIdentity('Developer ID Application', '(WV3J3848JR)', keychainFile);
    if (!identity?.name.startsWith('Developer ID Application:') || !/^[a-f0-9]{40}$/i.test(identity.hash)) {
      throw new Error('Expected the Bazaar Developer ID Application identity.');
    }
    for (const arch of ['arm64', 'x64']) {
      await sign({
        app: path.join(process.env.RUNNER_TEMP, 'send', arch, 'Switchboard Send.app'),
        platform: 'darwin', type: 'distribution', identity: identity.hash, keychain: keychainFile,
        preAutoEntitlements: false, preEmbedProvisioningProfile: false,
        optionsForFile: () => ({hardenedRuntime: true, entitlements}),
      });
    }
  } finally {
    if (keychainFile) await removeKeychain(keychainFile);
    await tmpDir.cleanup();
  }
}

signSend().catch(error => {
  console.error(error.message);
  process.exitCode = 1;
});

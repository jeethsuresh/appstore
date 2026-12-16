'use strict';
const fs = require('node:fs/promises');
const path = require('node:path');

module.exports = async function afterPack(context) {
  if (context.electronPlatformName !== 'linux' || !context.targets.some(target => target.name.toLowerCase() === 'appimage')) return;
  if (context.packager.executableName !== 'private-store') throw new Error('Update the Linux launcher for the new executable name.');
  const launcher = await fs.readFile(path.join(__dirname, 'build/linux-launcher.sh'));
  const entry = path.join(context.appOutDir, 'private-store');
  // Some packaging invocations reuse the same unpacked directory for targets.
  if ((await fs.readFile(entry)).equals(launcher)) return;
  await fs.rename(entry, path.join(context.appOutDir, 'private-store.bin'));
  await fs.writeFile(entry, launcher, { mode: 0o755 });
};

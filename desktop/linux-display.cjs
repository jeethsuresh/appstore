'use strict';

function configureLinuxDisplay(app, platform = process.platform, env = process.env, argv = process.argv) {
  // AppImages use the host graphics stack. Prefer the tested XWayland path
  // before Electron initializes Ozone on desktops that also expose X11.
  if (platform !== 'linux' || !env.APPIMAGE || !env.DISPLAY || env.FLATPAK_ID) return;
  if (env.XDG_SESSION_TYPE !== 'wayland' && !env.WAYLAND_DISPLAY) return;
  // Electron can add its own "auto" switch before loading main. Check argv
  // to preserve caller choices without mistaking that default for one.
  for (const arg of argv.slice(1)) {
    if (arg === '--') break;
    if (arg === '--ozone-platform' || arg.startsWith('--ozone-platform=')) return;
  }
  app.commandLine.appendSwitch('ozone-platform', 'x11');
}

module.exports = { configureLinuxDisplay };

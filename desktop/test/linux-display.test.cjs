'use strict';
const { test } = require('node:test');
const assert = require('node:assert/strict');
const { configureLinuxDisplay } = require('../linux-display.cjs');

const wayland = { APPIMAGE: '/apps/Bazaar.AppImage', DISPLAY: ':0', WAYLAND_DISPLAY: 'wayland-0', XDG_SESSION_TYPE: 'wayland' };
function configure(env, platform = 'linux', argv = [], initial = {}) {
  const switches = new Map(Object.entries(initial));
  configureLinuxDisplay({ commandLine: {
    appendSwitch: (name, value) => switches.set(name, value),
  } }, platform, env, ['bazaar', ...argv]);
  return Object.fromEntries(switches);
}

test('AppImages select X11 compatibility on Wayland when an X display is available', () => {
  assert.deepEqual(configure(wayland), { 'ozone-platform': 'x11' });
  assert.deepEqual(configure({ ...wayland, WAYLAND_DISPLAY: undefined }), { 'ozone-platform': 'x11' });
  assert.deepEqual(configure({ ...wayland, XDG_SESSION_TYPE: undefined }), { 'ozone-platform': 'x11' });
  assert.deepEqual(configure(wayland, 'linux', [], { 'ozone-platform': 'auto' }), { 'ozone-platform': 'x11' });
});
test('an explicit graphics backend wins, including a switch without a value', () => {
  for (const value of ['wayland', 'x11', 'auto', '']) {
    const argv = value ? ['--ozone-platform=' + value] : ['--ozone-platform'];
    assert.deepEqual(configure(wayland, 'linux', argv, { 'ozone-platform': value }), { 'ozone-platform': value });
  }
  assert.deepEqual(configure(wayland, 'linux', ['--ozone-platform', 'wayland'], { 'ozone-platform': 'wayland' }), { 'ozone-platform': 'wayland' });
});
test('Wayland-only sessions keep their native backend', () => {
  assert.deepEqual(configure({ ...wayland, DISPLAY: undefined }), {});
});
test('X11 sessions, Flatpak, source runs, macOS and Windows retain their existing defaults', () => {
  assert.deepEqual(configure({ ...wayland, WAYLAND_DISPLAY: undefined, XDG_SESSION_TYPE: 'x11' }), {});
  assert.deepEqual(configure({ ...wayland, APPIMAGE: undefined }), {});
  assert.deepEqual(configure({ ...wayland, FLATPAK_ID: 'cool.gravitas.privatestore' }), {});
  for (const platform of ['darwin', 'win32']) assert.deepEqual(configure(wayland, platform), {});
});

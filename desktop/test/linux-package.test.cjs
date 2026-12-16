'use strict';
const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs/promises');
const path = require('node:path');
const os = require('node:os');
const { execFile } = require('node:child_process');
const { promisify } = require('node:util');
const afterPack = require('../linux-package.cjs');
const execute = promisify(execFile);

test('Linux packaging preserves the Electron binary and installs an executable launcher once', async t => {
  const directory = await fs.mkdtemp(path.join(os.tmpdir(), 'bazaar package '));
  t.after(() => fs.rm(directory, { recursive:true, force:true }));
  const entry = path.join(directory, 'private-store');
  const bytes = Buffer.from('original Electron binary');
  await fs.writeFile(entry, bytes, {mode:0o755});
  const context = {electronPlatformName:'linux',targets:[{name:'appImage'}],appOutDir:directory,packager:{executableName:'private-store'}};
  await afterPack(context);
  await afterPack(context);
  assert.deepEqual(await fs.readFile(path.join(directory,'private-store.bin')),bytes);
  assert.match(await fs.readFile(entry,'utf8'),/^#!\/bin\/sh/);
  if (process.platform === 'linux') assert.equal((await fs.stat(entry)).mode & 0o777,0o755);
});

test('non-Linux packages retain their native executable layout', async () => {
  for (const electronPlatformName of ['darwin','win32']) await afterPack({electronPlatformName});
  await afterPack({electronPlatformName:'linux',targets:[{name:'flatpak'}]});
});

test('packaged launcher chooses X11 before exec and preserves user arguments and other package defaults', {skip:process.platform !== 'linux'}, async t => {
  const directory = await fs.mkdtemp(path.join(os.tmpdir(),'bazaar launcher '));
  t.after(() => fs.rm(directory,{recursive:true,force:true}));
  const entry = path.join(directory,'private-store');
  await fs.writeFile(entry,'#!/bin/sh\nprintf "%s\\0" "$@"\n',{mode:0o755});
  await afterPack({electronPlatformName:'linux',targets:[{name:'appImage'}],appOutDir:directory,packager:{executableName:'private-store'}});
  const base = {...process.env,APPIMAGE:'/apps/Bazaar.AppImage',FLATPAK_ID:'',DISPLAY:':0',XDG_SESSION_TYPE:'wayland',WAYLAND_DISPLAY:'wayland-0'};
  const cases = [
    [{},[],['--ozone-platform=x11']],
    [{},['--literal=a b','$value',''],['--ozone-platform=x11','--literal=a b','$value','']],
    [{},['--ozone-platform=wayland'],['--ozone-platform=wayland']],
    [{},['--ozone-platform=auto'],['--ozone-platform=auto']],
    [{},['--ozone-platform','wayland'],['--ozone-platform','wayland']],
    [{},['--ozone-platform'],['--ozone-platform']],
    [{},['--','--ozone-platform=wayland'],['--ozone-platform=x11','--','--ozone-platform=wayland']],
    [{DISPLAY:''},['--fixture'],['--fixture']],
    [{APPIMAGE:''},['--fixture'],['--fixture']],
    [{FLATPAK_ID:'cool.gravitas.privatestore'},['--fixture'],['--fixture']],
    [{XDG_SESSION_TYPE:'x11',WAYLAND_DISPLAY:''},['--fixture'],['--fixture']],
    [{XDG_SESSION_TYPE:''},[],['--ozone-platform=x11']],
    [{WAYLAND_DISPLAY:''},[],['--ozone-platform=x11']],
  ];
  for (const [env,args,expected] of cases) {
    const {stdout} = await execute(entry,args,{env:{...base,...env}});
    assert.deepEqual(stdout.split('\0').slice(0,-1),expected);
  }
});

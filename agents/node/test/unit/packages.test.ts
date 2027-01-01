import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, realpathSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { after, test } from 'node:test';
import { loadConfig } from '../../src/config';
import { collectPackages, MAX_PACKAGES } from '../../src/packages';

const roots: string[] = [];
after(() => roots.forEach((r) => rmSync(r, { recursive: true, force: true })));

/** An application directory with these files. */
function app(files: Record<string, unknown>): string {
  const root = realpathSync(mkdtempSync(join(tmpdir(), 'openlog-packages-')));
  roots.push(root);
  for (const [name, content] of Object.entries(files)) {
    const f = join(root, name);
    mkdirSync(dirname(f), { recursive: true });
    writeFileSync(f, typeof content === 'string' ? content : JSON.stringify(content));
  }
  return root;
}
const manifest = (name: string, version: string): unknown => ({ name, version });

test('npm: what it installed, without what only development needs', async () => {
  const root = app({
    'node_modules/.package-lock.json': {
      packages: {
        'node_modules/express': { version: '4.18.2' },
        'node_modules/express/node_modules/qs': { version: '6.11.0' },
        'node_modules/qs': { version: '6.13.0' },
        'node_modules/@scope/x': { version: '1.0.0' },
        'node_modules/alias': { version: '2.0.0', name: 'the-real-name' },
        'node_modules/typescript': { version: '5.0.0', dev: true },
        'node_modules/own': { link: true },
        'packages/own': { version: '1.0.0' },
      },
    },
    'src/app.js': '',
  });
  const r = await collectPackages({ dirs: [join(root, 'src')], loadedFiles: [join(root, 'src/app.js'), join(root, 'node_modules/express/node_modules/qs/lib/index.js')] });
  assert.deepEqual(r.packages, [['qs', '6.11.0', 1], ['@scope/x', '1.0.0'], ['express', '4.18.2'], ['qs', '6.13.0'], ['the-real-name', '2.0.0']]);
  assert.equal(r.truncated, false);
});

test('pnpm: its directories carry the versions', async () => {
  const root = app({
    'node_modules/.pnpm/react-dom@18.2.0_react@18.2.0/node_modules/react-dom/package.json': manifest('react-dom', '18.2.0'),
    'node_modules/.pnpm/@babel+core@7.24.0(supports-color@8.1.1)/node_modules/@babel/core/package.json': manifest('@babel/core', '7.24.0'),
    'node_modules/.pnpm/lock.yaml': '',
  });
  const r = await collectPackages({ dirs: [root], loadedFiles: [join(root, 'node_modules/.pnpm/react-dom@18.2.0_react@18.2.0/node_modules/react-dom/index.js')] });
  assert.deepEqual(r.packages, [['react-dom', '18.2.0', 1], ['@babel/core', '7.24.0']]);
});

test('without either: the manifests, and what is loaded from deeper down', async () => {
  const root = app({
    'node_modules/a/package.json': manifest('a', '1.0.0'),
    'node_modules/@s/b/package.json': manifest('@s/b', '2.0.0'),
    'node_modules/a/node_modules/deep/package.json': manifest('deep', '3.0.0'),
    'node_modules/broken/package.json': '{',
    'node_modules/unnamed/package.json': {},
  });
  const r = await collectPackages({ dirs: [root, root], loadedFiles: [join(root, 'node_modules/a/node_modules/deep/x.js')] });
  assert.deepEqual(r.packages, [['deep', '3.0.0', 1], ['@s/b', '2.0.0'], ['a', '1.0.0']]);
});

test('no address and no path of a package leaves the machine', async () => {
  const pnpm = app(
    Object.fromEntries(
      ['a@file+..+shared+a', 'b@https+++registry.acme.corp+b.tgz', 'registry.acme.corp+c@1.0.0', 'd@link+packages+d', '@s+e@git+ssh+++git@acme.corp+e', 'ok@1.0.0'].map(
        (d) => [`node_modules/.pnpm/${d}/x`, ''],
      ),
    ),
  );
  assert.deepEqual((await collectPackages({ dirs: [pnpm], loadedFiles: [] })).packages, [['ok', '1.0.0']]);
  const npm = app({
    'node_modules/.package-lock.json': {
      packages: {
        'node_modules/a': { version: 'https://user:secret@registry.acme.corp/a.tgz' },
        'node_modules/b': { version: 'file:../b' },
        'node_modules/c': { version: '1.0.0', name: '/srv/app/c' },
        'node_modules/ok': { version: '1.0.0-rc.1+build', resolved: 'https://registry.acme.corp/ok.tgz' },
      },
    },
  });
  assert.deepEqual((await collectPackages({ dirs: [npm], loadedFiles: [] })).packages, [['ok', '1.0.0-rc.1+build']]);
  const own = app({ 'node_modules/workspace/package.json': { name: 'workspace', version: '1.0.0', private: true } });
  assert.deepEqual((await collectPackages({ dirs: [own], loadedFiles: [] })).packages, []);
});

test('a lock file that would block the event loop is not parsed', async () => {
  const root = app({
    'node_modules/.package-lock.json': JSON.stringify({ packages: { 'node_modules/from-lock': { version: '1.0.0' } }, x: 'x'.repeat(5 * 1024 * 1024) }),
    'node_modules/a/package.json': manifest('a', '1.0.0'),
  });
  assert.deepEqual((await collectPackages({ dirs: [root], loadedFiles: [] })).packages, [['a', '1.0.0']]);
});

test('a list that is too long keeps what is loaded', async () => {
  const packages: Record<string, unknown> = {};
  for (let i = 0; i < MAX_PACKAGES + 10; i++) packages[`node_modules/p${i}`] = { version: '1.0.0' };
  packages['node_modules/zz-loaded'] = { version: '1.0.0' };
  const root = app({ 'node_modules/.package-lock.json': { packages } });
  const r = await collectPackages({ dirs: [root], loadedFiles: [join(root, 'node_modules/zz-loaded/index.js')] });
  assert.equal(r.packages.length, MAX_PACKAGES);
  assert.equal(r.truncated, true);
  assert.deepEqual(r.packages[0], ['zz-loaded', '1.0.0', 1]);
});

test('nothing installed, nothing listed', async () => {
  assert.deepEqual(await collectPackages({ dirs: [app({ 'x.js': '' })], loadedFiles: [] }), { packages: [], truncated: false });
});

test('it can be switched off', () => {
  assert.equal(loadConfig({}).config.reportPackages, true);
  assert.equal(loadConfig({ OPENLOG_REPORT_PACKAGES: 'false' }).config.reportPackages, false);
  assert.equal(loadConfig({ OPENLOG_REPORT_PACKAGES: 'false' }, { reportPackages: true }).config.reportPackages, true);
});

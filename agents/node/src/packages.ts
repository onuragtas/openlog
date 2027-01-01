import { SeverityNumber, type Logger } from '@opentelemetry/api-logs';
import { promises as fs } from 'node:fs';
import * as nodeModule from 'node:module';
import * as path from 'node:path';

/**
 * The libraries of the process, sent once per start as one OTLP log record (docs/contracts/apm.md §14): openlog compares them
 * with the known vulnerabilities. Names and versions only, never a path.
 *
 * Nothing runs while the application starts. The list is read half a minute later, when the application has required what it needs, with
 * asynchronous file access; a process that ends before that sends none.
 */

export const PACKAGES_EVENT = 'app.packages';
const DELAY_MS = 30_000;
/** Bounds of the list; openlog takes 5000 packages and 1 MiB. */
export const MAX_PACKAGES = 4000;
const MAX_BODY = 768 * 1024;
/** JSON.parse blocks the event loop, some 10 ms per MB; past this the manifests are read one by one, which does not. */
const MAX_LOCKFILE = 4 * 1024 * 1024;
/** package.json files read when there is no list of npm's own. */
const MAX_MANIFESTS = 4000;
const CONCURRENCY = 16;

/** [name, version] or [name, version, 1]; 1 = a module of it is loaded. */
export type PackageEntry = [string, string] | [string, string, 1];

export interface PackageReport {
  packages: PackageEntry[];
  truncated: boolean;
}

export interface PackageSources {
  /** Where the application starts: the directory of its main script, and the working directory. */
  dirs: string[];
  /** Files of the modules loaded with require(). Modules loaded with import are not known to Node.js' public API. */
  loadedFiles: string[];
}

function sources(): PackageSources {
  const dirs = [process.cwd()];
  if (process.argv[1]) dirs.unshift(path.dirname(process.argv[1]));
  // require.cache, also reachable from the ES module build.
  const m = ((nodeModule as { default?: unknown }).default ?? nodeModule) as { _cache?: Record<string, unknown> };
  return { dirs, loadedFiles: Object.keys(m._cache ?? {}) };
}

/** The directory of the package a file belongs to, and its name; undefined for the application's own files. */
function packageOf(file: string): { dir: string; name: string } | undefined {
  const marker = `${path.sep}node_modules${path.sep}`;
  const at = file.lastIndexOf(marker);
  if (at < 0) return undefined;
  const rest = file.slice(at + marker.length).split(path.sep);
  const name = rest[0].startsWith('@') ? rest.slice(0, 2).join('/') : rest[0];
  return { dir: path.join(file.slice(0, at + marker.length), ...name.split('/')), name };
}

async function readJSON(file: string, max: number): Promise<Record<string, unknown> | undefined> {
  try {
    const h = await fs.open(file, 'r');
    try {
      if ((await h.stat()).size > max) return undefined;
      const v: unknown = JSON.parse(await h.readFile('utf8'));
      return v !== null && typeof v === 'object' ? (v as Record<string, unknown>) : undefined;
    } finally {
      await h.close();
    }
  } catch {
    return undefined;
  }
}

async function eachLimited<T>(items: readonly T[], fn: (item: T) => Promise<void>): Promise<void> {
  let next = 0;
  await Promise.all(
    Array.from({ length: Math.min(CONCURRENCY, items.length) }, async () => {
      while (next < items.length) await fn(items[next++]);
    }),
  );
}

/** Every node_modules directory Node.js would look in from dir. */
async function moduleRoots(dirs: string[]): Promise<string[]> {
  const out: string[] = [];
  for (const start of dirs) {
    for (let dir = path.resolve(start); ; dir = path.dirname(dir)) {
      const root = path.join(dir, 'node_modules');
      if (!out.includes(root) && (await fs.stat(root).then((s) => s.isDirectory(), () => false))) out.push(root);
      if (path.dirname(dir) === dir) break;
    }
  }
  return out;
}

/**
 * "name@1.2.3", "@scope+name@1.2.3". Where a package does not come from the default registry, its directory says where from
 * ("registry.example+name@1.2.3", "name@file+..+shared", "name@https+++host+name.tgz"); none of those matches.
 */
const PNPM_DIR = /^((?:@[^+@]+\+)?[^@+]+)@(\d[^(_]*)/;

// What a name and a version can look like. Anything else may be an address or a path, and that stays on this machine.
const NAME = /^(?:@[\w.~-]+\/)?[\w.~!'()*-]{1,214}$/;
const VERSION = /^v?\d[\w.+-]{0,127}$/;

export async function collectPackages(src: PackageSources = sources()): Promise<PackageReport> {
  /** name\0version → loaded */
  const found = new Map<string, boolean>();
  /** package directory → version */
  const versions = new Map<string, string>();
  const add = (dir: string, name: unknown, version: unknown): void => {
    if (typeof name !== 'string' || typeof version !== 'string' || name.length > 256 || !NAME.test(name) || !VERSION.test(version)) return;
    versions.set(dir, version);
    const key = `${name}\0${version}`;
    if (!found.has(key)) found.set(key, false);
  };
  let manifests = 0;
  const readManifest = async (dir: string): Promise<void> => {
    if (manifests++ >= MAX_MANIFESTS) return;
    const p = await readJSON(path.join(dir, 'package.json'), 1024 * 1024);
    // "private" marks what is never published: the application's own workspaces, linked into node_modules.
    if (p && p.private !== true) add(dir, p.name, p.version);
  };

  for (const root of await moduleRoots(src.dirs)) {
    // npm writes down what it installed.
    const lock = await readJSON(path.join(root, '.package-lock.json'), MAX_LOCKFILE);
    if (lock && typeof lock.packages === 'object' && lock.packages !== null) {
      for (const [where, p] of Object.entries(lock.packages as Record<string, { name?: string; version?: string; dev?: boolean; link?: boolean }>)) {
        const at = where.lastIndexOf('node_modules/');
        if (at < 0 || p.dev || p.link) continue;
        add(path.join(path.dirname(root), ...where.split('/')), p.name ?? where.slice(at + 'node_modules/'.length), p.version);
      }
      continue;
    }
    const names = await fs.readdir(root).catch(() => [] as string[]);
    if (names.includes('.pnpm')) {
      // pnpm's directories carry name and version: "@scope+name@1.2.3_peer@4.0.0".
      for (const d of await fs.readdir(path.join(root, '.pnpm')).catch(() => [] as string[])) {
        const m = PNPM_DIR.exec(d);
        if (!m) continue;
        const name = m[1].startsWith('@') ? m[1].replace('+', '/') : m[1];
        add(path.join(root, '.pnpm', d, 'node_modules', ...name.split('/')), name, m[2]);
      }
      continue;
    }
    const dirs: string[] = [];
    for (const n of names) {
      if (n.startsWith('.')) continue;
      if (!n.startsWith('@')) dirs.push(path.join(root, n));
      else for (const s of await fs.readdir(path.join(root, n)).catch(() => [] as string[])) dirs.push(path.join(root, n, s));
    }
    await eachLimited(dirs, readManifest);
  }

  // What is loaded, also from nested directories that were not listed.
  const loaded = new Map<string, string>();
  for (const f of src.loadedFiles) {
    const p = packageOf(f);
    if (p) loaded.set(p.dir, p.name);
  }
  await eachLimited([...loaded.keys()].filter((d) => !versions.has(d)), readManifest);
  for (const [dir, name] of loaded) {
    const key = `${name}\0${versions.get(dir) ?? ''}`;
    if (found.has(key)) found.set(key, true);
  }

  // What is loaded first, so that a list that has to be cut keeps it.
  const entries = [...found].sort(([a, x], [b, y]) => Number(y) - Number(x) || (a < b ? -1 : 1));
  const packages: PackageEntry[] = [];
  let size = 2;
  for (const [key, isLoaded] of entries) {
    const [name, version] = key.split('\0');
    size += name.length + version.length + 10;
    if (packages.length >= MAX_PACKAGES || size > MAX_BODY) break;
    packages.push(isLoaded ? [name, version, 1] : [name, version]);
  }
  return { packages, truncated: packages.length < entries.length || manifests > MAX_MANIFESTS };
}

/** Sends the list after the delay. The timer does not keep the process alive, and nothing here can fail into the application. */
export function reportPackages(logger: Logger, onError: (err: unknown) => void, delayMs = DELAY_MS, collect = collectPackages): { stop(): void } {
  const timer = setTimeout(() => {
    void collect()
      .then(({ packages, truncated }) => {
        if (packages.length === 0) return;
        logger.emit({
          eventName: PACKAGES_EVENT,
          severityNumber: SeverityNumber.INFO,
          attributes: { 'app.packages.ecosystem': 'npm', ...(truncated ? { 'app.packages.truncated': true } : {}) },
          body: JSON.stringify(packages),
        });
      })
      .catch(onError);
  }, delayMs);
  timer.unref();
  return { stop: () => clearTimeout(timer) };
}

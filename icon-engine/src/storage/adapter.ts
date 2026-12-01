import fs from 'node:fs';
import fsp from 'node:fs/promises';
import path from 'node:path';
import crypto from 'node:crypto';
import { resolveKey } from '../security/path-guard.js';
import { config } from '../config.js';

export async function readKey(key: string): Promise<Buffer> {
  const full = resolveKey(key);
  return fsp.readFile(full);
}

export async function readKeyText(key: string): Promise<string> {
  return (await readKey(key)).toString('utf8');
}

export async function existsKey(key: string): Promise<boolean> {
  try {
    const full = resolveKey(key);
    await fsp.access(full);
    return true;
  } catch {
    return false;
  }
}

// writeAtomic writes data via a sibling temp file + rename (same filesystem).
export async function writeAtomic(key: string, data: Buffer | string, maxBytes = 0): Promise<void> {
  const full = resolveKey(key);
  const buf = typeof data === 'string' ? Buffer.from(data, 'utf8') : data;
  if (maxBytes > 0 && buf.length > maxBytes) {
    throw new Error(`data exceeds limit ${maxBytes} bytes`);
  }
  await fsp.mkdir(path.dirname(full), { recursive: true });
  const tmp = path.join(path.dirname(full), `.${path.basename(full)}.tmp-${crypto.randomBytes(6).toString('hex')}`);
  try {
    const fh = await fsp.open(tmp, 'w');
    try {
      await fh.writeFile(buf);
      await fh.sync();
    } finally {
      await fh.close();
    }
    await fsp.rename(tmp, full);
  } catch (err) {
    await fsp.rm(tmp, { force: true }).catch(() => {});
    throw err;
  }
}

export async function deleteKey(key: string): Promise<void> {
  const full = resolveKey(key);
  await fsp.rm(full, { force: true });
}

export async function deletePrefix(keyPrefix: string): Promise<void> {
  // Only used for controlled tmp directories; validate the prefix resolves under root.
  const full = resolveKey(keyPrefix.endsWith('/') ? keyPrefix + 'x' : keyPrefix);
  const dir = keyPrefix.endsWith('/') ? path.dirname(full) : full;
  await fsp.rm(dir, { recursive: true, force: true }).catch(() => {});
}

export function sha256Hex(data: Buffer | string): string {
  return crypto.createHash('sha256').update(data).digest('hex');
}

export function ensureStorageDirs(): void {
  for (const d of ['original', 'processed', 'cache/iconify/json', 'exports', 'tmp']) {
    fs.mkdirSync(path.join(config.storageRoot, d), { recursive: true });
  }
}
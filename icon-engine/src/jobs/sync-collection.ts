import { validateIconSet } from '@iconify/utils';
import { pool, isPg, NOW3 } from '../db.js';
import { writeAtomic } from '../storage/adapter.js';
import { fetchWithRetry, collectionsUrl, collectionJsonUrl } from '../upstream/iconify.js';
import { assertJsonSize, SecurityError } from '../security/limits.js';
import { logger } from '../logger.js';
import type { JobContext, JobResult } from './types.js';

interface SyncPayload {
  mode: 'catalog' | 'content';
  prefix?: string;
  sync_task_id?: number;
}

function pickText(v: any): string {
  if (!v) return '';
  if (typeof v === 'string') return v;
  if (typeof v === 'object') return v.title || v.name || v.url || '';
  return String(v);
}
function pickUrl(v: any): string {
  if (!v) return '';
  if (typeof v === 'string') return /^https?:/.test(v) ? v : '';
  if (typeof v === 'object') return v.url || '';
  return '';
}

async function finishSyncTask(id: number | undefined, status: number, version: string, error: string): Promise<void> {
  if (!id) return;
  await pool.query(
    `UPDATE icon_sync_task SET status=?, upstream_version=?, error_message=?, finished_at=${NOW3} WHERE id=?`,
    [status, version, error, id],
  );
}

export async function runSyncCollection(payload: SyncPayload, _ctx: JobContext): Promise<JobResult> {
  if (payload.mode === 'catalog') {
    const res = await fetchWithRetry(collectionsUrl());
    const text = res ? res.body : await readCachedCollections();
    const data = JSON.parse(text);
    let count = 0;
    const conn = await pool.getConnection();
    try {
      await conn.beginTransaction();
      for (const [prefix, meta] of Object.entries<any>(data)) {
        const author = pickText(meta.author);
        const license = pickText(meta.license);
        const licenseUrl = pickUrl(meta.license);
        const cols = 'prefix, name, total, author, license, license_url, version, category, synced_at';
        const upsertSql = isPg
          ? `INSERT INTO icon_collection (${cols})
             VALUES (?,?,?,?,?,?,?,?,${NOW3})
             ON CONFLICT (prefix) DO UPDATE SET name=EXCLUDED.name, total=EXCLUDED.total, author=EXCLUDED.author,
               license=EXCLUDED.license, license_url=EXCLUDED.license_url, version=EXCLUDED.version,
               category=EXCLUDED.category, synced_at=${NOW3}`
          : `INSERT INTO icon_collection (${cols})
             VALUES (?,?,?,?,?,?,?,?,${NOW3})
             ON DUPLICATE KEY UPDATE name=VALUES(name), total=VALUES(total), author=VALUES(author),
               license=VALUES(license), license_url=VALUES(license_url), version=VALUES(version),
               category=VALUES(category), synced_at=${NOW3}`;
        await conn.query(upsertSql, [prefix, meta.name || prefix, meta.total || 0, author, license, licenseUrl, meta.version || '', meta.category || '']);
        count++;
      }
      await conn.commit();
    } catch (err) {
      await conn.rollback().catch(() => {});
      throw err;
    } finally {
      conn.release();
    }
    await writeAtomic('cache/iconify/collections.json', text);
    await finishSyncTask(payload.sync_task_id, 2, '', '');
    logger.info({ count }, 'catalog synced');
    return { mode: 'catalog', collection_count: count };
  }

  // content mode
  const prefix = payload.prefix || '';
  if (!/^[a-z0-9-]{2,32}$/.test(prefix)) {
    throw new SecurityError('PREFIX_INVALID', `invalid prefix: ${prefix}`);
  }
  const { rows: collRows } = await pool.query('SELECT e_tag AS etag, version FROM icon_collection WHERE prefix=?', [prefix]);
  const coll = (collRows as Array<{ etag: string; version: string }>)[0];
  let text: string;
  let etag = coll?.etag || '';
  try {
    const res = await fetchWithRetry(collectionJsonUrl(prefix), coll?.etag || '');
    if (res) {
      text = res.body;
      etag = res.etag;
    } else {
      text = await readCachedCollectionJson(prefix);
    }
  } catch (err) {
    // Upstream unavailable: fall back to the last successful cache if present.
    logger.warn({ prefix, err: (err as Error).message }, 'upstream unavailable, trying cache fallback');
    text = await readCachedCollectionJson(prefix);
  }
  assertJsonSize(Buffer.byteLength(text, 'utf8'));
  const data = JSON.parse(text);
  const validated = validateIconSet(data);
  const iconCount = Object.keys(validated.icons || {}).length;
  const version = validated.info?.version || coll?.version || '';
  await writeAtomic(`cache/iconify/json/${prefix}.json`, JSON.stringify(validated));
  await pool.query(
    `UPDATE icon_collection SET cached=1, cached_version=?, e_tag=?, synced_at=${NOW3} WHERE prefix=?`,
    [version, etag, prefix],
  );
  await finishSyncTask(payload.sync_task_id, 2, version, '');
  logger.info({ prefix, iconCount }, 'collection content cached');
  return { mode: 'content', prefix, icon_count: iconCount, version };
}

async function readCachedCollections(): Promise<string> {
  const { readKeyText } = await import('../storage/adapter.js');
  return readKeyText('cache/iconify/collections.json');
}
async function readCachedCollectionJson(prefix: string): Promise<string> {
  const { readKeyText } = await import('../storage/adapter.js');
  return readKeyText(`cache/iconify/json/${prefix}.json`);
}
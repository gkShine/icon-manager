import type { PoolConnection } from 'mysql2/promise';
import { deriveLicenseStatus } from './license.js';

export interface IconRecordInput {
  libraryId: number;
  name: string;
  title: string;
  width: number;
  height: number;
  body: string;
  originalKey: string;
  processedKey: string;
  contentHash: string;
  sourceType: number; // 1 public; 2 upload; 3 manual
  source: {
    provider: string;
    collectionPrefix: string;
    sourceName: string;
    sourceVersion: string;
    sourceUrl: string;
    author: string;
    license: string;
    licenseUrl: string;
    attribution: string;
  };
  categoryIds: number[];
  tagIds: number[];
}

export interface IconRecordResult {
  status: 'ok' | 'conflict' | 'error';
  iconId?: number;
  error?: string;
  reused?: boolean;
}

// insertIconRecord writes source + icon + relations in the caller's transaction.
// Conflict policy: same name + same hash → reuse; same name + different hash → conflict.
export async function insertIconRecord(conn: PoolConnection, input: IconRecordInput): Promise<IconRecordResult> {
  const [existingRows] = await conn.query(
    'SELECT id, content_hash FROM icon_item WHERE library_id=? AND name=?',
    [input.libraryId, input.name],
  );
  const existing = existingRows as Array<{ id: number; content_hash: string }>;
  if (existing.length) {
    if (existing[0].content_hash === input.contentHash) {
      return { status: 'ok', iconId: existing[0].id, reused: true };
    }
    return { status: 'conflict', error: 'ICON_NAME_CONFLICT' };
  }

  const licenseStatus = deriveLicenseStatus(input.source.license, input.source.attribution);
  const [srcRes] = await conn.query(
    `INSERT INTO icon_source (provider, collection_prefix, source_name, source_version, source_url, author, license, license_url, license_status, attribution, imported_at)
     VALUES (?,?,?,?,?,?,?,?,?,?,NOW())`,
    [
      input.source.provider, input.source.collectionPrefix, input.source.sourceName,
      input.source.sourceVersion, input.source.sourceUrl, input.source.author,
      input.source.license, input.source.licenseUrl, licenseStatus, input.source.attribution,
    ],
  );
  const sourceId = (srcRes as any).insertId as number;

  const [iconRes] = await conn.query(
    `INSERT INTO icon_item (library_id, name, title, width, height, body, original_file, processed_file, content_hash, source_type, source_id, status, created_at, updated_at)
     VALUES (?,?,?,?,?,?,?,?,?,?,?,1,NOW(),NOW())`,
    [
      input.libraryId, input.name, input.title, input.width, input.height, input.body,
      input.originalKey, input.processedKey, input.contentHash, input.sourceType, sourceId,
    ],
  );
  const iconId = (iconRes as any).insertId as number;

  for (const cid of input.categoryIds || []) {
    await conn.query('INSERT IGNORE INTO icon_category_relation (icon_id, category_id) VALUES (?,?)', [iconId, cid]);
  }
  for (const tid of input.tagIds || []) {
    await conn.query('INSERT IGNORE INTO icon_tag_relation (icon_id, tag_id) VALUES (?,?)', [iconId, tid]);
  }
  return { status: 'ok', iconId };
}
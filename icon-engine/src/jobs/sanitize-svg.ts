import { pool } from '../db.js';
import { readKeyText, writeAtomic } from '../storage/adapter.js';
import { processSvg, type ColorMode } from './svg-pipeline.js';
import { deriveName, applyStrategy, type NameStrategy } from '../domain/naming.js';
import { insertIconRecord } from '../domain/icon-record.js';
import { SecurityError } from '../security/limits.js';
import { logger } from '../logger.js';
import { ENGINE_VERSION, type JobContext, type JobResult } from './types.js';

interface SanitizeItem {
  item_key: string;
  original_key: string;
  filename: string;
  declared_name?: string;
}

interface SanitizePayload {
  library_id: number;
  color_mode?: ColorMode;
  name_strategy?: NameStrategy;
  name_prefix?: string;
  name_map?: Record<string, string>;
  category_ids?: number[];
  tag_ids?: number[];
  items: SanitizeItem[];
}

export async function runSanitizeSvg(payload: SanitizePayload, ctx: JobContext): Promise<JobResult> {
  const colorMode: ColorMode = payload.color_mode === 'original' ? 'original' : 'currentColor';
  const strategy: NameStrategy = payload.name_strategy || 'keep';
  const items = payload.items || [];
  const results: any[] = [];
  let succeeded = 0;
  let failed = 0;

  for (const item of items) {
    if (await ctx.isCancelled()) break;
    const baseName = deriveName(item.filename, item.declared_name);
    const name = applyStrategy(baseName, strategy, payload.name_prefix || '', payload.name_map || {});
    try {
      const content = await readKeyText(item.original_key);
      const processed = processSvg(content, colorMode);
      const processedKey = `processed/${processed.contentHash.slice(0, 2)}/${processed.contentHash}.svg`;
      const fullSvg = `<svg xmlns="http://www.w3.org/2000/svg" width="${processed.width}" height="${processed.height}" viewBox="0 0 ${processed.width} ${processed.height}">${processed.body}</svg>`;
      await writeAtomic(processedKey, fullSvg);

      const conn = await pool.getConnection();
      try {
        await conn.beginTransaction();
        const rec = await insertIconRecord(conn, {
          libraryId: payload.library_id,
          name,
          title: item.declared_name || item.filename.replace(/\.[^.]+$/, ''),
          width: processed.width,
          height: processed.height,
          body: processed.body,
          originalKey: item.original_key,
          processedKey,
          contentHash: processed.contentHash,
          sourceType: 2,
          source: {
            provider: 'upload', collectionPrefix: '', sourceName: item.filename,
            sourceVersion: '', sourceUrl: '', author: '', license: '', licenseUrl: '', attribution: '',
          },
          categoryIds: payload.category_ids || [],
          tagIds: payload.tag_ids || [],
        });
        if (rec.status === 'conflict') {
          await conn.rollback();
          failed++;
          results.push({ item_key: item.item_key, name, status: 'error', error: 'ICON_NAME_CONFLICT' });
          continue;
        }
        await conn.commit();
        succeeded++;
        results.push({
          item_key: item.item_key, name, status: 'ok', icon_id: rec.iconId, reused: rec.reused || false,
          content_hash: processed.contentHash, processed_key: processedKey,
          width: processed.width, height: processed.height, warnings: processed.warnings, error: null,
        });
      } catch (err) {
        await conn.rollback().catch(() => {});
        throw err;
      } finally {
        conn.release();
      }
    } catch (err) {
      failed++;
      const code = err instanceof SecurityError ? err.code : 'PROCESS_ERROR';
      const message = (err as Error).message;
      logger.warn({ item: item.item_key, code }, 'sanitize item failed');
      results.push({ item_key: item.item_key, name, status: 'error', error: code, message });
    }
  }

  return {
    processor: { engine: ENGINE_VERSION },
    succeeded,
    failed,
    total: items.length,
    items: results,
  };
}
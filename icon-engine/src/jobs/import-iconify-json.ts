import { validateIconSet } from '@iconify/utils';
import { IconSet } from '@iconify/tools';
import { pool } from '../db.js';
import { readKey, writeAtomic } from '../storage/adapter.js';
import { assertJsonSize, SecurityError } from '../security/limits.js';
import { processSvg, type ColorMode } from './svg-pipeline.js';
import { applyStrategy, type NameStrategy } from '../domain/naming.js';
import { insertIconRecord } from '../domain/icon-record.js';
import { logger } from '../logger.js';
import { ENGINE_VERSION, type JobContext, type JobResult } from './types.js';

interface ImportPayload {
  json_key: string;
  library_id: number;
  names?: string[];
  color_mode?: ColorMode;
  name_strategy?: NameStrategy;
  name_prefix?: string;
  name_map?: Record<string, string>;
  category_ids?: number[];
  tag_ids?: number[];
  source: {
    provider: string;
    collection_prefix: string;
    source_version: string;
    source_url: string;
    author: string;
    license: string;
    license_url: string;
    attribution: string;
  };
}

export async function runImportIconifyJson(payload: ImportPayload, ctx: JobContext): Promise<JobResult> {
  const buf = await readKey(payload.json_key);
  assertJsonSize(buf.length);
  let data: any;
  try {
    data = JSON.parse(buf.toString('utf8'));
  } catch (err) {
    throw new SecurityError('JSON_PARSE_ERROR', (err as Error).message);
  }
  // IconifyJSON is untrusted: validate before use.
  const validated = validateIconSet(data);
  const set = new IconSet(validated);
  const colorMode: ColorMode = payload.color_mode === 'original' ? 'original' : 'currentColor';
  const strategy: NameStrategy = payload.name_strategy || 'keep';
  const wanted = payload.names && payload.names.length ? new Set(payload.names) : null;

  const allNames = set.list();
  const results: any[] = [];
  let succeeded = 0;
  let failed = 0;

  for (const upstreamName of allNames) {
    if (wanted && !wanted.has(upstreamName)) continue;
    if (await ctx.isCancelled()) break;
    const name = applyStrategy(upstreamName, strategy, payload.name_prefix || '', payload.name_map || {});
    try {
      const svg = set.toSVG(upstreamName);
      if (!svg) {
        failed++;
        results.push({ name, source_name: upstreamName, status: 'error', error: 'ICON_RENDER_FAILED' });
        continue;
      }
      const processed = processSvg(svg.toString(), colorMode);
      const processedKey = `processed/${processed.contentHash.slice(0, 2)}/${processed.contentHash}.svg`;
      const fullSvg = `<svg xmlns="http://www.w3.org/2000/svg" width="${processed.width}" height="${processed.height}" viewBox="0 0 ${processed.width} ${processed.height}">${processed.body}</svg>`;
      await writeAtomic(processedKey, fullSvg);

      const conn = await pool.getConnection();
      try {
        await conn.beginTransaction();
        const rec = await insertIconRecord(conn, {
          libraryId: payload.library_id,
          name,
          title: upstreamName,
          width: processed.width,
          height: processed.height,
          body: processed.body,
          originalKey: payload.json_key,
          processedKey,
          contentHash: processed.contentHash,
          sourceType: 1,
          source: {
            provider: payload.source.provider || 'iconify',
            collectionPrefix: payload.source.collection_prefix,
            sourceName: upstreamName,
            sourceVersion: payload.source.source_version,
            sourceUrl: payload.source.source_url,
            author: payload.source.author,
            license: payload.source.license,
            licenseUrl: payload.source.license_url,
            attribution: payload.source.attribution,
          },
          categoryIds: payload.category_ids || [],
          tagIds: payload.tag_ids || [],
        });
        if (rec.status === 'conflict') {
          await conn.rollback();
          failed++;
          results.push({ name, source_name: upstreamName, status: 'error', error: 'ICON_NAME_CONFLICT' });
          continue;
        }
        await conn.commit();
        succeeded++;
        results.push({
          name, source_name: upstreamName, status: 'ok', icon_id: rec.iconId, reused: rec.reused || false,
          content_hash: processed.contentHash, width: processed.width, height: processed.height,
          warnings: processed.warnings, error: null,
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
      logger.warn({ name, code }, 'import item failed');
      results.push({ name, source_name: upstreamName, status: 'error', error: code, message: (err as Error).message });
    }
  }

  return { processor: { engine: ENGINE_VERSION }, succeeded, failed, total: results.length, items: results };
}
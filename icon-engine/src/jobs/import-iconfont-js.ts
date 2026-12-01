import { pool } from '../db.js';
import { readKeyText, writeAtomic } from '../storage/adapter.js';
import { processSvg, type ColorMode } from './svg-pipeline.js';
import { applyStrategy, toKebab, type NameStrategy } from '../domain/naming.js';
import { insertIconRecord } from '../domain/icon-record.js';
import { SecurityError } from '../security/limits.js';
import { logger } from '../logger.js';
import { ENGINE_VERSION, type JobContext, type JobResult } from './types.js';

interface IconfontPayload {
  js_key: string;
  filename?: string;
  library_id: number;
  color_mode?: ColorMode;
  name_strategy?: NameStrategy;
  name_prefix?: string;
  name_map?: Record<string, string>;
  strip_prefix?: string;
  category_ids?: number[];
  tag_ids?: number[];
}

interface SymbolBlock {
  id: string;
  viewBox: string;
  fill: string;
  inner: string;
}

const MAX_SYMBOLS = 2000;

// iconfont.js embeds the sprite as a JS string literal; undo string escapes per block.
function unescapeJs(s: string): string {
  return s.replace(/\\(.)/g, (_, c: string) => {
    if (c === 'n') return '\n';
    if (c === 'r') return '\r';
    if (c === 't') return '\t';
    return c;
  });
}

export function extractSymbols(js: string): SymbolBlock[] {
  const out: SymbolBlock[] = [];
  const re = /<symbol\b([^>]*)>([\s\S]*?)<\/symbol>/gi;
  let m: RegExpExecArray | null;
  while ((m = re.exec(js))) {
    const attrs = unescapeJs(m[1]);
    const id = /(?:^|\s)id\s*=\s*"([^"]*)"/i.exec(attrs)?.[1]?.trim() || '';
    if (!id) continue;
    const viewBox = /(?:^|\s)viewBox\s*=\s*"([^"]*)"/i.exec(attrs)?.[1]?.trim() || '0 0 1024 1024';
    const fill = /(?:^|\s)fill\s*=\s*"([^"]*)"/i.exec(attrs)?.[1]?.trim() || '';
    out.push({ id, viewBox, fill, inner: unescapeJs(m[2]) });
    if (out.length > MAX_SYMBOLS) throw new SecurityError('TOO_MANY_SYMBOLS', `symbol 数量超出限制 ${MAX_SYMBOLS}`);
  }
  return out;
}

export async function runImportIconfontJs(payload: IconfontPayload, ctx: JobContext): Promise<JobResult> {
  const js = await readKeyText(payload.js_key);
  const symbols = extractSymbols(js);
  if (!symbols.length) throw new SecurityError('NO_SYMBOLS', '未在 iconfont.js 中找到 <symbol> 精灵图');
  const colorMode: ColorMode = payload.color_mode === 'original' ? 'original' : 'currentColor';
  const strategy: NameStrategy = payload.name_strategy || 'keep';
  const strip = payload.strip_prefix || '';
  const filename = payload.filename || 'iconfont.js';

  const results: any[] = [];
  let succeeded = 0;
  let failed = 0;

  for (const sym of symbols) {
    if (await ctx.isCancelled()) break;
    let base = sym.id;
    if (strip && base.startsWith(strip)) base = base.slice(strip.length);
    else if (base.startsWith('icon-')) base = base.slice(5);
    const name = applyStrategy(toKebab(base) || 'icon', strategy, payload.name_prefix || '', payload.name_map || {});
    try {
      const fillAttr = sym.fill ? ` fill="${sym.fill}"` : '';
      const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${sym.viewBox}"${fillAttr}>${sym.inner}</svg>`;
      const processed = processSvg(svg, colorMode);
      const processedKey = `processed/${processed.contentHash.slice(0, 2)}/${processed.contentHash}.svg`;
      const fullSvg = `<svg xmlns="http://www.w3.org/2000/svg" width="${processed.width}" height="${processed.height}" viewBox="0 0 ${processed.width} ${processed.height}">${processed.body}</svg>`;
      await writeAtomic(processedKey, fullSvg);

      const conn = await pool.getConnection();
      try {
        await conn.beginTransaction();
        const rec = await insertIconRecord(conn, {
          libraryId: payload.library_id,
          name,
          title: sym.id,
          width: processed.width,
          height: processed.height,
          body: processed.body,
          originalKey: payload.js_key,
          processedKey,
          contentHash: processed.contentHash,
          sourceType: 2,
          source: {
            provider: 'iconfont', collectionPrefix: '', sourceName: `${filename}#${sym.id}`,
            sourceVersion: '', sourceUrl: '', author: '', license: '', licenseUrl: '', attribution: '',
          },
          categoryIds: payload.category_ids || [],
          tagIds: payload.tag_ids || [],
        });
        if (rec.status === 'conflict') {
          await conn.rollback();
          failed++;
          results.push({ item_key: sym.id, name, status: 'error', error: 'ICON_NAME_CONFLICT' });
          continue;
        }
        await conn.commit();
        succeeded++;
        results.push({
          item_key: sym.id, name, status: 'ok', icon_id: rec.iconId, reused: rec.reused || false,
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
      logger.warn({ symbol: sym.id, code }, 'iconfont symbol failed');
      results.push({ item_key: sym.id, name, status: 'error', error: code, message: (err as Error).message });
    }
  }

  return {
    processor: { engine: ENGINE_VERSION },
    succeeded,
    failed,
    total: symbols.length,
    items: results,
  };
}
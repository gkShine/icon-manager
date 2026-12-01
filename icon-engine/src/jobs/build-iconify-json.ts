import { blankIconSet } from '@iconify/tools';
import { validateIconSet } from '@iconify/utils';
import { pool, NOW3 } from '../db.js';
import { readKeyText, writeAtomic, deleteKey, sha256Hex } from '../storage/adapter.js';
import { buildLicenseSummary, type LicenseSourceItem } from '../domain/license.js';
import { buildVuePackage } from './vue-package.js';
import { SecurityError } from '../security/limits.js';
import { logger } from '../logger.js';
import { ENGINE_VERSION, type JobContext, type JobResult } from './types.js';

interface SnapshotIcon {
  icon_id: number;
  name: string;
  body: string;
  width: number;
  height: number;
  content_hash: string;
}

interface Snapshot {
  export_id: number;
  library_id: number;
  prefix: string;
  version: string;
  include_info?: boolean;
  include_categories?: boolean;
  include_aliases?: boolean;
  format?: string;
  info?: Record<string, unknown>;
  icons: SnapshotIcon[];
  categories?: Record<string, string[]>;
  aliases?: Record<string, string>;
  sources?: LicenseSourceItem[];
}

const PREFIX_RE = /^[a-z0-9][a-z0-9-]{0,30}[a-z0-9]$|^[a-z0-9]{2}$/;
const NAME_RE = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

export async function runBuildIconifyJson(payload: { snapshot_key: string; export_id: number }, ctx: JobContext): Promise<JobResult> {
  const snapText = await readKeyText(payload.snapshot_key);
  const snap: Snapshot = JSON.parse(snapText);

  if (!PREFIX_RE.test(snap.prefix)) {
    throw new SecurityError('PREFIX_INVALID', `invalid prefix: ${snap.prefix}`);
  }
  const names = new Set<string>();
  for (const icon of snap.icons) {
    if (!NAME_RE.test(icon.name)) throw new SecurityError('ICON_NAME_INVALID', `invalid icon name: ${icon.name}`);
    if (!icon.body) throw new SecurityError('ICON_BODY_EMPTY', `empty body: ${icon.name}`);
    if (names.has(icon.name)) throw new SecurityError('ICON_NAME_DUPLICATE', `duplicate icon: ${icon.name}`);
    names.add(icon.name);
  }

  // Alias validation: targets must exist; no cycles.
  const aliases = snap.aliases || {};
  for (const [alias, target] of Object.entries(aliases)) {
    if (!names.has(target) && !aliases[target]) {
      throw new SecurityError('ALIAS_DANGLING', `alias ${alias} targets missing icon ${target}`);
    }
  }
  for (const alias of Object.keys(aliases)) {
    const seen = new Set<string>();
    let cur: string | undefined = alias;
    while (cur && aliases[cur]) {
      if (seen.has(cur)) throw new SecurityError('ALIAS_CYCLE', `alias cycle at ${alias}`);
      seen.add(cur);
      cur = aliases[cur];
    }
  }

  const format = snap.format || 'json';
  const iconCount = snap.icons.length;
  const licenseSummary = buildLicenseSummary(snap.sources || []);
  const licensesKey = `exports/${snap.prefix}/${snap.version}/licenses.json`;
  const manifestKey = `exports/${snap.prefix}/${snap.version}/manifest.json`;

  let fileKey: string;
  let fileData: Buffer | string;
  let contentHash: string;
  let manifestFiles: Record<string, string>;

  if (format === 'vue') {
    const pkg = await buildVuePackage(
      {
        prefix: snap.prefix,
        version: snap.version,
        icons: snap.icons,
        aliases: snap.aliases,
        include_aliases: snap.include_aliases,
        info: snap.info,
      },
      licenseSummary,
    );
    fileKey = `exports/${snap.prefix}/${snap.version}/${snap.prefix}-vue.zip`;
    fileData = pkg.zip;
    contentHash = pkg.contentHash;
    manifestFiles = { package: `${snap.prefix}-vue.zip`, licenses: 'licenses.json' };
  } else {
    const set = blankIconSet(snap.prefix);
    for (const icon of snap.icons) {
      set.setIcon(icon.name, { body: icon.body, width: icon.width, height: icon.height });
    }
    if (snap.include_aliases !== false) {
      for (const [alias, target] of Object.entries(aliases)) {
        if (names.has(target)) set.setAlias(alias, target);
      }
    }
    if (snap.include_categories !== false && snap.categories) {
      for (const [cat, iconNames] of Object.entries(snap.categories)) {
        for (const n of iconNames) {
          if (names.has(n)) set.toggleCategory(n, cat, true);
        }
      }
    }

    const exported: any = set.export();
    if (snap.include_info !== false && snap.info) exported.info = snap.info;
    if (snap.include_categories === false) delete exported.categories;
    if (snap.include_aliases === false) delete exported.aliases;
    delete exported.lastModified; // determinism: no timestamps inside icons.json

    const validated = validateIconSet(exported) as any;
    delete validated.lastModified;
    const jsonText = format === 'minify' ? JSON.stringify(validated) : JSON.stringify(validated, null, 2);
    fileKey = `exports/${snap.prefix}/${snap.version}/${snap.prefix}.json`;
    fileData = jsonText;
    contentHash = sha256Hex(jsonText);
    manifestFiles = { icons: `${snap.prefix}.json`, licenses: 'licenses.json' };
  }

  const ext = format === 'vue' ? '.zip' : '.json';
  const manifest = {
    export_id: snap.export_id,
    prefix: snap.prefix,
    version: snap.version,
    format,
    icon_count: iconCount,
    content_hash: contentHash,
    engine: ENGINE_VERSION,
    generated_at: new Date().toISOString(),
    files: manifestFiles,
  };

  // Version-conflict check + record update in one transaction.
  const conn = await pool.getConnection();
  try {
    await conn.beginTransaction();
    const { rows } = await conn.query(
      "SELECT id, content_hash, file_path FROM icon_export WHERE library_id=? AND version=? AND status=2 AND id<>?",
      [snap.library_id, snap.version, snap.export_id],
    );
    const prior = rows as Array<{ id: number; content_hash: string; file_path: string }>;
    // Only compare against prior exports of the same artifact kind (.json vs .zip).
    const sameKind = prior.filter((p) => (p.file_path || '').endsWith(ext));
    if (sameKind.length && sameKind[0].content_hash && sameKind[0].content_hash !== contentHash) {
      await conn.rollback();
      throw new SecurityError('EXPORT_VERSION_CONFLICT', `version ${snap.version} already exported with different content`);
    }
    await writeAtomic(fileKey, fileData);
    await writeAtomic(licensesKey, JSON.stringify(licenseSummary, null, 2));
    await writeAtomic(manifestKey, JSON.stringify(manifest, null, 2));
    await conn.query(
      `UPDATE icon_export SET status=2, file_path=?, content_hash=?, icon_count=?, error_message='', finished_at=${NOW3} WHERE id=?`,
      [fileKey, contentHash, iconCount, snap.export_id],
    );
    await conn.commit();
  } catch (err) {
    await conn.rollback().catch(() => {});
    throw err;
  } finally {
    conn.release();
  }

  await deleteKey(payload.snapshot_key).catch(() => {});
  logger.info({ export_id: snap.export_id, format, iconCount, contentHash }, 'export built');

  return {
    file_key: fileKey,
    content_hash: contentHash,
    icon_count: iconCount,
    licenses_key: licensesKey,
    manifest_key: manifestKey,
    format,
    warnings: licenseSummary.warnings,
  };
}
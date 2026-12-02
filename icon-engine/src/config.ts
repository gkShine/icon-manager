import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { load } from 'js-yaml';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

interface FileConfig {
  database?: { driver?: string; dsn?: string; host?: string; port?: number; user?: string; password?: string; name?: string };
  storage?: { root?: string };
  engine?: { concurrency?: number; poll_idle_ms?: number; lease_seconds?: number; heartbeat_seconds?: number };
  iconify?: { collections_url?: string; json_base_url?: string };
  limits?: {
    max_upload_bytes?: number;
    max_zip_total_bytes?: number;
    max_zip_files?: number;
    max_json_bytes?: number;
    max_xml_depth?: number;
    max_xml_elements?: number;
    item_timeout_ms?: number;
  };
}

// Precedence: env > config.yaml > built-in defaults.
function loadFile(): FileConfig {
  const candidates = [
    process.env.CONFIG_FILE,
    'configs/config.yaml',
    'config.yaml',
    '../configs/config.yaml',
    '../config.yaml',
    path.resolve(__dirname, '../../configs/config.yaml'),
    path.resolve(__dirname, '../../config.yaml'),
    path.resolve(__dirname, '../configs/config.yaml'),
    path.resolve(__dirname, '../config.yaml'),
  ];
  for (const p of candidates) {
    if (!p) continue;
    let text: string;
    try {
      text = fs.readFileSync(p, 'utf8');
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code === 'ENOENT') continue;
      throw e;
    }
    return (load(text) as FileConfig) || {};
  }
  return {};
}

const fc = loadFile();

const dbDsn = str('DATABASE_DSN', fc.database?.dsn, '');
const dbDriver = str('DATABASE_DRIVER', fc.database?.driver, '')
  || (/^postgres(ql)?:\/\//.test(dbDsn) || dbDsn.includes('host=') ? 'postgres' : 'mysql');

// A postgres URL DSN carries all connection fields; individual fields still win.
let dsnUrl: URL | null = null;
if (dbDriver === 'postgres' && /^postgres(ql)?:\/\//.test(dbDsn)) {
  try { dsnUrl = new URL(dbDsn); } catch { dsnUrl = null; }
}

function str(key: string, fileVal: string | undefined, def: string): string {
  return process.env[key] || fileVal || def;
}

function int(key: string, fileVal: number | undefined, def: number): number {
  const v = process.env[key];
  if (v) {
    const n = parseInt(v, 10);
    if (Number.isFinite(n)) return n;
  }
  return fileVal ?? def;
}

export const config = {
  db: {
    driver: dbDriver,
    host: str('DB_HOST', fc.database?.host, dsnUrl?.hostname || '127.0.0.1'),
    port: int('DB_PORT', fc.database?.port, dsnUrl?.port ? parseInt(dsnUrl.port, 10) : (dbDriver === 'postgres' ? 5432 : 3306)),
    user: str('DB_USER', fc.database?.user, dsnUrl ? decodeURIComponent(dsnUrl.username) : 'icons'),
    password: str('DB_PASSWORD', fc.database?.password, dsnUrl ? decodeURIComponent(dsnUrl.password) : ''),
    database: str('DB_NAME', fc.database?.name, dsnUrl?.pathname.slice(1) || 'icons'),
  },
  storageRoot: path.resolve(str('STORAGE_ROOT', fc.storage?.root, './data')),
  concurrency: int('ENGINE_CONCURRENCY', fc.engine?.concurrency, 2),
  pollIdleMs: int('ENGINE_POLL_IDLE_MS', fc.engine?.poll_idle_ms, 2000),
  leaseSeconds: int('ENGINE_LEASE_SECONDS', fc.engine?.lease_seconds, 90),
  heartbeatSeconds: int('ENGINE_HEARTBEAT_SECONDS', fc.engine?.heartbeat_seconds, 15),
  workerId: str('ENGINE_WORKER_ID', undefined, `engine-${process.pid}-${Math.random().toString(36).slice(2, 8)}`),
  collectionsUrl: str('ICONIFY_COLLECTIONS_URL', fc.iconify?.collections_url, 'https://raw.githubusercontent.com/iconify/icon-sets/master/collections.json'),
  jsonBaseUrl: str('ICONIFY_JSON_BASE_URL', fc.iconify?.json_base_url, 'https://raw.githubusercontent.com/iconify/icon-sets/master/json'),
  limits: {
    maxSvgBytes: int('MAX_UPLOAD_BYTES', fc.limits?.max_upload_bytes, 1048576),
    maxZipTotalBytes: int('MAX_ZIP_TOTAL_BYTES', fc.limits?.max_zip_total_bytes, 52428800),
    maxZipFiles: int('MAX_ZIP_FILES', fc.limits?.max_zip_files, 2000),
    maxJsonBytes: int('MAX_JSON_BYTES', fc.limits?.max_json_bytes, 10485760),
    maxXmlDepth: int('MAX_XML_DEPTH', fc.limits?.max_xml_depth, 64),
    maxXmlElements: int('MAX_XML_ELEMENTS', fc.limits?.max_xml_elements, 10000),
    itemTimeoutMs: int('ENGINE_ITEM_TIMEOUT_MS', fc.limits?.item_timeout_ms, 30000),
  },
};

export type Config = typeof config;
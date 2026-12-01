import mysql from 'mysql2/promise';
import pg from 'pg';
import { config } from './config.js';
import { logger } from './logger.js';

export interface QueryResult {
  rows: any[];
  affectedRows: number;
  insertId: number;
}

export interface DbConn {
  query(sql: string, params?: any[]): Promise<QueryResult>;
  beginTransaction(): Promise<void>;
  commit(): Promise<void>;
  rollback(): Promise<void>;
  release(): void;
}

export interface DbPool {
  query(sql: string, params?: any[]): Promise<QueryResult>;
  getConnection(): Promise<DbConn>;
  end(): Promise<void>;
}

export const isPg = config.db.driver === 'postgres';

// Dialect helpers: SQL fragments that differ between MySQL and PostgreSQL.
export const NOW3 = isPg ? 'NOW()' : 'NOW(3)';

export function plusSeconds(expr: string | number): string {
  return isPg
    ? `(NOW() + (${expr} * INTERVAL '1 second'))`
    : `DATE_ADD(NOW(3), INTERVAL ${expr} SECOND)`;
}

export function insertIgnore(table: string, cols: string, placeholders: string): string {
  return isPg
    ? `INSERT INTO ${table} (${cols}) VALUES (${placeholders}) ON CONFLICT DO NOTHING`
    : `INSERT IGNORE INTO ${table} (${cols}) VALUES (${placeholders})`;
}

function mysqlResult(res: any): QueryResult {
  if (Array.isArray(res)) return { rows: res, affectedRows: res.length, insertId: 0 };
  return { rows: [], affectedRows: res?.affectedRows ?? 0, insertId: res?.insertId ?? 0 };
}

function createMysqlPool(): DbPool {
  const pool = mysql.createPool({
    host: config.db.host,
    port: config.db.port,
    user: config.db.user,
    password: config.db.password,
    database: config.db.database,
    waitForConnections: true,
    connectionLimit: 8,
    queueLimit: 0,
    timezone: 'Z',
    dateStrings: false,
    charset: 'utf8mb4',
  });
  return {
    async query(sql, params) {
      const [res] = await pool.query(sql, params);
      return mysqlResult(res);
    },
    async getConnection() {
      const conn = await pool.getConnection();
      return {
        async query(sql, params) {
          const [res] = await conn.query(sql, params);
          return mysqlResult(res);
        },
        beginTransaction: () => conn.beginTransaction(),
        commit: () => conn.commit(),
        rollback: () => conn.rollback(),
        release: () => conn.release(),
      };
    },
    end: () => pool.end(),
  };
}

// pg returns int8 (bigint/bigserial) as strings by default; ids must be numbers.
pg.types.setTypeParser(20, (v) => parseInt(v, 10));

function toPgPlaceholders(sql: string): string {
  let i = 0;
  return sql.replace(/\?/g, () => `$${++i}`);
}

function createPgPool(): DbPool {
  const pool = new pg.Pool({
    host: config.db.host,
    port: config.db.port,
    user: config.db.user,
    password: config.db.password,
    database: config.db.database,
    max: 8,
  });
  async function run(client: { query: (text: string, params?: any[]) => Promise<pg.QueryResult> }, sql: string, params?: any[]): Promise<QueryResult> {
    let text = toPgPlaceholders(sql);
    const isInsert = /^\s*INSERT\s/i.test(text);
    // Relation tables use composite PKs without an id column; RETURNING * is safe everywhere.
    if (isInsert && !/RETURNING/i.test(text)) text += ' RETURNING *';
    const res = await client.query(text, params);
    return {
      rows: res.rows,
      affectedRows: res.rowCount ?? 0,
      insertId: isInsert && res.rows.length ? Number(res.rows[0].id ?? 0) : 0,
    };
  }
  return {
    query: (sql, params) => run(pool, sql, params),
    async getConnection() {
      const client = await pool.connect();
      return {
        query: (sql, params) => run(client, sql, params),
        beginTransaction: async () => { await client.query('BEGIN'); },
        commit: async () => { await client.query('COMMIT'); },
        rollback: async () => { await client.query('ROLLBACK'); },
        release: () => client.release(),
      };
    },
    end: () => pool.end(),
  };
}

export const pool: DbPool = isPg ? createPgPool() : createMysqlPool();

export interface EngineTaskRow {
  id: number;
  task_type: string;
  status: number;
  payload: string;
  result: string | null;
  error_code: string;
  error_message: string | null;
  ref_type: string;
  ref_id: number;
  attempts: number;
  max_attempts: number;
  worker_id: string;
  cancel_requested: number;
}

// claimTasks optimistically claims up to `slots` queued tasks (multi-worker safe).
export async function claimTasks(slots: number): Promise<EngineTaskRow[]> {
  if (slots <= 0) return [];
  const { rows } = await pool.query(
    `SELECT id FROM engine_task WHERE status=0 AND next_run_at<=${NOW3} ORDER BY priority DESC, id ASC LIMIT ?`,
    [slots],
  );
  const candidates = rows as Array<{ id: number }>;
  const claimed: EngineTaskRow[] = [];
  for (const cand of candidates) {
    const res = await pool.query(
      `UPDATE engine_task SET status=1, worker_id=?, attempts=attempts+1, started_at=${NOW3},
       lease_expires_at=${plusSeconds('?')}, heartbeat_at=${NOW3}
       WHERE id=? AND status=0`,
      [config.workerId, config.leaseSeconds, cand.id],
    );
    if (res.affectedRows === 1) {
      const full = await pool.query('SELECT * FROM engine_task WHERE id=?', [cand.id]);
      const arr = full.rows as EngineTaskRow[];
      if (arr.length) claimed.push(arr[0]);
    }
  }
  return claimed;
}

// heartbeat renews the lease; returns false if the lease was stolen or cancelled.
export async function heartbeat(taskId: number): Promise<boolean> {
  const res = await pool.query(
    `UPDATE engine_task SET heartbeat_at=${NOW3}, lease_expires_at=${plusSeconds('?')}
     WHERE id=? AND worker_id=? AND status=1`,
    [config.leaseSeconds, taskId, config.workerId],
  );
  return res.affectedRows === 1;
}

export async function isCancelRequested(taskId: number): Promise<boolean> {
  const { rows } = await pool.query('SELECT cancel_requested, status FROM engine_task WHERE id=?', [taskId]);
  const arr = rows as Array<{ cancel_requested: number; status: number }>;
  if (!arr.length) return true;
  return arr[0].cancel_requested === 1 || arr[0].status === 4;
}

export async function completeTask(taskId: number, result: unknown): Promise<void> {
  await pool.query(
    `UPDATE engine_task SET status=2, result=?, finished_at=${NOW3}, error_code='', error_message=NULL WHERE id=? AND worker_id=? AND status=1`,
    [JSON.stringify(result), taskId, config.workerId],
  );
}

export async function cancelTask(taskId: number, result: unknown): Promise<void> {
  await pool.query(
    `UPDATE engine_task SET status=4, result=?, finished_at=${NOW3} WHERE id=? AND worker_id=?`,
    [JSON.stringify(result), taskId, config.workerId],
  );
}

// failTask marks permanent failure, or requeues with backoff when retryable.
// Returns true when the task reached a terminal failed state (not requeued).
export async function failTask(taskId: number, errorCode: string, errorMessage: string, retryable: boolean): Promise<boolean> {
  const { rows } = await pool.query('SELECT attempts, max_attempts FROM engine_task WHERE id=?', [taskId]);
  const arr = rows as Array<{ attempts: number; max_attempts: number }>;
  const attempts = arr.length ? arr[0].attempts : 1;
  const maxAttempts = arr.length ? arr[0].max_attempts : 3;
  if (retryable && attempts < maxAttempts) {
    const backoff = Math.min(5 * Math.pow(2, attempts), 300);
    await pool.query(
      `UPDATE engine_task SET status=0, worker_id='', error_code=?, error_message=?,
       next_run_at=${plusSeconds('?')} WHERE id=? AND worker_id=?`,
      [errorCode, errorMessage, backoff, taskId, config.workerId],
    );
    return false;
  }
  await pool.query(
    `UPDATE engine_task SET status=3, error_code=?, error_message=?, finished_at=${NOW3} WHERE id=? AND worker_id=?`,
    [errorCode, errorMessage, taskId, config.workerId],
  );
  return true;
}

// failBusinessRecord mirrors a terminal task failure onto its owning record.
export async function failBusinessRecord(refType: string, refId: number, message: string): Promise<void> {
  if (!refId) return;
  if (refType === 'export') {
    await pool.query(`UPDATE icon_export SET status=3, error_message=?, finished_at=${NOW3} WHERE id=? AND status<>2`, [message, refId]);
  } else if (refType === 'import') {
    await pool.query(`UPDATE icon_import SET status=3, error_message=?, finished_at=${NOW3} WHERE id=? AND status<>2`, [message, refId]);
  } else if (refType === 'sync') {
    await pool.query('UPDATE icon_sync_task SET status=3, error_message=? WHERE id=?', [message, refId]);
  }
}

// reapExpired recovers crashed-worker tasks whose lease expired.
export async function reapExpired(): Promise<number> {
  const res = await pool.query(
    `UPDATE engine_task SET status=0, worker_id='', next_run_at=${plusSeconds(10)}
     WHERE status=1 AND lease_expires_at<${NOW3} AND attempts<max_attempts`,
  );
  const res2 = await pool.query(
    `UPDATE engine_task SET status=3, error_code='LEASE_EXPIRED', error_message='worker lease expired', finished_at=${NOW3}
     WHERE status=1 AND lease_expires_at<${NOW3} AND attempts>=max_attempts`,
  );
  const requeued = res.affectedRows;
  const failed = res2.affectedRows;
  if (requeued || failed) logger.info({ requeued, failed }, 'reaped expired leases');
  return requeued + failed;
}

export async function pingDb(): Promise<void> {
  if (isPg) {
    await pool.query('SELECT 1');
    return;
  }
  const conn = await pool.getConnection();
  try {
    await conn.query('SELECT 1');
  } finally {
    conn.release();
  }
}
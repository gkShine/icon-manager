import mysql from 'mysql2/promise';
import { config } from './config.js';
import { logger } from './logger.js';

export const pool = mysql.createPool({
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
  const [rows] = await pool.query(
    'SELECT id FROM engine_task WHERE status=0 AND next_run_at<=NOW(3) ORDER BY priority DESC, id ASC LIMIT ?',
    [slots],
  );
  const candidates = rows as Array<{ id: number }>;
  const claimed: EngineTaskRow[] = [];
  for (const cand of candidates) {
    const [res] = await pool.query(
      `UPDATE engine_task SET status=1, worker_id=?, attempts=attempts+1, started_at=NOW(3),
       lease_expires_at=DATE_ADD(NOW(3), INTERVAL ? SECOND), heartbeat_at=NOW(3)
       WHERE id=? AND status=0`,
      [config.workerId, config.leaseSeconds, cand.id],
    );
    const affected = (res as mysql.ResultSetHeader).affectedRows;
    if (affected === 1) {
      const [full] = await pool.query('SELECT * FROM engine_task WHERE id=?', [cand.id]);
      const arr = full as EngineTaskRow[];
      if (arr.length) claimed.push(arr[0]);
    }
  }
  return claimed;
}

// heartbeat renews the lease; returns false if the lease was stolen or cancelled.
export async function heartbeat(taskId: number): Promise<boolean> {
  const [res] = await pool.query(
    `UPDATE engine_task SET heartbeat_at=NOW(3), lease_expires_at=DATE_ADD(NOW(3), INTERVAL ? SECOND)
     WHERE id=? AND worker_id=? AND status=1`,
    [config.leaseSeconds, taskId, config.workerId],
  );
  return (res as mysql.ResultSetHeader).affectedRows === 1;
}

export async function isCancelRequested(taskId: number): Promise<boolean> {
  const [rows] = await pool.query('SELECT cancel_requested, status FROM engine_task WHERE id=?', [taskId]);
  const arr = rows as Array<{ cancel_requested: number; status: number }>;
  if (!arr.length) return true;
  return arr[0].cancel_requested === 1 || arr[0].status === 4;
}

export async function completeTask(taskId: number, result: unknown): Promise<void> {
  await pool.query(
    'UPDATE engine_task SET status=2, result=?, finished_at=NOW(3), error_code=\'\', error_message=NULL WHERE id=? AND worker_id=? AND status=1',
    [JSON.stringify(result), taskId, config.workerId],
  );
}

export async function cancelTask(taskId: number, result: unknown): Promise<void> {
  await pool.query(
    'UPDATE engine_task SET status=4, result=?, finished_at=NOW(3) WHERE id=? AND worker_id=?',
    [JSON.stringify(result), taskId, config.workerId],
  );
}

// failTask marks permanent failure, or requeues with backoff when retryable.
// Returns true when the task reached a terminal failed state (not requeued).
export async function failTask(taskId: number, errorCode: string, errorMessage: string, retryable: boolean): Promise<boolean> {
  const [rows] = await pool.query('SELECT attempts, max_attempts FROM engine_task WHERE id=?', [taskId]);
  const arr = rows as Array<{ attempts: number; max_attempts: number }>;
  const attempts = arr.length ? arr[0].attempts : 1;
  const maxAttempts = arr.length ? arr[0].max_attempts : 3;
  if (retryable && attempts < maxAttempts) {
    const backoff = Math.min(5 * Math.pow(2, attempts), 300);
    await pool.query(
      `UPDATE engine_task SET status=0, worker_id='', error_code=?, error_message=?,
       next_run_at=DATE_ADD(NOW(3), INTERVAL ? SECOND) WHERE id=? AND worker_id=?`,
      [errorCode, errorMessage, backoff, taskId, config.workerId],
    );
    return false;
  }
  await pool.query(
    'UPDATE engine_task SET status=3, error_code=?, error_message=?, finished_at=NOW(3) WHERE id=? AND worker_id=?',
    [errorCode, errorMessage, taskId, config.workerId],
  );
  return true;
}

// failBusinessRecord mirrors a terminal task failure onto its owning record.
export async function failBusinessRecord(refType: string, refId: number, message: string): Promise<void> {
  if (!refId) return;
  if (refType === 'export') {
    await pool.query("UPDATE icon_export SET status=3, error_message=?, finished_at=NOW(3) WHERE id=? AND status<>2", [message, refId]);
  } else if (refType === 'import') {
    await pool.query("UPDATE icon_import SET status=3, error_message=?, finished_at=NOW(3) WHERE id=? AND status<>2", [message, refId]);
  } else if (refType === 'sync') {
    await pool.query('UPDATE icon_sync_task SET status=3, error_message=? WHERE id=?', [message, refId]);
  }
}

// reapExpired recovers crashed-worker tasks whose lease expired.
export async function reapExpired(): Promise<number> {
  const [res] = await pool.query(
    `UPDATE engine_task SET status=0, worker_id='', next_run_at=DATE_ADD(NOW(3), INTERVAL 10 SECOND)
     WHERE status=1 AND lease_expires_at<NOW(3) AND attempts<max_attempts`,
  );
  const requeued = (res as mysql.ResultSetHeader).affectedRows;
  const [res2] = await pool.query(
    `UPDATE engine_task SET status=3, error_code='LEASE_EXPIRED', error_message='worker lease expired', finished_at=NOW(3)
     WHERE status=1 AND lease_expires_at<NOW(3) AND attempts>=max_attempts`,
  );
  const failed = (res2 as mysql.ResultSetHeader).affectedRows;
  if (requeued || failed) logger.info({ requeued, failed }, 'reaped expired leases');
  return requeued + failed;
}

export async function pingDb(): Promise<void> {
  const conn = await pool.getConnection();
  try {
    await conn.ping();
  } finally {
    conn.release();
  }
}
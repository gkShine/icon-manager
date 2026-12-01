import { config } from './config.js';
import { logger } from './logger.js';
import { claimTasks, heartbeat, completeTask, failTask, cancelTask, isCancelRequested, reapExpired, pingDb, failBusinessRecord, type EngineTaskRow } from './db.js';
import { ensureStorageDirs } from './storage/adapter.js';
import { SecurityError } from './security/limits.js';
import { PathGuardError } from './security/path-guard.js';
import { runSanitizeSvg } from './jobs/sanitize-svg.js';
import { runImportIconifyJson } from './jobs/import-iconify-json.js';
import { runImportIconfontJs } from './jobs/import-iconfont-js.js';
import { runBuildIconifyJson } from './jobs/build-iconify-json.js';
import { runValidateIconifyJson } from './jobs/validate-iconify-json.js';
import { runSyncCollection } from './jobs/sync-collection.js';
import type { JobRunner } from './jobs/types.js';

const runners: Record<string, JobRunner> = {
  sanitize_svg: runSanitizeSvg as JobRunner,
  import_iconify_json: runImportIconifyJson as JobRunner,
  import_iconfont_js: runImportIconfontJs as JobRunner,
  build_iconify_json: runBuildIconifyJson as JobRunner,
  validate_iconify_json: runValidateIconifyJson as JobRunner,
  sync_collection: runSyncCollection as JobRunner,
};

const running = new Set<number>();
let stopping = false;

export function requestStop(): void {
  stopping = true;
}

async function runTask(task: EngineTaskRow): Promise<void> {
  const runner = runners[task.task_type];
  if (!runner) {
    await failTask(task.id, 'UNKNOWN_TASK_TYPE', `unknown task_type: ${task.task_type}`, false);
    await failBusinessRecord(task.ref_type, task.ref_id, `unknown task_type: ${task.task_type}`).catch(() => {});
    return;
  }
  let payload: any;
  try {
    payload = JSON.parse(task.payload);
  } catch (err) {
    await failTask(task.id, 'PAYLOAD_INVALID', (err as Error).message, false);
    await failBusinessRecord(task.ref_type, task.ref_id, (err as Error).message).catch(() => {});
    return;
  }

  let aborted = false;
  const hb = setInterval(async () => {
    const ok = await heartbeat(task.id).catch(() => false);
    if (!ok) aborted = true;
  }, config.heartbeatSeconds * 1000);

  const ctx = {
    taskId: task.id,
    isCancelled: async () => aborted || (await isCancelRequested(task.id).catch(() => true)),
  };

  const started = Date.now();
  try {
    const result = await runner(payload, ctx);
    clearInterval(hb);
    if (aborted || (await isCancelRequested(task.id).catch(() => false))) {
      await cancelTask(task.id, result);
      logger.info({ task_id: task.id, type: task.task_type }, 'task cancelled');
    } else {
      await completeTask(task.id, result);
      logger.info({ task_id: task.id, type: task.task_type, ms: Date.now() - started }, 'task succeeded');
    }
  } catch (err) {
    clearInterval(hb);
    const permanent = err instanceof SecurityError || err instanceof PathGuardError;
    const code = err instanceof SecurityError ? err.code : err instanceof PathGuardError ? 'PATH_GUARD' : 'ENGINE_ERROR';
    const message = (err as Error).message;
    const terminal = await failTask(task.id, code, message, !permanent).catch(() => false);
    if (terminal) {
      await failBusinessRecord(task.ref_type, task.ref_id, message).catch(() => {});
    }
    logger.warn({ task_id: task.id, type: task.task_type, code, permanent }, 'task failed');
  } finally {
    running.delete(task.id);
  }
}

export async function startWorker(): Promise<void> {
  ensureStorageDirs();
  for (let i = 0; i < 10; i++) {
    try {
      await pingDb();
      break;
    } catch (err) {
      logger.warn({ attempt: i, err: (err as Error).message }, 'engine db connect retry');
      await new Promise((r) => setTimeout(r, 2000));
      if (i === 9) throw err;
    }
  }
  logger.info({ worker_id: config.workerId, concurrency: config.concurrency, storage: config.storageRoot }, 'icon-engine worker started');

  let lastReap = 0;
  while (!stopping) {
    try {
      const now = Date.now();
      if (now - lastReap > 30000) {
        await reapExpired().catch(() => {});
        lastReap = now;
      }
      const free = config.concurrency - running.size;
      let claimedCount = 0;
      if (free > 0) {
        const tasks = await claimTasks(free);
        claimedCount = tasks.length;
        for (const task of tasks) {
          running.add(task.id);
          void runTask(task);
        }
      }
      const delay = claimedCount > 0 ? 500 : config.pollIdleMs + Math.floor(Math.random() * 300);
      await new Promise((r) => setTimeout(r, delay));
    } catch (err) {
      logger.error({ err: (err as Error).message }, 'worker loop error');
      await new Promise((r) => setTimeout(r, 2000));
    }
  }
  // Graceful: wait for running tasks to finish (leases will expire otherwise).
  logger.info({ running: running.size }, 'worker stopping, waiting for running tasks');
  const deadline = Date.now() + 20000;
  while (running.size > 0 && Date.now() < deadline) {
    await new Promise((r) => setTimeout(r, 300));
  }
  logger.info('icon-engine worker stopped');
}
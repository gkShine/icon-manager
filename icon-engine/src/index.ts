import { logger } from './logger.js';
import { startWorker, requestStop } from './worker.js';
import { pool } from './db.js';

function shutdown(signal: string): void {
  logger.info({ signal }, 'shutdown signal received');
  requestStop();
  setTimeout(() => {
    pool.end().catch(() => {});
    process.exit(0);
  }, 22000).unref();
}

process.on('SIGTERM', () => shutdown('SIGTERM'));
process.on('SIGINT', () => shutdown('SIGINT'));

startWorker()
  .then(() => {
    pool.end().catch(() => {});
    process.exit(0);
  })
  .catch((err) => {
    logger.error({ err: (err as Error).message }, 'worker fatal');
    process.exit(1);
  });
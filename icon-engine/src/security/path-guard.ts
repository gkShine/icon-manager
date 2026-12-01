import path from 'node:path';
import { config } from '../config.js';

const KEY_RE = /^(original|processed|cache|exports|tmp)\/[A-Za-z0-9._/-]+$/;

export class PathGuardError extends Error {
  constructor(key: string) {
    super(`invalid storage key: ${key}`);
    this.name = 'PathGuardError';
  }
}

// resolveKey validates a storage key and returns an absolute path contained
// within storageRoot. Keys never derive from user filenames.
export function resolveKey(key: string): string {
  if (typeof key !== 'string' || key.includes('..') || key.includes('\\') || key.includes('\0') || key.startsWith('/')) {
    throw new PathGuardError(key);
  }
  if (!KEY_RE.test(key)) {
    throw new PathGuardError(key);
  }
  const root = config.storageRoot;
  const full = path.resolve(root, key);
  const rel = path.relative(root, full);
  if (rel.startsWith('..') || path.isAbsolute(rel)) {
    throw new PathGuardError(key);
  }
  return full;
}

export function assertKey(key: string): void {
  resolveKey(key);
}
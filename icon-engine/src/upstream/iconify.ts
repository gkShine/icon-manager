import { config } from '../config.js';
import { logger } from '../logger.js';

export interface FetchResult {
  body: string;
  etag: string;
}

async function fetchOnce(url: string, etag: string, timeoutMs: number): Promise<Response> {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), timeoutMs);
  try {
    const headers: Record<string, string> = { 'User-Agent': 'icon-manager-engine/0.1' };
    if (etag) headers['If-None-Match'] = etag;
    return await fetch(url, { headers, signal: ctrl.signal });
  } finally {
    clearTimeout(timer);
  }
}

// fetchWithRetry retries with exponential backoff (3 attempts, 30s timeout).
export async function fetchWithRetry(url: string, etag = ''): Promise<FetchResult | null> {
  let lastErr: unknown;
  for (let attempt = 0; attempt < 3; attempt++) {
    try {
      const res = await fetchOnce(url, etag, 30000);
      if (res.status === 304) return null; // not modified
      if (!res.ok) throw new Error(`HTTP ${res.status} for ${url}`);
      const body = await res.text();
      return { body, etag: res.headers.get('etag') || '' };
    } catch (err) {
      lastErr = err;
      const backoff = 1000 * Math.pow(2, attempt);
      logger.warn({ url, attempt, err: (err as Error).message }, 'upstream fetch retry');
      await new Promise((r) => setTimeout(r, backoff));
    }
  }
  throw new Error(`upstream fetch failed: ${(lastErr as Error)?.message}`);
}

export function collectionsUrl(): string {
  return config.collectionsUrl;
}

export function collectionJsonUrl(prefix: string): string {
  return `${config.jsonBaseUrl}/${prefix}.json`;
}
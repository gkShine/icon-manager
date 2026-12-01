import { sha256Hex } from '../storage/adapter.js';

// canonicalHash matches docs 02 §4: hash over normalized body + width + height.
export function canonicalHash(body: string, width: number, height: number): string {
  return sha256Hex(`${body}|${width}|${height}`);
}
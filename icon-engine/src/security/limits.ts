import { config } from '../config.js';

export class SecurityError extends Error {
  code: string;
  constructor(code: string, message: string) {
    super(message);
    this.name = 'SecurityError';
    this.code = code;
  }
}

export const limits = config.limits;

export function assertSvgSize(bytes: number): void {
  if (bytes > limits.maxSvgBytes) {
    throw new SecurityError('SVG_TOO_LARGE', `SVG exceeds ${limits.maxSvgBytes} bytes`);
  }
}

export function assertJsonSize(bytes: number): void {
  if (bytes > limits.maxJsonBytes) {
    throw new SecurityError('JSON_TOO_LARGE', `JSON exceeds ${limits.maxJsonBytes} bytes`);
  }
}
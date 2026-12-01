import { SaxesParser } from 'saxes';
import { SecurityError, limits } from './limits.js';

export interface GuardResult {
  warnings: string[];
}

// guardSvg performs a non-expanding SAX pre-pass enforcing hard structural
// limits and rejecting dangerous XML constructs before @iconify/tools cleanup.
export function guardSvg(content: string): GuardResult {
  const warnings: string[] = [];
  let depth = 0;
  let maxDepth = 0;
  let elements = 0;
  let rejected: SecurityError | null = null;

  const parser = new SaxesParser({ xmlns: true, position: false });

  parser.on('error', (err) => {
    if (!rejected) rejected = new SecurityError('XML_PARSE_ERROR', `XML parse error: ${err.message}`);
  });
  parser.on('doctype', (doctype: string) => {
    // Reject all DOCTYPE declarations; this also blocks internal/external
    // entity declarations (saxes does not expand entities by default).
    if (!rejected) {
      const code = /ENTITY/i.test(doctype || '') ? 'XML_ENTITY' : 'XML_DOCTYPE';
      rejected = new SecurityError(code, 'DOCTYPE/entity declarations are not allowed');
    }
  });

  parser.on('opentag', (node) => {
    if (rejected) return;
    elements++;
    depth++;
    if (depth > maxDepth) maxDepth = depth;
    if (depth > limits.maxXmlDepth) {
      rejected = new SecurityError('XML_TOO_DEEP', `XML depth exceeds ${limits.maxXmlDepth}`);
      return;
    }
    if (elements > limits.maxXmlElements) {
      rejected = new SecurityError('XML_TOO_COMPLEX', `Element count exceeds ${limits.maxXmlElements}`);
      return;
    }
    const local = (node.local || node.name || '').toLowerCase();
    if (local === 'script') {
      rejected = new SecurityError('SVG_SCRIPT', '<script> is not allowed');
      return;
    }
    if (local === 'foreignobject') {
      rejected = new SecurityError('SVG_FOREIGN_OBJECT', '<foreignObject> is not allowed');
      return;
    }
    for (const attr of Object.values(node.attributes)) {
      const a = attr as { local?: string; name?: string; value?: string };
      const name = (a.local || a.name || '').toLowerCase();
      const value = (a.value || '').trim();
      if (name.startsWith('on')) {
        warnings.push(`removed-event-attribute:${name}`);
      }
      if ((name === 'href' || name === 'src') && /^(https?:)?\/\//i.test(value)) {
        warnings.push(`removed-external-reference:${name}`);
      }
      if (/url\(\s*['"]?(https?:)?\/\//i.test(value)) {
        warnings.push('removed-external-css-url');
      }
    }
  });

  parser.on('closetag', () => {
    if (depth > 0) depth--;
  });

  parser.write(content).close();

  if (rejected) throw rejected;
  return { warnings: Array.from(new Set(warnings)) };
}
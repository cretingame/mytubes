import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const htmlPath = fileURLToPath(new URL('../build/index.html', import.meta.url));
const html = readFileSync(htmlPath, 'utf8');
const problems = [];

if (!/<script\b/i.test(html)) {
  problems.push('no inline script found');
}
if (/<script\b[^>]*\bsrc=/i.test(html)) {
  problems.push('external <script src> found');
}
if (/<link\b[^>]*\brel=(["'])(?:stylesheet|modulepreload|preload)\1/i.test(html)) {
  problems.push('external stylesheet or preload link found');
}
if (html.includes('/api/')) {
  problems.push('API reference found; the static page must not call an API');
}

if (problems.length > 0) {
  console.error(`Single-file verification failed for ${htmlPath}:`);
  for (const problem of problems) console.error(`- ${problem}`);
  process.exit(1);
}

console.log(`Verified single-file build: ${htmlPath} (${html.length} bytes)`);

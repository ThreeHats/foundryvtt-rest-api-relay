/**
 * Merges the captured examples into the generated API reference pages.
 *
 * docgen writes docs/md/api/*.md from the Go route comments; this pass finds
 * each `## METHOD /path` heading and drops the matching example under it, with
 * a code sample per language and the response behind the version selector.
 * Run it through `pnpm run docs:update` — docgen alone rewrites the pages and
 * takes these examples back out.
 */

import * as fs from 'fs';
import * as path from 'path';

interface CapturedExample {
  endpoint: string;
  method: string;
  description: string;
  request: {
    url: string;
    method: string;
    headers: Record<string, string>;
    body?: any;
  };
  response: {
    status: number;
    data: any;
  };
  codeExamples: {
    javascript: string;
    curl: string;
    python: string;
    typescript: string;
    emojicode: string;
  };
}

/** What one call to updateMarkdownWithExamples actually landed. */
interface InjectionResult {
  injected: number;
  unmatched: string[];
}

const { sanitizeExampleForDocs: _sanitize } = require('./shared/sanitize');

function sanitizeExampleForDocs(example: CapturedExample): CapturedExample {
  return _sanitize(example);
}

function generateSingleExample(example: CapturedExample, templatePath: string): string {
  let md = '\n### Code Examples\n\n';

  md += '<Tabs groupId="programming-language">\n';
  
  md += '<TabItem value="javascript" label="JavaScript">\n\n';
  md += '```javascript\n';
  md += example.codeExamples.javascript;
  md += '\n```\n\n';
  md += '</TabItem>\n';

  md += '<TabItem value="curl" label="cURL">\n\n';
  md += '```bash\n';
  md += example.codeExamples.curl;
  md += '\n```\n\n';
  md += '</TabItem>\n';

  md += '<TabItem value="python" label="Python">\n\n';
  md += '```python\n';
  md += example.codeExamples.python;
  md += '\n```\n\n';
  md += '</TabItem>\n';

  md += '<TabItem value="typescript" label="TypeScript">\n\n';
  md += '```typescript\n';
  md += example.codeExamples.typescript;
  md += '\n```\n\n';
  md += '</TabItem>\n';

  md += '<TabItem value="emojicode" label="Emojicode">\n\n';
  md += '```emojicode\n';
  md += example.codeExamples.emojicode;
  md += '\n```\n\n';
  md += '</TabItem>\n';
  md += '</Tabs>\n\n';

  // Response, wrapped in the version selector. The static fence is the
  // fallback the component renders until a version is picked.
  md += '#### Response\n\n';
  md += `<VersionedExample method="${example.method}" path="${templatePath}">\n\n`;
  md += `**Status:** ${example.response.status}\n\n`;
  md += '```json\n';
  md += JSON.stringify(example.response.data, null, 2);
  md += '\n```\n\n';
  md += '</VersionedExample>\n\n';

  return md;
}

function updateMarkdownWithExamples(mdPath: string, examples: CapturedExample[]): InjectionResult {
  const result: InjectionResult = { injected: 0, unmatched: [] };

  if (!fs.existsSync(mdPath)) {
    console.warn(`Markdown file not found: ${mdPath}`);
    return result;
  }

  let content = fs.readFileSync(mdPath, 'utf8');

  if (!content.includes('import Tabs') && examples.length > 0) {
    const lines = content.split('\n');
    let frontmatterEndLine = -1;
    
    if (lines[0] === '---') {
      for (let i = 1; i < lines.length; i++) {
        if (lines[i] === '---') {
          frontmatterEndLine = i;
          break;
        }
      }
    }
    
    if (frontmatterEndLine !== -1) {
      const imports = [
        "import Tabs from '@theme/Tabs';",
        "import TabItem from '@theme/TabItem';",
        ''
      ];
      lines.splice(frontmatterEndLine + 1, 0, ...imports);
      content = lines.join('\n');
    }
  }

  // Remove ALL existing code examples sections (stop before next ## heading or --- separator)
  content = content.replace(/\n### Code Examples\n[\s\S]*?(?=\n## |\n---|$)/g, '');

  for (const example of examples) {
    // Use description for matching if it contains parameter placeholders (e.g., ":uuid"),
    // otherwise fall back to converting the endpoint to a pattern
    let matchEndpoint = example.description;

    // A description that starts with / carries the path, then " - text".
    if (matchEndpoint.startsWith('/')) {
      const dashIndex = matchEndpoint.indexOf(' - ');
      if (dashIndex !== -1) {
        matchEndpoint = matchEndpoint.substring(0, dashIndex);
      }
    }

    // No path in the description, so derive a pattern from the endpoint
    if (!matchEndpoint.startsWith('/')) {
      matchEndpoint = example.endpoint
        .replace(/\/[A-Z][a-z]+\.[a-zA-Z0-9]{16}/g, '/:uuid')
        .replace(/\/[a-zA-Z0-9]{16,}/g, '/:id');
    }

    const escapedEndpoint = matchEndpoint.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

    // The whole section: from ## METHOD /endpoint to the next ---, ## or EOF.
    let endpointSectionRegex = new RegExp(
      `(## ${example.method} ${escapedEndpoint}\\n[\\s\\S]*?)(?=\\n---|\\n## |$)`,
      'i'
    );

    let match = content.match(endpointSectionRegex);

    // If no direct match, try matching against parameterized routes in the markdown
    // e.g., /canvas/tokens should match ## GET /canvas/:documentType
    if (!match) {
      const exampleSegments = matchEndpoint.split('/');
      const headingRegex = new RegExp(`## ${example.method} (/[^\\n]+)`, 'gi');
      let headingMatch;
      while ((headingMatch = headingRegex.exec(content)) !== null) {
        const mdPath = headingMatch[1];
        const mdSegments = mdPath.split('/');
        // A heading segment matches literally, or it is a `:param`.
        if (mdSegments.length === exampleSegments.length) {
          const matches = mdSegments.every((seg, i) => seg === exampleSegments[i] || seg.startsWith(':'));
          if (matches) {
            const escapedMdPath = mdPath.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
            endpointSectionRegex = new RegExp(
              `(## ${example.method} ${escapedMdPath}\\n[\\s\\S]*?)(?=\\n---|\\n## |$)`,
              'i'
            );
            match = content.match(endpointSectionRegex);
            if (match) break;
          }
        }
      }
    }

    if (match) {
      const endpointSection = match[1];
      // The heading's own path is the route template the docs page shows.
      const headingPath = endpointSection.split('\n')[0]
        .replace(new RegExp(`^## ${example.method} `, 'i'), '').trim();
      
      // Check if this section already has code examples
      if (endpointSection.includes('### Code Examples')) {
        // Unreachable: every examples block was removed above.
        continue;
      }
      
      // Find the best insertion point:
      // 1. After ### Try It Out section (after the <ApiTester .../> component)
      // 2. After ### Returns section if no Try It Out
      // 3. After ### Parameters table if no Returns
      let insertionPoint = endpointSection.length;

      // Look for the end of the Try It Out section (after the closing />)
      const tryItOutMatch = endpointSection.match(/### Try It Out\n[\s\S]*?\/>\n/);
      if (tryItOutMatch) {
        insertionPoint = tryItOutMatch.index! + tryItOutMatch[0].length;
      } else {
        // Try to find ### Returns section
        const returnsMatch = endpointSection.match(/### Returns\n\n\*\*[^\n]*?\n/);
        if (returnsMatch) {
          insertionPoint = returnsMatch.index! + returnsMatch[0].length;
        } else {
          // No Returns section, try to find end of Parameters table
          const paramsMatch = endpointSection.match(/### Parameters[\s\S]*?\n\n/);
          if (paramsMatch) {
            insertionPoint = paramsMatch.index! + paramsMatch[0].length;
          }
        }
      }
      
      const exampleSection = generateSingleExample(example, headingPath);
      const before = endpointSection.substring(0, insertionPoint);
      const after = endpointSection.substring(insertionPoint);
      const newEndpointSection = before + exampleSection + after;
      
      // A function replacement, so a `$` in the example is not read as a
      // backreference.
      content = content.replace(endpointSectionRegex, () => newEndpointSection);
      result.injected++;
    } else {
      result.unmatched.push(`${example.method} ${matchEndpoint}`);
      console.warn(`  Warning: Could not find endpoint ${example.method} ${matchEndpoint} in markdown`);
    }
  }

  fs.writeFileSync(mdPath, content);
  console.log(`Updated ${mdPath} with ${result.injected}/${examples.length} examples`);
  return result;
}

async function main() {
  const examplesDir = path.join(__dirname, '../docs/examples');
  const docsDir = path.join(__dirname, '../docs/md/api');

  if (!fs.existsSync(examplesDir)) {
    console.error('Examples directory not found. Run tests first to capture examples.');
    process.exit(1);
  }

  const exampleFiles = fs.readdirSync(examplesDir)
    .filter(file => file.endsWith('-examples.json'));

  console.log(`Found ${exampleFiles.length} example files`);

  // Map example file base names to doc file names when they differ.
  // Every target below was picked by reading the endpoints the capture file
  // holds and finding the generated page whose `## METHOD /path` headings match
  // them, NOT by the name of the file.
  const docFileOverrides: Record<string, string> = {
    'key-request': 'auth',
    'roll-request': 'roll',
    'chat-export': 'chat',
    'door': 'canvas',
    'creature-index': 'compendium',
    'actor-summary': 'entity',
    'batch': 'utility',
    'audit-log': 'utility',
    'environment-export': 'utility',
    'show-image': 'players',
    'player-prompt': 'players',
    // docgen lowercases a whole tag, so the FileSystem tag writes filesystem.md
    'fileSystem': 'filesystem',
    // /canvas/ping + /fog/reset|reveal|hide, /spawn-token -> canvas.md
    'fog-ping': 'canvas',
    'token-spawn': 'canvas',
    // /actors/:actorId/hp and PATCH /patch are Entity-tagged routes
    'hp': 'entity',
    'patch': 'entity',
    // /encounters/:id/combatants/:id/initiative|reroll -> encounter.md
    'initiative': 'encounter',
    // /journals/:uuid/pages... -> journal.md
    'journal-page': 'journal',
    // /pause and /resume are World control routes, documented on utility.md
    'pause': 'utility',
    // /scene/image and /scene/image/raw -> scene.md
    'scene-image': 'scene',
    // Account and dashboard routes. auth.md is the only Auth-tagged page, so
    // they land there. docgen documents only the key-request flow today, so
    // the endpoints below are reported as declared drops (see AUTH_ENDPOINTS_
    // NOT_IN_REFERENCE) rather than as silent losses.
    'account-security': 'auth',
    'connection-tokens': 'auth',
    'credentials': 'auth',
    'notifications': 'auth',
  };

  // Endpoints the generated API reference deliberately does not carry: the
  // dashboard and account-management routes. docgen builds auth.md from
  // buildAuthRoutes() in go-relay/cmd/docgen/main.go, which documents only the
  // scoped-key request flow. The hand-written docs/md/authentication.md
  // describes these routes in prose but has no `## METHOD /path` heading, so
  // the injector cannot target it. Listing them here keeps the unmatched
  // report meaningful instead of drowning it in known noise.
  const AUTH_ENDPOINTS_NOT_IN_REFERENCE = new Set([
    'POST /auth/register', 'POST /auth/login', 'POST /auth/logout',
    'GET /auth/user-data', 'GET /auth/export-data', 'DELETE /auth/account',
    'POST /auth/change-password', 'POST /auth/forgot-password',
    'POST /auth/reset-password', 'POST /auth/regenerate-key',
    'POST /auth/resend-verification', 'GET /auth/validate-reset-token/:token',
    'POST /auth/api-keys', 'GET /auth/api-keys',
    'PATCH /auth/api-keys/:id', 'DELETE /auth/api-keys/:id',
    'GET /api/subscriptions/status',
    // A scoped key calling /structure, captured in the auth suite to show the
    // key works. The file routes to auth.md, so the demo call cannot land.
    'GET /structure (scoped key auto-route)',
    'POST /auth/connection-tokens', 'POST /auth/pair',
    'POST /auth/credentials', 'GET /auth/credentials',
    'PATCH /auth/credentials/:id', 'DELETE /auth/credentials/:id',
    'GET /auth/notification-settings', 'PUT /auth/notification-settings',
    'GET /auth/key-request/:code', 'POST /auth/key-request/:code/approve',
    'POST /auth/key-request/:code/deny',
  ]);

  // A capture file holds WebSocket message examples, not HTTP examples, when
  // its entries carry `messageType` and no `endpoint`. Detecting this by
  // content rather than by an `ws-` filename prefix keeps combat-subscribe,
  // hooks and remote-request out of the HTTP path, where no page can match
  // them and their examples were dropped without a trace.
  function isWsExampleFile(examples: any[]): boolean {
    return examples.length > 0 && !!examples[0].messageType && !examples[0].endpoint;
  }

  // Collect by target markdown first. Several example files can resolve to the
  // same doc (batch, utility, audit-log, environment-export -> utility.md),
  // and each update strips every existing Code Examples section from the file,
  // so one update per doc is what keeps them all.
  const examplesByDoc = new Map<string, CapturedExample[]>();
  const wsExampleFiles: string[] = [];
  // Root cause of the silent-drop bug: a capture file that resolves to no page.
  const unroutedFiles: Array<{ file: string; target: string; count: number }> = [];

  for (const file of exampleFiles) {
    const examplesPath = path.join(examplesDir, file);
    const examples: CapturedExample[] = JSON.parse(fs.readFileSync(examplesPath, 'utf8'));

    if (isWsExampleFile(examples as any[])) {
      wsExampleFiles.push(file);
      continue;
    }

    // Determine the corresponding markdown file
    // e.g., roll-endpoints-examples.json -> roll.md
    // e.g., roll-examples.json -> roll.md
    const baseName = file.replace('-endpoints-examples.json', '').replace('-examples.json', '');
    const docName = docFileOverrides[baseName] ?? baseName;
    const mdPath = path.join(docsDir, `${docName}.md`);

    console.log(`Processing ${file} (${examples.length} examples) -> ${docName}.md`);

    if (!fs.existsSync(mdPath)) {
      unroutedFiles.push({ file, target: `${docName}.md`, count: examples.length });
      continue;
    }

    // Sanitize examples before updating docs
    const sanitizedExamples = examples.map(sanitizeExampleForDocs);
    examplesByDoc.set(mdPath, (examplesByDoc.get(mdPath) ?? []).concat(sanitizedExamples));
  }

  let injectedTotal = 0;
  const unmatchedByDoc = new Map<string, string[]>();

  for (const [mdPath, examples] of examplesByDoc) {
    const r = updateMarkdownWithExamples(mdPath, examples);
    injectedTotal += r.injected;
    if (r.unmatched.length > 0) {
      unmatchedByDoc.set(path.basename(mdPath), r.unmatched);
    }
  }

  let wsInjectedTotal = 0;

  if (wsExampleFiles.length > 0) {
    const wsDocsPath = path.join(docsDir, 'websocket.md');
    if (fs.existsSync(wsDocsPath)) {
      let wsContent = fs.readFileSync(wsDocsPath, 'utf8');

      // Strip the section once, before the loop. Stripping inside the loop made
      // every file but the last one disappear again as soon as it was written.
      wsContent = wsContent.replace(/\n## Code Examples\n[\s\S]*$/, '');
      let wsSection = '\n## Code Examples\n\n';

      for (const file of wsExampleFiles) {
        const wsExamples = JSON.parse(fs.readFileSync(path.join(examplesDir, file), 'utf8'));
        console.log(`Processing WS examples: ${file} (${wsExamples.length} examples) -> websocket.md`);

        // Build a code examples section to append
        let examplesSection = '';

        // Ensure Tabs imports exist
        if (!wsContent.includes('import Tabs') && wsExamples.length > 0) {
          const lines = wsContent.split('\n');
          let frontmatterEnd = -1;
          if (lines[0] === '---') {
            for (let i = 1; i < lines.length; i++) {
              if (lines[i] === '---') { frontmatterEnd = i; break; }
            }
          }
          if (frontmatterEnd !== -1) {
            lines.splice(frontmatterEnd + 1, 0,
              "import Tabs from '@theme/Tabs';",
              "import TabItem from '@theme/TabItem';",
              ''
            );
            wsContent = lines.join('\n');
          }
        }

        for (const example of wsExamples) {
          examplesSection += `### ${example.messageType}\n\n`;
          examplesSection += `${example.description}\n\n`;

          examplesSection += '<Tabs groupId="programming-language">\n';

          examplesSection += '<TabItem value="javascript" label="JavaScript">\n\n';
          examplesSection += '```javascript\n' + example.codeExamples.javascript + '\n```\n\n';
          examplesSection += '</TabItem>\n';

          examplesSection += '<TabItem value="python" label="Python">\n\n';
          examplesSection += '```python\n' + example.codeExamples.python + '\n```\n\n';
          examplesSection += '</TabItem>\n';

          examplesSection += '<TabItem value="typescript" label="TypeScript">\n\n';
          examplesSection += '```typescript\n' + example.codeExamples.typescript + '\n```\n\n';
          examplesSection += '</TabItem>\n';
          examplesSection += '</Tabs>\n\n';

          // Response example
          if (example.response) {
            examplesSection += '#### Response\n\n';
            examplesSection += '```json\n' + JSON.stringify(example.response, null, 2) + '\n```\n\n';
          }
          wsInjectedTotal++;
        }

        wsSection += examplesSection;
      }

      wsContent += wsSection;
      fs.writeFileSync(wsDocsPath, wsContent);
      console.log(`Updated websocket.md with ${wsInjectedTotal} WS examples`);
    } else {
      unroutedFiles.push(...wsExampleFiles.map(file => ({
        file, target: 'websocket.md', count: 0,
      })));
    }
  }

  // ── Drop report ──────────────────────────────────────────────────────────
  // Warn about each example that matches no endpoint heading. Fail on a capture
  // file that resolves to no documentation page.
  const undeclared: string[] = [];
  const declared: string[] = [];
  for (const [doc, endpoints] of unmatchedByDoc) {
    for (const ep of endpoints) {
      (AUTH_ENDPOINTS_NOT_IN_REFERENCE.has(ep) ? declared : undeclared).push(`${doc}: ${ep}`);
    }
  }

  console.log(`\nInjected ${injectedTotal} HTTP examples and ${wsInjectedTotal} WebSocket examples.`);

  if (declared.length > 0) {
    console.log(`\n${declared.length} example(s) intentionally not injected (dashboard and`);
    console.log('account routes that the generated API reference does not document).');
  }

  if (undeclared.length > 0) {
    console.error('\n' + '='.repeat(72));
    console.error(`WARNING: ${undeclared.length} captured example(s) match no endpoint heading.`);
    console.error('Either the docgen tag for the route is missing, or the capture file');
    console.error('maps to the wrong page. Fix the route docs or docFileOverrides.');
    console.error('='.repeat(72));
    for (const line of undeclared) console.error(`  - ${line}`);
  }

  if (unroutedFiles.length > 0) {
    console.error('\n' + '='.repeat(72));
    console.error('ERROR: capture file(s) resolve to no documentation page.');
    console.error('Add an entry to docFileOverrides in scripts/updateDocsWithExamples.ts');
    console.error('that points each file at the page whose headings match its endpoints.');
    console.error('='.repeat(72));
    for (const u of unroutedFiles) {
      console.error(`  - ${u.file} -> ${u.target} (missing), ${u.count} example(s) dropped`);
    }
    process.exit(1);
  }

  console.log('\nDocumentation update complete!');
  console.log('\nNext steps:');
  console.log('1. Review the updated markdown files in docs/md/api/');
  console.log('2. Run: cd docs && pnpm run build');
  console.log('3. Preview: cd docs && pnpm run start');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});

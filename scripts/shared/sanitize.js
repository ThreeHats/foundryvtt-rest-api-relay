/**
 * Makes a captured example safe to commit, and identical from run to run.
 *
 * Two jobs, and the second is the larger one. Redaction removes what must not
 * be published: API keys, tokens, emails, private hostnames. Canonicalization
 * removes what changes for no reason a reader cares about: ids minted by the
 * run, wall-clock instants, ports, counters, map ordering. Without it a
 * capture rewrote most of docs/examples every time, and a real API change was
 * invisible in the noise.
 *
 * Every rule below records why it exists, because the shape of the value alone
 * never says whether it is a real id or a word that looks like one.
 *
 * Run by tests/helpers/captureExample.ts and captureWsExample.ts at save time,
 * then again by scripts/updateDocsWithExamples.ts. It is idempotent: a second
 * pass over an already-sanitized example changes nothing, and
 * tests/unit/drift-guards.test.ts holds it to that.
 */

// JSON keys whose string values are always redacted regardless of format.
// Matched case-insensitively against the raw JSON text; entries may be
// patterns, so "[a-z_]*password" covers currentPassword, newPassword and
// _password, which carry a working credential into an example, and
// "[a-z_]*secret" covers webhookSecret and clientSecret.
// "[a-z_]*password[a-z_]*" also covers passwordSalt and passwordHash. A hash
// and a salt are not credentials, but they are the input of an offline guess.
// The match has no case, thus "[a-z_]*hash" would also take "rehash": the hash
// entries name the word that comes before. A bare "hash" is not in the list,
// because it also names an algorithm ("hash": "SHA-256"). The token entries
// are names, not "[a-z_]*token": Foundry has fields such as "attachToken" that
// hold a plain word.
const SENSITIVE_KEYS = [
  'apiKey', 'api_key', 'token', 'sessionToken', 'connectionToken',
  'handshakeToken', 'refreshToken', 'accessToken', 'csrfToken', 'jwt',
  'resetToken', 'pairingToken', 'authToken', 'bearerToken', 'verificationToken', '[a-z_]*_token',
  '[a-z_]*secret', '[a-z_]*password[a-z_]*', 'authorization', 'cookie', 'setCookie', 'set-cookie',
  'privateKey', 'publicKey', 'nonce', '[a-z_]*license_?key', '[a-z_]*admin_?key',
  'salt', '[a-z_]*_salt', '[a-z_]*(?:key|token|secret)_?hash', 'pairing_?code',
];
const SENSITIVE_KEY = '(?:' + SENSITIVE_KEYS.join('|') + ')';

// A flattened settings key has the form `<module>.<setting>`, thus
// "my-module.apiKey" names a secret exactly as "apiKey" does.
const KEY_NAMESPACE = '(?:[A-Za-z0-9_.-]+\\.)?';

// A value that is a stand-in already. A rule that replaced it again would
// change the example on each pass. "[redacted]" is the stand-in that the relay
// itself writes.
function isPlaceholder(value) {
  return /^((?:Bearer\s+)?your-|YOUR_|user@example\.com$|EXAMPLEID\d{7}$|\[redacted\]$)/.test(value);
}

function escapeRegExp(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function keyPlaceholder(key) {
  return `your-${key.replace(/^_+/, '').replace(/_/g, '-').toLowerCase()}-here`;
}

// The day every canonicalized instant is anchored to.
const CANONICAL_DAY = '2025-01-01';

// Hostnames that may appear in published examples as-is. Anything else is
// rewritten to example.com, so no private relay or Foundry hostname leaks.
const ALLOWED_HOSTS = [
  'localhost', '127.0.0.1', '::1', '0.0.0.0',
  'foundry', 'relay', // docker-compose test network names
  'example.com', 'foundryrestapi.com', 'foundryvtt.com', 'discord.com',
  'github.com', 'githubusercontent.com', 'forgotten-adventures.net',
];

// The address that stands for each captured connection address.
const CANONICAL_ADDRESS = '172.20.0.2';
const CANONICAL_PORT = '54321';

function hostAllowed(host) {
  const bare = host.toLowerCase();
  return ALLOWED_HOSTS.some(allowed =>
    bare === allowed || bare.endsWith('.' + allowed)
  );
}

// Request IDs are minted per call as "<action>_<epoch-ms>_<seq>-<random>", so a
// captured example changes on every run even when nothing about the API did.
// The stand-in keeps that layout rather than collapsing to "<action>_example":
// the field's whole purpose in the docs is to show callers the format they will
// receive, and a placeholder of a different shape documents the wrong thing.
const REQUEST_ID_PATTERN = /^([a-z0-9-]+)_\d{10,}_([0-9a-z]+(?:-[0-9a-f]+)?)$/i;

function normalizeRequestId(value) {
  if (typeof value !== 'string') return value;
  const match = REQUEST_ID_PATTERN.exec(value);
  if (!match) return value;
  const tail = match[2].includes('-') ? '1-0a1b2c3d' : '0a1b2c3d';
  return `${match[1]}_1735689600000_${tail}`;
}

// The relay's published port depends on the machine that captured the examples
// — test-all-versions.sh falls back to 3110 when 3010 is already in use — and it
// appears in every example URL and in all four generated code snippets. Pin it
// so a diff in docs/examples means the API changed, not where it was captured.
// Foundry's own ports (30000/31000) are untouched.
const CANONICAL_RELAY_ORIGIN = 'http://localhost:3010';

function canonicalizeRelayOrigin(str) {
  // Read per call, not at module load: the capture and docs passes import this
  // at different points relative to when the env is populated.
  const capturedOrigin = (process.env.TEST_BASE_URL || '').replace(/\/+$/, '');
  if (!capturedOrigin || capturedOrigin === CANONICAL_RELAY_ORIGIN) return str;
  let out = str.split(capturedOrigin).join(CANONICAL_RELAY_ORIGIN);
  // Also catch scheme-less references (`localhost:3110/entity`) in prose and code.
  const authority = capturedOrigin.replace(/^[a-z]+:\/\//i, '');
  if (authority) out = out.split(authority).join('localhost:3010');
  // The emojicode snippet assigns host and port on separate lines, so the port
  // never appears joined to the host and the replacements above cannot see it.
  // Only rewrite it where it is plainly the port being assigned.
  const capturedPort = (capturedOrigin.match(/:(\d+)$/) || [])[1];
  if (capturedPort && capturedPort !== '3010') {
    out = out.split(`${capturedPort} ➡️ port`).join('3010 ➡️ port');
  }
  return out;
}

// A stand-in of the same length as the code it replaces: a caller reading the
// docs needs the format, and a 7-character placeholder for a 6-character code
// documents the wrong thing.
function exampleCode(length) {
  return 'AB12CD34EF'.slice(0, length);
}

function sanitizeString(str) {
  let out = canonicalizeRelayOrigin(str)
    // Wall-clock instants that survive canonicalizeTimestamps by sitting inside
    // a larger string (a generated label) rather than as a value of their own.
    .replace(/\d{4}-\d{2}-\d{2} \d{2}:\d{2}(:\d{2})?/g, '2025-01-01 00:00')
    // Ids minted as "<action>_<epoch-ms>_<seq>-<hex>" — request ids, prompt ids,
    // chat/roll message ids. Replaced by shape rather than by key, because the
    // same value also lands in endpoint paths and in the generated snippets.
    // The stand-in keeps the real layout so an example still shows the format a
    // caller will actually receive.
    // One rule, not two: a second pass over an already-replaced value would
    // match its head and append a second suffix.
    // The action has a length limit: with no limit, a long run of words and
    // dashes takes time that grows with the square of its length.
    .replace(/\b([a-z][a-z0-9-]{0,63})_\d{10,}_(\d+-[0-9a-f]+|[0-9a-z]+)\b/g,
      (m, action, tail) => `${action}_1735689600000_${tail.includes('-') ? '1-0a1b2c3d' : '0a1b2c3d'}`)
    // Connection/exchange codes are short random strings minted per run. The
    // replacement matches the original length so the field still documents the
    // code format callers have to handle.
    .replace(/"code":\s*"([A-Z0-9]{6,8})"/g, (m, code) => `"code": "${exampleCode(code.length)}"`)
    .replace(/\/(approve|key-request)\/([A-Z0-9]{6,8})\b/g,
      (m, route, code) => `/${route}/${exampleCode(code.length)}`)
    // Measured durations. Alone among these values, a duration cannot be both
    // real and repeatable: it is whatever the machine took. The example shows
    // the shape of the field with a figure that stands for one.
    .replace(/"([A-Za-z0-9_]*(?:elapsedMs|latencyMs|durationMs|tookMs))":\s*\d+/gi, '"$1": 1500')
    // Relay-minted client ids (fvtt_<hex>) alongside the module's foundry-<id>.
    .replace(/\bfvtt_[0-9a-f]{16}\b/gi, 'your-client-id')
    // A truncated key preview still changes every run.
    .replace(/"key":\s*"[0-9a-f]{6,}\.\.\."/gi, '"key": "your-api-key-here..."')
    // A connection's address and ephemeral port. Both are per-run: the port is
    // assigned per connection, and the address belongs to a Docker network whose
    // subnet changes whenever the network is recreated.
    .replace(/"ipAddress":\s*"(?:\d{1,3}\.){3}\d{1,3}:\d{2,5}"/g, '"ipAddress": "172.20.0.2:54321"')
    .replace(/"ipAddress":\s*"([0-9a-fA-F:]+):(\d{2,5})"/g, '"ipAddress": "$1:54321"')
    // UUIDs (session ids and friends) are minted per run, and the same value is
    // pasted into query strings and code snippets — match the shape anywhere.
    .replace(/\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b/gi,
      '00000000-0000-4000-8000-000000000000')
    // Foundry assigns each new user (and drawing) a random colour.
    .replace(/"(color|fillColor|strokeColor|borderColor)":\s*"#[0-9a-f]{6}"/gi, '"$1": "#3f51b5"')
    // Key prefixes are minted per run. The stand-in keeps the real form — eight
    // hex characters — so the field still shows what a caller will see.
    .replace(/"keyPrefix":\s*"[0-9a-f]{8}"/g, '"keyPrefix": "a1b2c3d4"')
    // The suite's own client ids carry the major that captured the example, so
    // whichever version got there first would rewrite the file. A placeholder is
    // also what a reader actually needs here.
    .replace(/qsl-integration-test-v\d+/g, 'your-client-id')
    // Replace exchange codes in "code" fields before the generic hex sweep
    .replace(/"code":\s*"([a-f0-9]{32,})"/gi, '"code": "your-exchange-code-here"')
    // Replace 32+ char hex API keys (covers x-api-key values and Bearer tokens)
    .replace(/[a-f0-9]{32,}/gi, 'your-api-key-here')
    // Replace client IDs
    .replace(/foundry-[a-zA-Z0-9]{16}/g, 'your-client-id')
    // Timestamp query parameters are minted at request time, so they would
    // change every run wherever a URL is shown. Only the query form is matched;
    // instants that are whole JSON values get canonical slots elsewhere, and
    // rewriting those here would collapse them all to one moment.
    // Both spellings appear: curl and emojicode build a query string ("since="),
    // while the other snippets build a params object ("since: '...'").
    .replace(/(\b(?:since|until|before|after|from|to)'?\s*[=:]\s*'?)((?:\d{4}-\d{2}-\d{2})T[\d:.%A-Za-z]*)/gi,
      (match, param, value) => {
        // Instants that are whole JSON values are canonicalized before this
        // runs; rewriting one here would drop the slot that carries its order.
        if (value.startsWith(CANONICAL_DAY)) return match;
        return param + (value.includes('%3A')
          ? `${CANONICAL_DAY}T00%3A00%3A00.000Z`
          : `${CANONICAL_DAY}T00:00:00.000Z`);
      })
    // Replace JWTs (three base64url segments)
    .replace(/eyJ[A-Za-z0-9_-]{4,}\.[A-Za-z0-9_-]{4,}\.[A-Za-z0-9_-]{4,}/g, 'your-jwt-here')
    // Foundry license keys, in the dashed form that the license page shows.
    .replace(/\b[A-Z0-9]{4}(?:-[A-Z0-9]{4}){5}\b/g, 'XXXX-XXXX-XXXX-XXXX-XXXX-XXXX')
    // The same key with no dashes, which the harness also accepts. A letter
    // and a digit are necessary, thus the stand-in does not match again.
    .replace(/\b(?=[A-Z0-9]{0,23}[A-Z])(?=[A-Z0-9]{0,23}\d)[A-Z0-9]{24}\b/g, 'X'.repeat(24))
    // Tokens that carry the name of their issuer. They are not hex, and a
    // module setting or a chat message can hold one under any key.
    .replace(/\bgh[pousr]_[A-Za-z0-9]{36,}\b/g, 'your-github-token-here')
    .replace(/\bgithub_pat_[A-Za-z0-9_]{22,}\b/g, 'your-github-token-here')
    .replace(/\b(?:AKIA|ASIA)[0-9A-Z]{16}\b/g, 'your-aws-access-key-id-here')
    .replace(/\bxox[abeprs]-[A-Za-z0-9-]{10,}/g, 'your-slack-token-here')
    // The tail must hold a digit: a CSS class such as "sk-circle-fade-item"
    // has the same start.
    .replace(/\bsk-(?=[A-Za-z0-9_-]*\d)[A-Za-z0-9_-]{20,}/g, 'your-secret-key-here')
    // The user name in a home directory path. Foundry reports absolute paths
    // of its data folder in some answers.
    .replace(/\b([A-Za-z]:(?:\\{1,2}|\/)Users(?:\\{1,2}|\/))(?!user(?:[\\\/"']|$))[^\\\/"'\n]+/g, '$1user')
    .replace(/(?<![A-Za-z0-9_.-])\/(home|Users)\/(?!user(?:[\/"'\\\s]|$))[^\/\s"'\\]+(?=[\/"'\\\s]|$)/g, '/$1/user');

  // URLs come before the email rule: "user:password@host" has the shape of an
  // email address, and the rule must see the real host to judge it.
  out = sanitizeUrls(out);

  out = out
    // Email addresses, with any top-level domain. The local part must end in a
    // letter, a digit or "_": a roll formula such as "1d20+@abilities.dex.mod"
    // has an operator before the "@", thus it stays as it is. The domain must
    // not end in a file extension: asset paths such as "hero@2x.webp" and
    // "foo@bar.png" stay as they are. Each part of the domain has a length
    // limit (63 for a label, 9 labels): with no limit, a long run of text after
    // an "@" takes time that grows with the square of its length. The local
    // part has no limit, because a limit lets a longer one through unchanged.
    // It can start only where its run of characters starts, thus the rule
    // reads each run one time.
    .replace(/(?<![A-Za-z0-9._%+-])[A-Za-z0-9._%+-]*[A-Za-z0-9_]@(?![A-Za-z0-9.-]{0,253}\.(?:png|webp|jpe?g|svg|gif|webm|mp4|ogg|mp3|json|js)(?![A-Za-z0-9-]|\.[A-Za-z0-9]))[A-Za-z0-9-]{1,63}(?:\.[A-Za-z0-9-]{1,63}){0,8}\.[A-Za-z]{2,}\b/g,
      'user@example.com');

  // Redact values of sensitive JSON keys (handles non-hex tokens, e.g. RSA
  // encrypted blobs and PEM bodies). Placeholders inserted above are left
  // alone so this stays idempotent.
  const keyPattern = new RegExp(
    '"(' + KEY_NAMESPACE + ')(' + SENSITIVE_KEY + ')":\\s*"((?:[^"\\\\]|\\\\.)*)"', 'gi'
  );
  out = out.replace(keyPattern, (match, namespace, key, value) => {
    if (isPlaceholder(value)) return match;
    return `"${namespace}${key}": "${keyPlaceholder(key)}"`;
  });

  // JSON inside a string value: a module can store a settings object as text.
  // Each quote of the inner document has a backslash before it, thus the rule
  // above does not see the key.
  const nestedKeyPattern = new RegExp(
    '(\\\\"' + KEY_NAMESPACE + ')(' + SENSITIVE_KEY + ')(\\\\":\\s*\\\\")([^"\\\\]*)(?=\\\\")', 'gi'
  );
  out = out.replace(nestedKeyPattern, (match, head, key, mid, value) =>
    isPlaceholder(value) ? match : `${head}${key}${mid}${keyPlaceholder(key)}`);

  // The object form of a code sample: `token: 'abc'` and `'token': 'abc'`. The
  // rule for JSON needs double quotes on the key and on the value. A key in
  // quotes can have a prefix that ends in "-", "_" or ".", thus a header name
  // such as 'X-Admin-Token' is also read, and 'attachToken' is not. The prefix
  // has a length limit: with no limit, a long run of letters after a quote
  // takes time that grows with the square of its length.
  const codeKeyPattern = new RegExp(
    '(?:(?<![A-Za-z0-9_$.\'"-])(' + SENSITIVE_KEY + ')|(\'|")((?:[A-Za-z0-9_.-]{0,63}[._-])?' + SENSITIVE_KEY + ')\\2)'
    + '(\\s*:\\s*)(\'|")((?:(?!\\5)[^\\\\\\n])*)\\5', 'gi'
  );
  out = out.replace(codeKeyPattern, (match, bareKey, keyQuote, quotedKey, colon, valueQuote, value) => {
    if (keyQuote === '"' && valueQuote === '"') return match; // the JSON rule owns this form
    if (isPlaceholder(value)) return match;
    const key = bareKey || quotedKey;
    const shownKey = bareKey || `${keyQuote}${quotedKey}${keyQuote}`;
    return `${shownKey}${colon}${valueQuote}${keyPlaceholder(key)}${valueQuote}`;
  });

  // An address under a key that names one. The key is necessary: with no key,
  // a version such as "12.4.59.1" has the same shape. The match has case, thus
  // "clientIp" is such a key and "tooltip" is not.
  out = out.replace(
    /"((?:[A-Za-z0-9_.-]+\.)?(?:ip|IP|[A-Za-z_]*(?:_ip|Ip|IP)|[iI][pP]_?[aA]ddress|[A-Za-z_]*[aA]ddr(?:ess)?))":\s*"((?:\d{1,3}\.){3}\d{1,3})(:\d{2,5})?"/g,
    (match, key, address, port) => {
      if (hostAllowed(address) || address === CANONICAL_ADDRESS) return match;
      return `"${key}": "${CANONICAL_ADDRESS}${port ? ':' + CANONICAL_PORT : ''}"`;
    });

  // A value that is only a host and a port, with no scheme. A name with dots,
  // a colon and a number is not always one: "core.time:12" has the same shape.
  // Thus a name counts as a host only when its last label is a known domain,
  // or when its key names a host. An address of four numbers always counts.
  out = out.replace(
    /(?<=(?:"([^"\\]{0,64})"\s*:|[\[,])\s*)"((?:[A-Za-z0-9-]+\.)+([A-Za-z]{2,})|(?:\d{1,3}\.){3}\d{1,3}):(\d{2,5})"/g,
    (match, key, host, lastLabel, port) => {
      if (hostAllowed(host) || host === CANONICAL_ADDRESS) return match;
      if (lastLabel && !HOST_LAST_LABELS.has(lastLabel.toLowerCase()) && !HOST_KEY.test(key || '')) return match;
      return `"example.com:${port}"`;
    });

  // The emojicode snippet measures Content-Length before redaction runs, so
  // recompute it from the body the example actually shows.
  out = out.replace(
    /(Content-Length: )\d+((?:(?:\\u274c|❌)r(?:\\u274c|❌)n){2})([\s\S]*?)(?=\\ud83d\\udd24|🔤)/g,
    (_m, head, crlf, body) => `${head}${utf8Len(body)}${crlf}${body}`);

  return out;
}

// The last label of a name that is a host when it has no scheme and no key
// that says so: the common public domains, and the names that a private
// network uses.
const HOST_LAST_LABELS = new Set([
  'com', 'net', 'org', 'edu', 'gov', 'mil', 'int', 'info', 'biz', 'name', 'pro',
  'io', 'dev', 'app', 'gg', 'tv', 'me', 'co', 'ai', 'cc', 'xyz', 'online', 'site', 'tech', 'cloud', 'games', 'world',
  'us', 'uk', 'ca', 'au', 'nz', 'de', 'fr', 'nl', 'be', 'es', 'it', 'pt', 'se', 'no', 'dk', 'fi', 'pl', 'cz',
  'ch', 'at', 'ie', 'eu', 'ru', 'ua', 'jp', 'cn', 'kr', 'in', 'br', 'mx', 'ar', 'za',
  'local', 'localdomain', 'lan', 'home', 'internal', 'intranet', 'corp', 'private', 'test', 'arpa', 'onion',
]);

// A key that names a host, such as "host", "serverUrl" and "relay_host".
const HOST_KEY = /(?:host|url|uri|server|addr|endpoint|origin|peer|proxy|domain|relay|broker|upstream)/i;

// Query parameters whose value is a credential, on any host. A fragment can
// hold the same parameters: an OAuth answer puts "#access_token=" there.
const SECRET_QUERY_PARAM =
  /([?&#](?:[A-Za-z0-9_.-]*(?:token|secret|password|passwd|signature)|sig|api[_-]?key|access[_-]?key)=)([^&\s"'`\\#<>)]+)/gi;

/**
 * Removes what a URL can hold that must not be published.
 *
 * - The user name and password part, for each host and each scheme
 *   ("redis://default:pw@host"). A password can hold "/". Then the text after
 *   the ":" must not start with a port and a "/", unless a host and a port
 *   follow the "@": "host:8443/pkg@1.2.3" is a host, a port and a path.
 * - The host, when it is not on the allow list. The scheme, the port and the
 *   path stay. The query goes: a private service puts its token there.
 * - The id and token of a Discord webhook, with or without an API version in
 *   the path. discord.com is an allowed host, and the two path segments are
 *   the full credential. A real id is a number, thus the suite's own
 *   "webhooks/test/test" stays.
 * - The value of a query parameter that names a credential, on an allowed
 *   host also. This rule reads the full text, thus it also covers the query
 *   string of a code sample.
 */
function sanitizeUrls(str) {
  return str
    .replace(/(discord(?:app)?\.com\/api\/(?:v\d{1,3}\/)?webhooks\/)(?!0{18}\/)\d{5,}\/[^\/\s"'`\\?#<>)]+/gi,
      '$1000000000000000000/your-webhook-token-here')
    .replace(/\b([a-z][a-z0-9+.-]{0,31}):\/\/(?:[^\s"'`\/@\\?#<>]*@|[^\s"'`\/@\\?#<>:\[\]]{0,128}:(?:(?!\d{1,5}[\/?#])[^\s"'`@\\?#<>]{0,256}?@|[^\s"'`@\\?#<>]{0,256}?@(?=[A-Za-z0-9.-]+:\d+(?:[\s"'`\\\/?#<>]|$))))?([A-Za-z0-9.-]+|\[[0-9a-fA-F:]+\])(:\d+)?([^\s"'`\\?#<>]*)(\?[^\s"'`\\#<>)]*)?/gi,
      (match, scheme, host, port, path, query) => {
        if (hostAllowed(host.replace(/^\[|\]$/g, ''))) {
          return `${scheme}://${host}${port || ''}${path}${query || ''}`;
        }
        return `${scheme}://example.com${port || ''}${path}`;
      })
    .replace(SECRET_QUERY_PARAM, (match, head, value) => {
      if (isPlaceholder(value)) return match;
      const name = head.slice(1, -1).toLowerCase().replace(/_/g, '-');
      return `${head}your-${name}-here`;
    });
}

// Body length as sent: decode \uXXXX escapes so multi-byte chars count as UTF-8.
function utf8Len(body) {
  const decoded = body.replace(/\\u([0-9a-fA-F]{4})/g,
    (_m, hex) => String.fromCharCode(parseInt(hex, 16)));
  return Buffer.byteLength(decoded, 'utf8');
}

function sanitizeObject(obj) {
  if (obj === null || obj === undefined) return obj;
  if (typeof obj === 'string') return sanitizeString(obj);
  if (typeof obj !== 'object') return obj;

  const str = JSON.stringify(obj);
  return JSON.parse(sanitizeString(str));
}

// Binary responses (a rendered sheet or scene image) are stored as raw strings.
// They are hundreds of kilobytes, never render the same way twice, and the docs
// pipeline pastes response.data straight into markdown — so a screenshot was
// being dumped into the page as text. Keep the shape, drop the bytes.
// The payload arrives already decoded as UTF-8, so the magic bytes are gone —
// PNG's leading 0x89 reads back as U+FFFD. Match the signature that survives,
// and fall back to the giveaway that a string is mis-decoded binary at all: a
// dense run of replacement characters, which real text never has.
const BINARY_SIGNATURE = /^.?(PNG\r\n\x1a\n|GIF8|JFIF|WEBP)/;
const DATA_URI = /^data:([\w.+-]+\/[\w.+-]+);base64,/;

function looksBinary(str) {
  if (str.length < 512) return false;
  if (BINARY_SIGNATURE.test(str)) return true;
  const replacements = (str.slice(0, 2048).match(/�/g) || []).length;
  return replacements > 16;
}

function elideBinary(value) {
  if (typeof value !== 'string') return value;
  const uri = DATA_URI.exec(value);
  if (uri && value.length > 256) return `data:${uri[1]};base64,<omitted>`;
  // No byte count in the placeholder: the rendered size shifts run to run too.
  if (looksBinary(value)) return '<binary image data omitted>';
  return value;
}

// A Foundry document id: exactly 16 chars of [A-Za-z0-9].
const FOUNDRY_ID = /^[A-Za-z0-9]{16}$/;

/**
 * Whether a 16-character string looks like a *generated* id rather than a word.
 *
 * Used where there is no key to go on (array elements). Foundry mints ids from
 * a 62-character alphabet, so one virtually always carries digits and both
 * cases; an identifier-like word such as "conditionsGained" carries no digits.
 * Under a key that names an id this test isn't applied — the key is the better
 * evidence, and a rare digitless id is still caught there.
 */
// Arrays whose elements are bare document ids. Named explicitly rather than
// guessed at: two attempts to tell an id from a field name by its shape both
// misfired — requiring a digit dropped the one id in sixteen that has none, and
// counting case changes swallowed "saveThrowSuccess". The set of keys that hold
// id lists is small and knowable, so it is listed.
// `whisper` (a chat message's recipients) and `pageIds` (a reorder request's
// pages) hold ids that today are canonical only because the same id also sits
// under a recognised key elsewhere in the example. A whisper to a user the
// payload does not otherwise name, or a request captured without its response,
// would carry a raw id straight through.
const ID_LIST_KEY =
  /^(cleared|users|usersCreated|usersUpdated|exploredBy|combatants|targets|members|owners|ids|whisper|pageIds)$/;

/**
 * Whether an object is a permission map — keyed by document id (plus "default")
 * with permission levels as values. Those keys are ids and need canonicalizing;
 * an ordinary object whose field happens to be sixteen characters does not.
 */
function isPermissionMap(node) {
  const entries = Object.entries(node);
  if (entries.length === 0) return false;
  return entries.every(([key, value]) =>
    (key === 'default' || FOUNDRY_ID.test(key))
    && Number.isInteger(value) && value >= 0 && value <= 3);
}
// Keys whose values are ids: `_id`, `uuid`, the `<thing>Id`/`<thing>Uuid`
// families (tokenUuid, sceneId, ...), and the bare document-reference names
// Foundry uses in speaker and relation fields, where the value is an id but the
// key gives no hint of it.
// The optional leading namespace covers a flattened settings key. The settings
// export is keyed `<module>.<setting>`, so "midi-qol.instanceId" names an id
// exactly as "instanceId" does.
//
// `container` and `lastModifiedBy` join the bare names because both were caught
// only by accident: the id under them was replaced because the same id also sat
// under a recognised key in the same example. Neither has that guarantee. An
// item imported from a pack keeps the pack container's id, which is nowhere
// else in the payload — `"container": "6OYR11aJX2dEVtOj"` reached the committed
// examples raw — and `_stats.lastModifiedBy` names a user a document-only
// response never lists. `flags.dnd5e.advancementOrigin` is a uuid in all but
// name (`<itemId>.<advancementId>`), and its second half named an advancement
// that is written into no `_id` field. A value is rewritten only when it has
// the exact shape of an id, thus an ordinary word under any of these keys is
// left alone.
const ID_KEY = new RegExp(
  '^([A-Za-z0-9_.-]+\\.)?' +
  '(_id|uuid|id|[a-z][A-Za-z0-9]*(Id|Uuid)' +
  '|scene|actor|token|user|author|combat|combatant|item|journal|macro|playlist|folder|parent' +
  '|container|lastModifiedBy|advancementOrigin' +
  ')$'
);

// A module can mint ids of its own: a short lowercase-hex string, made when the
// world is created. A calendar carries one per month, weekday and season. They
// are as per-run as a Foundry id, but the 16-character shape does not describe
// them, so they get their own rule. Read only from a key that names an id.
// Never from free text, where a hex-looking word would come with them.
const SHORT_HEX_ID = /^[0-9a-f]{6,10}$/;
const SHORT_HEX_ALIAS_LENGTH = 8;

// The placeholders this file writes. updateDocsWithExamples runs the sanitizer
// a second time over files that already carry them. They are not ids to
// renumber: recognising them is what keeps that second pass a no-op. A new id
// in such a file numbers on after the highest placeholder in it, thus it cannot
// collide with one.
const ID_PLACEHOLDER = /^EXAMPLEID(\d{7})$/;
const SHORT_ID_PLACEHOLDER = /^e(\d{7})$/;

/**
 * Replace ids minted by the run with stable placeholders.
 *
 * Documents created during a test get a fresh id every time, and each one
 * reaches the endpoint path, the URL, the body and all five generated code
 * snippets — so a handful of new walls rewrote most of docs/examples on every
 * capture, burying real changes.
 *
 * Ids are collected from key context first (`_id`, `uuid`, `sceneId`, ...) and
 * only those exact strings are substituted, so prose and payload values that
 * merely look id-shaped are left alone. Numbering follows first appearance, so
 * the same input always yields the same output, and cross-references within an
 * example stay pointing at each other.
 */
function canonicalizeDocumentIds(example) {
  const ids = [];
  const seen = new Set();
  const shortCandidates = [];
  const shortSeen = new Set();
  let idBase = 0;
  const add = (part) => {
    const already = ID_PLACEHOLDER.exec(part);
    if (already) {
      idBase = Math.max(idBase, Number(already[1]));
      return;
    }
    if (FOUNDRY_ID.test(part) && !seen.has(part)) {
      seen.add(part);
      ids.push(part);
    }
  };
  // Collected, not classified. The count below tells a placeholder from a real
  // id, and the walk must end first.
  const addShort = (value) => {
    if (typeof value !== 'string') return;
    if (SHORT_HEX_ID.test(value) && !shortSeen.has(value)) {
      shortSeen.add(value);
      shortCandidates.push(value);
    }
  };
  const note = (value) => {
    if (typeof value !== 'string') return;
    // A uuid is dot-separated (`Scene.abc.Token.def`); a bare id is one segment.
    for (const part of value.split('.')) add(part);
  };
  // An id can reach the file without ever being a value under an id key: it may
  // sit in a path segment (`/tables/<id>/roll`) or a query argument
  // (`?uuid=Actor.<id>`), and the generated snippets embed the full URL even
  // though request.url is stored without its query string. Match those three
  // shapes specifically rather than every 16-character run, so identifiers in
  // the surrounding example code aren't mistaken for ids.
  const ID_IN_TEXT = [
    /\b[A-Z][A-Za-z]*\.([A-Za-z0-9]{16})\b/g,        // Actor.<id>, Scene.<id>.Token.<id>
    /[?&][A-Za-z0-9_]+=([A-Za-z0-9]{16})\b/g,        // ?wallId=<id>
    /\/([A-Za-z0-9]{16})(?=[/?'"\s]|$)/g,            // /tables/<id>/roll
    // An id written into a script the example echoes back, as an argument or an
    // assignment: game.users.get("<id>"). Only the escaped quotes count, so the
    // rule can fire inside an embedded string alone. A plain `"` belongs to the
    // JSON itself. Matching those renamed every 16-character field name in the
    // file ("compendiumSource", "useConditionText").
    /[(,=]\s*\\"([A-Za-z0-9]{16})\\"\s*[),;]/g,      // get(\"<id>\"), = \"<id>\";
  ];
  const noteText = (value) => {
    if (typeof value !== 'string') return;
    for (const pattern of ID_IN_TEXT) {
      pattern.lastIndex = 0;
      let m;
      while ((m = pattern.exec(value)) !== null) add(m[1]);
    }
  };
  const walk = (node) => {
    if (Array.isArray(node)) {
      for (const item of node) {
        if (typeof item !== 'string') walk(item);
      }
      return;
    }
    if (!node || typeof node !== 'object') return;
    for (const [key, value] of Object.entries(node)) {
      if (ID_KEY.test(key)) {
        note(value);
        addShort(value);
      }
      // Ownership and permission maps are keyed BY document id
      // (`{"<userId>": 3}`), so the id is the key rather than the value.
      // A list of bare ids has no key per element, so the array's own name is
      // what identifies it.
      if (ID_LIST_KEY.test(key) && Array.isArray(value)) {
        for (const item of value) if (typeof item === 'string') add(item);
      }
      // Permission maps are keyed by id; an ordinary object whose field happens
      // to be sixteen characters is not.
      if (value && typeof value === 'object' && !Array.isArray(value) && isPermissionMap(value)) {
        for (const k of Object.keys(value)) if (k !== 'default') add(k);
      }
      walk(value);
    }
  };
  walk(example);
  // One pass over the serialized example catches ids wherever they appear —
  // endpoint, url, and the code snippets that embed the full request.
  noteText(JSON.stringify(example));

  // Tell a placeholder this file wrote from a real id of the same shape.
  //
  // A short id is lowercase hex. A stand-in that keeps that shape is hex too,
  // thus a real id can match it. One did: a calendar minted "e1948927". The
  // pass read it as its own placeholder, left it raw, and numbered every other
  // short id from 1948928. The next run minted a different number, thus all 27
  // calendar ids moved.
  //
  // The number in a placeholder is its position. It can never be more than the
  // count of short ids in the example. A higher number is a real id.
  const shortIds = [];
  let shortBase = 0;
  for (const value of shortCandidates) {
    const already = SHORT_ID_PLACEHOLDER.exec(value);
    if (already && Number(already[1]) <= shortCandidates.length) {
      shortBase = Math.max(shortBase, Number(already[1]));
    } else {
      shortIds.push(value);
    }
  }
  if (ids.length === 0 && shortIds.length === 0) return example;

  let text = JSON.stringify(example);
  ids.forEach((id, i) => {
    // Placeholders keep the 16-char shape so they stay valid-looking ids.
    const alias = `EXAMPLEID${String(idBase + i + 1).padStart(7, '0')}`;
    text = text.split(id).join(alias);
  });
  shortIds.forEach((id, i) => {
    // Eight hex characters, still hex: the field keeps the format it carries.
    // Not the length of the id it replaces. The generator drops leading zeros,
    // thus the length is a per-run coin flip of its own.
    // Bounded by non-alphanumerics: a short id can sit inside a longer run of
    // hex, and a plain replace would cut one out of the middle of it.
    const alias = 'e' + String(shortBase + i + 1).padStart(SHORT_HEX_ALIAS_LENGTH - 1, '0');
    text = text.replace(
      new RegExp('(?<![A-Za-z0-9])' + id + '(?![A-Za-z0-9])', 'g'), alias);
  });
  return JSON.parse(text);
}

// A fixed instant to anchor canonical timestamps: 2025-01-01T00:00:00Z.
const TIMESTAMP_BASE = 1735689600000;
const ISO_INSTANT = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z?$/;
// Field names that mean "an instant", used to read a ten-digit number as
// seconds-since-epoch rather than as some other quantity.
const TEMPORAL_KEY = /(^|[a-z.])([Tt]ime|At|Since|Seen|Activity|stamp)$/;

// Direction of a list, from the first adjacent pair that differs. All-equal
// runs default to descending — these collections come back newest-first.
function runsDescending(seq) {
  for (let i = 1; i < seq.length; i++) {
    if (seq[i] < seq[i - 1]) return true;
    if (seq[i] > seq[i - 1]) return false;
  }
  return true;
}

/**
 * Rewrite matching fields by their position in the containing array (rank
 * among values would move with jitter and prior traffic). Direction is read
 * from the original values, so a newest-first list stays newest-first.
 * A rewritten value is not revisited — it may still match isTarget.
 *
 * render(raw, key, steps) handles fields inside array elements; scalarRender
 * handles everything else, with the enclosing array index as steps.
 */
function positionalRewrite(root, isTarget, render, scalarRender, orderKey) {
  const walk = (node, slot) => {
    if (Array.isArray(node)) {
      const fields = new Map();
      for (const item of node) {
        if (item && typeof item === 'object' && !Array.isArray(item)) {
          for (const [k, v] of Object.entries(item)) {
            if (isTarget(k, v)) {
              if (!fields.has(k)) fields.set(k, []);
              fields.get(k).push(orderKey ? orderKey(v) : v);
            }
          }
        }
      }
      const descending = new Map();
      for (const [k, seq] of fields) descending.set(k, runsDescending(seq));
      return node.map((item, i) => {
        if (item && typeof item === 'object' && !Array.isArray(item)) {
          for (const [k, v] of Object.entries(item)) {
            if (isTarget(k, v)) {
              const steps = descending.get(k) ? (node.length - 1 - i) : i;
              item[k] = render(v, k, steps);
            } else {
              item[k] = walk(v, i);
            }
          }
          return item;
        }
        return walk(item, i);
      });
    }
    if (!node || typeof node !== 'object') return node;
    for (const [key, value] of Object.entries(node)) {
      if (isTarget(key, value)) node[key] = scalarRender(value, key, slot);
      else node[key] = walk(value, slot);
    }
    return node;
  };
  return walk(root, 0);
}

function canonicalizeTimestamps(example) {
  const fieldOffset = (field) => {
    let hash = 0;
    for (let i = 0; i < field.length; i++) hash = (hash * 31 + field.charCodeAt(i)) >>> 0;
    return (hash % 60) * 1000;
  };
  const asMillis = (v) => typeof v === 'number'
    ? (v < 1e11 ? v * 1000 : v)
    : Date.parse(v);
  const isInstant = (key, value) => {
    if (typeof value === 'number' && Number.isInteger(value)) {
      if (value >= 1e12 && value < 1e14) return true;
      return value >= 1e9 && value < 1e11 && TEMPORAL_KEY.test(key);
    }
    return typeof value === 'string' && ISO_INSTANT.test(value);
  };
  const render = (raw, key, steps) => {
    const at = TIMESTAMP_BASE + steps * 60000 + fieldOffset(key);
    return typeof raw === 'number'
      ? (raw < 1e11 ? Math.floor(at / 1000) : at)
      : new Date(at).toISOString().replace('.000', '');
  };
  return positionalRewrite(example, isInstant, render, render, asMillis);
}

// Database row ids: opaque, only distinctness and order carry meaning.
const ROW_ID_KEY = /^(id|keyId|webhookId|ruleId|userId)$/;

function canonicalizeRowIds(example) {
  const isRowId = (k, v) => ROW_ID_KEY.test(k) && Number.isInteger(v);
  return positionalRewrite(example, isRowId,
    (_raw, _key, steps) => 1000 + steps,
    () => 1000);
}

// Counters of the account's own API traffic.
const USAGE_COUNT_KEY = /^(requestsToday|requestsThisMonth)$/;

/** An object whose every value is a count. */
function isCountMap(node) {
  if (!node || typeof node !== 'object' || Array.isArray(node)) return false;
  const values = Object.values(node);
  return values.length > 0 && values.every(v => Number.isInteger(v) && v >= 0);
}

/**
 * Pin counters that measure the suite rather than the endpoint.
 *
 * `requestsToday` and `requestsThisMonth` count billable calls, and the
 * regenerate-key response counts what it removed. Neither says anything about
 * the endpoint: both read whatever the run did before the call. They are zero
 * today only because the auth suite reaches them early; one reordered suite or
 * one retry turns them into churn.
 *
 * Zero, not an illustrative figure: it is a legal value for each field and it
 * is what a fresh account truly reports, so the example stays true.
 *
 * The delete counts are read under `deleted` alone, where every value is such a
 * count. `sessions` and `webhooks` name real collections elsewhere, thus a rule
 * on those names would rewrite them. `deleted` also carries a plain `true` in
 * other examples, which is not a count map and is left alone.
 */
function canonicalizeUsageCounters(node) {
  if (Array.isArray(node)) {
    node.forEach(canonicalizeUsageCounters);
    return node;
  }
  if (!node || typeof node !== 'object') return node;
  for (const [key, value] of Object.entries(node)) {
    if (USAGE_COUNT_KEY.test(key) && Number.isInteger(value)) node[key] = 0;
    else if (key === 'deleted' && isCountMap(value)) {
      for (const k of Object.keys(value)) value[k] = 0;
    } else canonicalizeUsageCounters(value);
  }
  return node;
}

// Epoch milliseconds written into a generated code snippet.
const CODE_EPOCH_MS = /(?<![0-9.])1\d{12}(?![0-9.])/g;

/**
 * Anchor instants inside a code snippet.
 *
 * The snippets are built from the raw request config, so a timestamp in a
 * request body reaches them before canonicalizeTimestamps rewrites the JSON:
 * the /create example showed the compendium's own build time while the body
 * beside it showed the anchor.
 *
 * Applied to code snippets alone. The same pattern over a serialized payload
 * would flatten every canonical slot the timestamp pass had assigned. The
 * shape is its own bound — a 13-digit number that starts with 1 is an instant
 * between 2001 and 2033 — and the anchor matches it, thus a second pass is a
 * no-op.
 */
function anchorCodeInstants(code) {
  return code.replace(CODE_EPOCH_MS, String(TIMESTAMP_BASE));
}

function elideBinaryDeep(node) {
  if (typeof node === 'string') return elideBinary(node);
  if (Array.isArray(node)) return node.map(elideBinaryDeep);
  if (node && typeof node === 'object') {
    for (const [key, value] of Object.entries(node)) node[key] = elideBinaryDeep(value);
  }
  return node;
}

// The calendar-configuration setting of a calendar module, flattened as
// `<module>.calendar-configuration` in the settings export.
const CALENDAR_CONFIG_KEY = /(^|\.)calendar-configuration$/;
const CANONICAL_YEAR = Number(CANONICAL_DAY.slice(0, 4));

/**
 * Anchor a calendar's current date to CANONICAL_DAY.
 *
 * A calendar module seeds a new world from the host clock, so the exported
 * date moved with the real date: two runs either side of midnight UTC wrote a
 * different day. Month and day are zero-indexed (month 7 is August), thus 0/0
 * is the first of January. `seconds` counts world time, which the suite
 * advances by the same amount every run, so it stays as captured.
 *
 * Read only under the calendar-configuration key. `year` and `day` are common
 * field names, and a rule that matched them anywhere would rewrite real game
 * data — a moon's first new moon, a season's start.
 */
function anchorCalendarDate(calendar) {
  if (!calendar || typeof calendar !== 'object') return;
  const date = calendar.currentDate;
  if (date && typeof date === 'object' && Number.isInteger(date.year)) {
    date.year = CANONICAL_YEAR;
    if (Number.isInteger(date.month)) date.month = 0;
    if (Number.isInteger(date.day)) date.day = 0;
  }
  // The year block carries the current year again, thus it drifts with it.
  const year = calendar.year;
  if (year && typeof year === 'object' && Number.isInteger(year.numericRepresentation)) {
    year.numericRepresentation = CANONICAL_YEAR;
  }
}

function canonicalizeCalendarDates(node) {
  if (Array.isArray(node)) {
    node.forEach(canonicalizeCalendarDates);
    return node;
  }
  if (!node || typeof node !== 'object') return node;
  for (const [key, value] of Object.entries(node)) {
    if (CALENDAR_CONFIG_KEY.test(key)) {
      for (const calendar of Array.isArray(value) ? value : [value]) anchorCalendarDate(calendar);
    }
    canonicalizeCalendarDates(value);
  }
  return node;
}

// Module bookkeeping that the captured call did not write.
//
// midi-qol records bonus-action use in `flags["midi-qol"].actions`. It writes
// the field after a rest, and the write lands after /dnd5e/short-rest answers.
// The actor clone in the next result therefore carried the field in one run
// but not in the next.
//
// The field tells a reader nothing about the endpoint, and neither outcome is
// more true than the other. The rule thus removes it, and removes the
// namespace when nothing remains. Both runs then end with an empty `flags`.
//
// The list names a namespace and a field. Other midi flags are real document
// data and stay.
const TRANSIENT_FLAGS = { 'midi-qol': ['actions'] };

function dropTransientFlags(node) {
  if (Array.isArray(node)) {
    node.forEach(dropTransientFlags);
    return node;
  }
  if (!node || typeof node !== 'object') return node;
  for (const [key, value] of Object.entries(node)) {
    if (key === 'flags' && value && typeof value === 'object' && !Array.isArray(value)) {
      for (const [namespace, fields] of Object.entries(TRANSIENT_FLAGS)) {
        const bag = value[namespace];
        if (!bag || typeof bag !== 'object' || Array.isArray(bag)) continue;
        for (const field of fields) delete bag[field];
        if (Object.keys(bag).length === 0) delete value[namespace];
      }
    }
    dropTransientFlags(value);
  }
  return node;
}

// A key in a settings map: a namespace, a dot, then the setting name.
const SETTINGS_KEY = /^[A-Za-z0-9_-]+\.[A-Za-z0-9_.-]+$/;

/**
 * Order a settings map by key.
 *
 * The world and client settings come back in the order the run first wrote each
 * one. Two runs with identical settings thus serialized the same entries in a
 * different order. Namespaced keys (`core.time`, `midi-qol.ConfigSettings`) tell
 * a settings map apart from an ordinary object. Field order in an ordinary
 * object stays as it is, because there it carries meaning for a reader.
 *
 * This runs before the ids are canonicalized, not with the other ordering pass.
 * The map holds ids of its own, and those are numbered by first appearance, so
 * the order must settle before anything counts through it.
 */
function sortSettingsMaps(node) {
  if (Array.isArray(node)) return node.map(sortSettingsMaps);
  if (!node || typeof node !== 'object') return node;
  for (const [key, value] of Object.entries(node)) node[key] = sortSettingsMaps(value);
  const keys = Object.keys(node);
  if (keys.length > 1 && keys.every(k => SETTINGS_KEY.test(k))) {
    const ordered = {};
    for (const k of keys.sort()) ordered[k] = node[k];
    return ordered;
  }
  return node;
}

/**
 * Order collections whose order carries no meaning.
 *
 * /clients returns one entry per connected Foundry, and with three majors up at
 * once the order varies between runs — so the captured example changed for no
 * reason a reader would care about. Sorted by serialized value, which is stable
 * without depending on a field that sanitization may have replaced.
 */
function sortUnorderedCollections(node) {
  if (Array.isArray(node)) return node.map(sortUnorderedCollections);
  if (!node || typeof node !== 'object') return node;
  for (const [key, value] of Object.entries(node)) {
    node[key] = sortUnorderedCollections(value);
    if (key === 'clients' && Array.isArray(node[key])) {
      // By clientId, which is stable at this point, rather than by serialized
      // value: this runs before the positional canonicalization, so ordering on
      // values that are about to be replaced would leave the slots encoding the
      // raw order while the list showed the sorted one.
      node[key] = [...node[key]].sort((a, b) =>
        String(a?.clientId ?? JSON.stringify(a)).localeCompare(String(b?.clientId ?? JSON.stringify(b))));
    }
  }
  // An ownership map is keyed by document id plus "default", and Foundry hands
  // those back in no particular order — so two runs with identical permissions
  // serialized the same entries in a different order. Ordering the keys is a
  // presentation choice with no effect on what the example says; field order in
  // ordinary objects is left alone, since there it carries meaning for a reader.
  const keys = Object.keys(node);
  const isOwnershipMap = keys.length > 1
    && keys.every(k => /^EXAMPLEID\d{7}$/.test(k) || k === 'default')
    && keys.some(k => k === 'default' || /^EXAMPLEID/.test(k));
  if (isOwnershipMap) {
    const ordered = {};
    for (const k of keys.sort()) ordered[k] = node[k];
    return ordered;
  }
  return node;
}

function sanitizeExampleForDocs(example) {
  // Deep clone to avoid mutating original. Binary is dropped first so the id
  // sweep and the redaction passes never walk hundreds of KB of pixels.
  // Ordering comes before the positional passes, so the slot a value gets
  // reflects the order the example will actually show.
  const sanitized = canonicalizeUsageCounters(canonicalizeRowIds(canonicalizeTimestamps(
    sortUnorderedCollections(canonicalizeDocumentIds(sortSettingsMaps(canonicalizeCalendarDates(
      dropTransientFlags(elideBinaryDeep(JSON.parse(JSON.stringify(example)))))))))));

  // The endpoint label carries the same path as the URL, so a secret in a path
  // segment (a reset token) would survive here even though the URL is cleaned.
  if (typeof sanitized.endpoint === 'string') {
    sanitized.endpoint = sanitizeString(sanitized.endpoint);
  }

  if (sanitized.request?.url) {
    sanitized.request.url = sanitizeString(sanitized.request.url);
  }

  if (sanitized.request?.headers) {
    // A header keeps its value only when it is on a short list. A custom
    // header such as X-Admin-Token has no shape that a rule can read.
    for (const key of Object.keys(sanitized.request.headers)) {
      const name = key.toLowerCase();
      const value = sanitized.request.headers[key];
      if (['x-api-key', 'authorization', 'cookie'].includes(name)) {
        sanitized.request.headers[key] = 'your-api-key-here';
      } else if (['content-type', 'accept'].includes(name)) {
        sanitized.request.headers[key] = sanitizeString(value);
      } else if (!(typeof value === 'string' && isPlaceholder(value))) {
        sanitized.request.headers[key] = `your-${name}-here`;
        // The code samples show the same header. No rule of sanitizeString
        // reads a custom header, thus the value goes here, by its name.
        if (typeof value === 'string' && value !== '' && sanitized.codeExamples) {
          const shown = new RegExp(`(${escapeRegExp(key)}['"]?\\s*:\\s*['"]?)${escapeRegExp(value)}`, 'g');
          for (const lang of Object.keys(sanitized.codeExamples)) {
            if (typeof sanitized.codeExamples[lang] === 'string') {
              sanitized.codeExamples[lang] =
                sanitized.codeExamples[lang].replace(shown, (m, head) => `${head}your-${name}-here`);
            }
          }
        }
      }
    }
  }

  if (sanitized.request?.body !== undefined) {
    sanitized.request.body = sanitizeObject(sanitized.request.body);
  }

  if (sanitized.response?.data) {
    sanitized.response.data = sanitizeObject(sanitized.response.data);
  }

  // The captureWsExample shape: request and response sit at the top level.
  if (sanitized.request && sanitized.request.url === undefined && sanitized.request.headers === undefined) {
    sanitized.request = sanitizeObject(sanitized.request);
  }
  if (sanitized.response && sanitized.response.data === undefined && sanitized.response.status === undefined) {
    sanitized.response = sanitizeObject(sanitized.response);
  }

  for (const side of ['request', 'response']) {
    const payload = sanitized[side]?.data ?? sanitized[side]?.body ?? sanitized[side];
    if (payload && typeof payload === 'object' && typeof payload.requestId === 'string') {
      payload.requestId = normalizeRequestId(payload.requestId);
    }
  }

  if (sanitized.codeExamples) {
    for (const lang of Object.keys(sanitized.codeExamples)) {
      if (sanitized.codeExamples[lang]) {
        sanitized.codeExamples[lang] =
          anchorCodeInstants(sanitizeString(sanitized.codeExamples[lang]));
      }
    }
  }

  return sanitized;
}

module.exports = {
  normalizeRequestId, sanitizeString, sanitizeObject, sanitizeExampleForDocs, canonicalizeTimestamps,
  canonicalizeRowIds, sortUnorderedCollections, sortSettingsMaps,
  canonicalizeDocumentIds, canonicalizeCalendarDates,
  canonicalizeUsageCounters, anchorCodeInstants, dropTransientFlags };

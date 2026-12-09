/**
 * The sanitizer is what stands between a live test run and a public repo: every
 * committed file under docs/examples went through it carrying real API keys,
 * tokens, passwords and hostnames. A regression here leaks rather than fails, so
 * the redaction rules are asserted individually, and the two properties the docs
 * pipeline depends on, idempotency and stability across runs, are asserted too.
 */
import { describe, test, expect, beforeEach, afterEach } from '@jest/globals';

function loadSanitizer(env: Record<string, string | undefined> = {}) {
  const path = require.resolve('../../scripts/shared/sanitize');
  delete require.cache[path];
  const saved: Record<string, string | undefined> = {};
  for (const [k, v] of Object.entries(env)) {
    saved[k] = process.env[k];
    if (v === undefined) delete process.env[k];
    else process.env[k] = v;
  }
  const mod = require('../../scripts/shared/sanitize');
  return { mod, restore: () => {
    for (const [k, v] of Object.entries(saved)) {
      if (v === undefined) delete process.env[k];
      else process.env[k] = v;
    }
    delete require.cache[path];
  } };
}

let restore: (() => void) | null = null;
afterEach(() => { restore?.(); restore = null; });

function sanitizer(env?: Record<string, string | undefined>) {
  const loaded = loadSanitizer(env);
  restore = loaded.restore;
  return loaded.mod;
}

describe('secret redaction', () => {
  let sanitizeString: (s: string) => string;
  beforeEach(() => { sanitizeString = sanitizer().sanitizeString; });

  test('32+ char hex API keys are replaced', () => {
    const out = sanitizeString('{"x-api-key":"a3f5c9d1e7b2483f6a0c5d9e1b7f4a2c"}');
    expect(out).not.toMatch(/a3f5c9d1/);
    expect(out).toContain('your-api-key-here');
  });

  test('JWTs are replaced', () => {
    const jwt = 'eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NSJ9.dBjftJeZ4CVPmB92K27uhbUJU1p1r_wW1gFWFOEjXkc';
    expect(sanitizeString(`{"token":"${jwt}"}`)).not.toContain('dBjftJeZ');
  });

  test('passwords are replaced', () => {
    const out = sanitizeString('{"password":"hunter2","foundryPassword":"swordfish"}');
    expect(out).not.toContain('hunter2');
    expect(out).not.toContain('swordfish');
  });

  test('a webhook signing secret is replaced', () => {
    // POST /webhooks shows the HMAC secret once, so it lands in the captured
    // example. The value is whsec_ plus 64 hex characters: the prefix must not
    // let it past the redaction.
    const secret = 'whsec_' + '3f5c9d1e7b2483f6a0c5d9e1b7f4a2c9'.repeat(2);
    const out = sanitizeString(`{"webhook":{"id":7},"secret":"${secret}"}`);
    expect(out).not.toContain(secret);
    expect(out).not.toContain('whsec_');
    expect(out).toContain('"secret": "your-secret-here"');
  });

  test('email addresses are replaced', () => {
    expect(sanitizeString('{"email":"real.person@gmail.com"}')).toContain('user@example.com');
  });

  test('email addresses with any top-level domain are replaced', () => {
    for (const email of ['gm@my-table.xyz', 'first.last+tag@mail.example.museum', 'dm_1@host.internal.ch']) {
      const out = sanitizeString(`{"contact":"${email}","note":"mail ${email} now"}`);
      expect(out).not.toContain(email);
      expect(out).toBe('{"contact":"user@example.com","note":"mail user@example.com now"}');
    }
  });

  test('email addresses whose domain starts with a digit are replaced', () => {
    for (const email of ['user@163.com', 'alex@123mail.com', 'player@126.com']) {
      expect(sanitizeString(`{"email":"${email}"}`)).toBe('{"email":"user@example.com"}');
    }
  });

  test('roll references next to an operator are not mistaken for an email', () => {
    const formula = '{"formula":"1d20+@abilities.dex.mod-@scale.rogue.sneak-attack"}';
    expect(sanitizeString(formula)).toBe(formula);
  });

  test('asset paths with an @ are not mistaken for an email', () => {
    for (const path of ['icons/tokens/hero@2x.webp', 'art/goblin@2x.png', 'foo@bar.png', 'img/map@hi.res.jpeg.']) {
      const json = `{"img":"${path}"}`;
      expect(sanitizeString(json)).toBe(json);
    }
  });

  test('a Foundry license key is replaced', () => {
    const out = sanitizeString('{"note":"license A1B2-C3D4-E5F6-G7H8-J9K0-L1M2 here"}');
    expect(out).not.toContain('A1B2-C3D4');
    expect(out).toContain('XXXX-XXXX-XXXX-XXXX-XXXX-XXXX');
  });

  test.each([
    ['_password', 'your-password-here'],
    ['webhookSecret', 'your-webhooksecret-here'],
    ['clientSecret', 'your-clientsecret-here'],
    ['client_secret', 'your-client-secret-here'],
    ['licenseKey', 'your-licensekey-here'],
    ['license_key', 'your-license-key-here'],
    ['foundryLicenseKey', 'your-foundrylicensekey-here'],
    ['adminKey', 'your-adminkey-here'],
    ['admin_key', 'your-admin-key-here'],
  ])('the value of %s is replaced', (key, placeholder) => {
    const out = sanitizeString(`{"${key}":"Zq8xLm3vR9tKp2Wn"}`);
    expect(out).not.toContain('Zq8xLm3vR9tKp2Wn');
    expect(out).toBe(`{"${key}": "${placeholder}"}`);
    expect(sanitizeString(out)).toBe(out);
  });

  test('a license key under its own key name is redacted once', () => {
    const out = sanitizeString('{"licenseKey":"A1B2-C3D4-E5F6-G7H8-J9K0-L1M2"}');
    expect(out).toBe('{"licenseKey": "your-licensekey-here"}');
    expect(sanitizeString(out)).toBe(out);
  });

  test('fields that only start with "secret" or "license" are kept', () => {
    const body = '{"secretTag":"abc","secretIv":"def","license":"MIT"}';
    expect(sanitizeString(body)).toBe(body);
  });

  test('a dice formula is not mistaken for an email', () => {
    // The @ in "@abilities.dex.mod" must survive: it is a roll reference, and
    // eating it would silently corrupt every dnd5e example.
    expect(sanitizeString('{"formula":"1d20+@abilities.dex.mod"}'))
      .toContain('1d20+@abilities.dex.mod');
  });

  test('private hostnames are rewritten but allowed ones are kept', () => {
    expect(sanitizeString('http://my-private-relay.internal:3010/x')).toContain('example.com');
    expect(sanitizeString('http://localhost:3010/x')).toContain('localhost:3010');
  });
});

describe('run-to-run stability', () => {
  test('request IDs keep their real layout, with the per-run parts fixed', () => {
    const { normalizeRequestId } = sanitizer();
    // Not "<action>_example": the field exists in the docs to show the format a
    // caller receives, so the stand-in has to have that format.
    expect(normalizeRequestId('use-spell_1785901910398_741-209d126b'))
      .toMatch(/^use-spell_\d{13}_\d+-[0-9a-f]{8}$/);
    expect(normalizeRequestId('actor-summary_1785901887081_613-d870c01d'))
      .toMatch(/^actor-summary_\d{13}_\d+-[0-9a-f]{8}$/);
  });

  test('a value that is not a request ID is left alone', () => {
    const { normalizeRequestId } = sanitizer();
    expect(normalizeRequestId('not-an-id')).toBe('not-an-id');
    expect(normalizeRequestId(undefined as any)).toBeUndefined();
  });

  test('the relay port is pinned to the canonical one', () => {
    const { sanitizeString } = sanitizer({ TEST_BASE_URL: 'http://localhost:3110' });
    expect(sanitizeString('{"url":"http://localhost:3110/create"}'))
      .toContain('http://localhost:3010/create');
    expect(sanitizeString("const baseUrl = 'http://localhost:3110';"))
      .toContain("'http://localhost:3010'");
  });

  test("Foundry's own ports are not rewritten", () => {
    const { sanitizeString } = sanitizer({ TEST_BASE_URL: 'http://localhost:3110' });
    const out = sanitizeString('{"foundryUrl":"http://localhost:30000","alt":"http://localhost:31000"}');
    expect(out).toContain('localhost:30000');
    expect(out).toContain('localhost:31000');
  });

  test('wall-clock times are canonical, still distinct, still in order', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { entries: [
        { createdTime: 1783306799000 },
        { createdTime: 1783306797000 },
        { createdTime: 1783306795000 },
      ] } },
    });
    const times = out.response.data.entries.map((e: any) => e.createdTime);
    expect(times).not.toContain(1783306799000);
    // Distinct inputs stay distinct: a list documented "newest first" must not
    // come back as a column of identical timestamps.
    expect(new Set(times).size).toBe(3);
    expect(times[0]).toBeGreaterThan(times[1]);
    expect(times[1]).toBeGreaterThan(times[2]);
  });

  test('the same shape of run produces the same timestamps', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (base: number) => ({ response: { data: { a: base, b: base + 2000 } } });
    expect(JSON.stringify(sanitizeExampleForDocs(mk(1783306795000))))
      .toBe(JSON.stringify(sanitizeExampleForDocs(mk(1785901897734))));
  });
});

describe('pipeline properties', () => {
  test('sanitizing twice changes nothing (docs pass re-runs it)', () => {
    const { sanitizeString } = sanitizer({ TEST_BASE_URL: 'http://localhost:3110' });
    const once = sanitizeString(
      '{"url":"http://localhost:3110/x","x-api-key":"a3f5c9d1e7b2483f6a0c5d9e1b7f4a2c",' +
      '"email":"a@b.com","createdTime":1783306796632}'
    );
    expect(sanitizeString(once)).toBe(once);
  });

  test('sanitizeExampleForDocs normalizes a nested response requestId', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { requestId: 'create_1785901840444_4-8f06bf6e', ok: true } },
    });
    expect(out.response.data.requestId).toMatch(/^create_\d{13}_\d+-[0-9a-f]{8}$/);
  });

  test('the original example object is not mutated', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const original: any = { response: { data: { requestId: 'create_1785901840444_4-8f06bf6e' } } };
    sanitizeExampleForDocs(original);
    expect(original.response.data.requestId).toBe('create_1785901840444_4-8f06bf6e');
  });
});

describe('endpoint field', () => {
  // A real reset token reached docs/examples through this field: the same path
  // was redacted in `url` but `endpoint` was never passed through the sanitizer.
  test('secrets in an endpoint path are redacted', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // A made-up value with the shape of a token, not a real one: a fixture
    // must never carry a credential, even a spent one.
    const token = 'a'.repeat(64);
    const out = sanitizeExampleForDocs({
      endpoint: `/auth/validate-reset-token/${token}`,
      request: { url: `http://localhost:3010/auth/validate-reset-token/${token}` },
    });
    expect(out.endpoint).not.toContain(token);
    expect(out.request.url).not.toContain(token);
  });
});

describe('document id canonicalization', () => {
  test('ids minted per run become stable placeholders', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (wall: string, scene: string) => ({
      endpoint: `/canvas/walls/${wall}/door`,
      request: { url: `http://localhost:3010/canvas/walls/${wall}/door`, body: { sceneId: scene, wallId: wall } },
      codeExamples: { curl: `curl 'http://localhost:3010/canvas/walls/${wall}/door'` },
    });
    const a = sanitizeExampleForDocs(mk('xSgibFwW5vthTtfK', 'bG84fskSWUqSckKE'));
    const b = sanitizeExampleForDocs(mk('WzsTSeSmjIrZv730', 'B3bwN85CUHq1cFOd'));
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
    // ...including inside the generated snippets, where one id change fans
    // out across five languages.
    expect(a.codeExamples.curl).toMatch(/EXAMPLEID\d{7}/);
  });

  test('ownership maps keyed by id are canonicalized too', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const a = sanitizeExampleForDocs({ response: { data: { ownership: { '7pggn9qKZSJJoB5I': 3 } } } });
    const b = sanitizeExampleForDocs({ response: { data: { ownership: { 'OO9299fM5o7Dxubc': 3 } } } });
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  test('a uuid keeps its document-type segments', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { tokenUuid: 'Scene.bG84fskSWUqSckKE.Token.XeWvaaVs5ZrRlHTV' } },
    });
    expect(out.response.data.tokenUuid).toMatch(/^Scene\.EXAMPLEID\d{7}\.Token\.EXAMPLEID\d{7}$/);
  });

  test('id-shaped text that is not an id is left alone', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({ response: { data: { name: 'AbcdefghijklmnoP', note: 'unchanged' } } });
    expect(out.response.data.name).toBe('AbcdefghijklmnoP');
  });
});

describe('binary payloads', () => {
  // /sheet and /scene/image return raw images. They are hundreds of KB, never
  // byte-identical between renders, and updateDocsWithExamples pastes
  // response.data straight into markdown, so this was dumping a screenshot
  // into the page as text.
  test('a raw image response is elided', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const png = '\x89PNG\r\n\x1a\n' + 'x'.repeat(5000);
    const out = sanitizeExampleForDocs({ response: { data: png } });
    expect(out.response.data).toBe('<binary image data omitted>');
  });

  test('a base64 data URI is truncated but keeps its mime type', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { imageData: 'data:image/png;base64,' + 'A'.repeat(9000) } },
    });
    expect(out.response.data.imageData).toBe('data:image/png;base64,<omitted>');
  });

  test('ordinary strings are untouched', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({ response: { data: { name: 'Goblin', note: 'PNG is mentioned here' } } });
    expect(out.response.data.name).toBe('Goblin');
    expect(out.response.data.note).toBe('PNG is mentioned here');
  });
});

describe('ids that appear only in a path', () => {
  test('a path-only id is canonicalized everywhere it echoes', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (id: string) => ({
      endpoint: `/tables/${id}/roll`,
      request: { url: `http://localhost:3010/tables/${id}/roll` },
      codeExamples: { curl: `curl 'http://localhost:3010/tables/${id}/roll'` },
    });
    const a = sanitizeExampleForDocs(mk('xSgibFwW5vthTtfK'));
    const b = sanitizeExampleForDocs(mk('WzsTSeSmjIrZv730'));
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
    expect(a.codeExamples.curl).toMatch(/EXAMPLEID\d{7}/);
  });

  test('the suite\'s per-version client id becomes a placeholder', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const a = sanitizeExampleForDocs({ request: { url: 'http://localhost:3010/x?clientId=qsl-integration-test-v12' } });
    const b = sanitizeExampleForDocs({ request: { url: 'http://localhost:3010/x?clientId=qsl-integration-test-v14' } });
    expect(a.request.url).toContain('clientId=your-client-id');
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });
});

describe('accuracy is not traded for stability', () => {
  // A count describes the payload it ships with. Pinning it made examples claim
  // a total of 100 next to an array of two, which documents the API wrongly.
  test('counts and totals are left alone', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { total: 2, resultsCount: 2, changedCount: 3, results: [{ n: 1 }, { n: 2 }] } },
    });
    expect(out.response.data.total).toBe(2);
    expect(out.response.data.resultsCount).toBe(2);
    expect(out.response.data.changedCount).toBe(3);
  });

  test('row ids stay distinct', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { entries: [{ id: 1627 }, { id: 1626 }, { id: 1625 }] } },
    });
    const ids = out.response.data.entries.map((e: any) => e.id);
    expect(new Set(ids).size).toBe(3);
  });

  test('a sixteen-letter word is not mistaken for a document id', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // "conditionsGained" is exactly 16 alphanumerics and was being rewritten.
    const out = sanitizeExampleForDocs({
      response: { data: { fields: ['conditionsGained', 'conditionsLost'] } },
    });
    expect(out.response.data.fields).toEqual(['conditionsGained', 'conditionsLost']);
  });

  test('a real id in the same position is still canonicalized', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const a = sanitizeExampleForDocs({ response: { data: { users: ['3ndcNMei59lrtFFB'] } } });
    const b = sanitizeExampleForDocs({ response: { data: { users: ['82lJr6MfYN51J7Tt'] } } });
    expect(a.response.data.users[0]).toMatch(/^EXAMPLEID\d{7}$/);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });
});

describe('replacements keep the shape of what they replace', () => {
  test('a six-character code is replaced by six characters', () => {
    const { sanitizeString } = sanitizer();
    const out = sanitizeString('{"code":"EQY98Z"}');
    const code = /"code":\s*"([^"]+)"/.exec(out)![1];
    expect(code).toHaveLength(6);
    expect(code).toMatch(/^[A-Z0-9]{6}$/);
  });

  test('a request id keeps its <action>_<epoch>_<seq>-<hex> layout', () => {
    const { sanitizeString } = sanitizer();
    const out = sanitizeString('{"requestId":"create_1785901897734_663-ca92aaba"}');
    const id = /"requestId":\s*"([^"]+)"/.exec(out)![1];
    expect(id).toMatch(/^create_\d{13}_\d+-[0-9a-f]{8}$/);
  });
});

describe('field names are not rewritten as ids', () => {
  // The reported case: conditionsGained is a payload KEY of exactly sixteen
  // alphanumerics, so it was collected as a document id and renamed everywhere
  // it appeared, including as the field name itself.
  test('a sixteen-character field name survives', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { changes: [{ conditionsGained: ['prone'], conditionsLost: [] }] } },
    });
    expect(Object.keys(out.response.data.changes[0])).toEqual(['conditionsGained', 'conditionsLost']);
    expect(out.response.data.changes[0].conditionsGained).toEqual(['prone']);
  });

  test('an ownership map keyed by a real id is still canonicalized', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const a = sanitizeExampleForDocs({ response: { data: { ownership: { '7pggn9qKZSJJoB5I': 3 } } } });
    const b = sanitizeExampleForDocs({ response: { data: { ownership: { 'OO9299fM5o7Dxubc': 3 } } } });
    expect(Object.keys(a.response.data.ownership)[0]).toMatch(/^EXAMPLEID\d{7}$/);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });
});

describe('unordered maps get a stable order', () => {
  // Foundry returns ownership maps in no fixed order, so two runs with identical
  // permissions serialized the same entries differently.
  test('an ownership map serializes the same either way round', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const a = sanitizeExampleForDocs({
      response: { data: { ownership: { '7pggn9qKZSJJoB5I': 3, default: 0 } } },
    });
    const b = sanitizeExampleForDocs({
      response: { data: { ownership: { default: 0, '7pggn9qKZSJJoB5I': 3 } } },
    });
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  test('ordinary field order is left alone', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { name: 'Goblin', type: 'npc', armor: 15 } },
    });
    expect(Object.keys(out.response.data)).toEqual(['name', 'type', 'armor']);
  });
});

describe('row identifiers', () => {
  test('database row ids stay distinct and in order', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { entries: [{ id: 1627, keyId: 20 }, { id: 1626, keyId: 20 }, { id: 1600, keyId: 3 }] } },
    });
    const ids = out.response.data.entries.map((e: any) => e.id);
    expect(new Set(ids).size).toBe(3);
    expect(ids[0]).toBeGreaterThan(ids[1]);
    expect(ids[1]).toBeGreaterThan(ids[2]);
  });

  test('the same rows from a differently-loaded run canonicalize alike', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (base: number) => ({
      response: { data: { entries: [{ id: base + 2 }, { id: base + 1 }, { id: base }] } },
    });
    expect(JSON.stringify(sanitizeExampleForDocs(mk(1627))))
      .toBe(JSON.stringify(sanitizeExampleForDocs(mk(1500))));
  });

  test('counts are still not treated as ids', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({ response: { data: { total: 2, resultsCount: 2, results: [1, 2] } } });
    expect(out.response.data.total).toBe(2);
    expect(out.response.data.resultsCount).toBe(2);
  });
});

describe('timestamps do not shift when an unrelated instant appears', () => {
  // Ranking every instant together meant two events landing in the same second
  // in one run and different seconds in the next moved every later timestamp.
  test('an extra instant elsewhere leaves a field unchanged', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const withOne = sanitizeExampleForDocs({
      response: { data: { exportDate: '2026-08-06T02:00:05Z', other: { a: '2026-08-06T02:00:01Z' } } },
    });
    const withTwo = sanitizeExampleForDocs({
      response: { data: { exportDate: '2026-08-06T02:00:05Z', other: { a: '2026-08-06T02:00:01Z', b: '2026-08-06T02:00:03Z' } } },
    });
    expect(withTwo.response.data.exportDate).toBe(withOne.response.data.exportDate);
  });

  test('distinct fields do not collapse onto one instant', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { createdAt: '2026-08-06T02:00:01Z', updatedAt: '2026-08-06T02:00:09Z' } },
    });
    expect(out.response.data.createdAt).not.toBe(out.response.data.updatedAt);
  });
});

describe('regressions found by running the capture twice', () => {
  test('an id with no digits is still canonicalized', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // Roughly one Foundry id in sixteen contains no digit. Requiring one let
    // those through raw, which renumbered every later alias and churned files
    // that had nothing to do with them.
    const a = sanitizeExampleForDocs({ response: { data: { users: ['AsdCxEgIvNvMEuJo'] } } });
    const b = sanitizeExampleForDocs({ response: { data: { users: ['QwrTyUiOpAsDfGhJ'] } } });
    expect(a.response.data.users[0]).toMatch(/^EXAMPLEID\d{7}$/);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  test('an identifier word is still left alone', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { fields: ['conditionsGained', 'saveThrowSuccess'] } },
    });
    expect(out.response.data.fields).toEqual(['conditionsGained', 'saveThrowSuccess']);
  });

  test('a seconds-epoch timestamp is canonicalized too', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const a = sanitizeExampleForDocs({ response: { data: { timestamp: 1785974533 } } });
    const b = sanitizeExampleForDocs({ response: { data: { timestamp: 1785974527 } } });
    expect(a.response.data.timestamp).not.toBe(1785974533);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  test('a ten-digit number that is not a time is left alone', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({ response: { data: { population: 1785974533 } } });
    expect(out.response.data.population).toBe(1785974533);
  });
});

describe('a list whose values sometimes tie', () => {
  // All-equal runs take newest-first, the order these collections arrive in.
  test('a tied run matches the same list with values that differ', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (ts: number[]) => ({ response: { data: { entries: ts.map(t => ({ createdAt: t })) } } });
    const tied = sanitizeExampleForDocs(mk([1785974533000, 1785974533000, 1785974533000]));
    const spread = sanitizeExampleForDocs(mk([1785974535000, 1785974534000, 1785974533000]));
    expect(JSON.stringify(tied)).toBe(JSON.stringify(spread));
  });

  test('a genuinely ascending list is still ascending', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { entries: [
        { createdAt: 1785974533000 }, { createdAt: 1785974534000 }, { createdAt: 1785974539000 },
      ] } },
    });
    const t = out.response.data.entries.map((e: any) => e.createdAt);
    expect(t[0]).toBeLessThan(t[1]);
    expect(t[1]).toBeLessThan(t[2]);
  });

  test('a seconds field stays in seconds', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({ response: { data: { timestamp: 1785974533 } } });
    expect(String(out.response.data.timestamp)).toHaveLength(10);
  });
});

describe('the relay port in every form it appears', () => {
  // The port is canonicalized on its own, not only when joined to a host: the
  // emojicode snippet assigns host and port on separate lines.
  test('a port assigned on its own line is canonicalized', () => {
    const { sanitizeString } = sanitizer({ TEST_BASE_URL: 'http://localhost:3110' });
    const snippet = '🔤localhost🔤 ➡️ host\n  3110 ➡️ port\n  🔤/pause🔤 ➡️ path';
    const out = sanitizeString(snippet);
    expect(out).toContain('3010 ➡️ port');
    expect(out).not.toContain('3110');
  });

  test('a number that merely equals the port is left alone', () => {
    const { sanitizeString } = sanitizer({ TEST_BASE_URL: 'http://localhost:3110' });
    expect(sanitizeString('{"hitPoints": 3110}')).toContain('3110');
  });
});

describe('container addresses', () => {
  test('a docker-network address is canonicalized', () => {
    const { sanitizeString } = sanitizer();
    // The subnet changes whenever the network is recreated.
    const a = sanitizeString('{"ipAddress":"172.25.0.5:47570"}');
    const b = sanitizeString('{"ipAddress":"172.26.0.5:38076"}');
    expect(a).toBe(b);
  });
});

describe('canonical values follow position, not value', () => {
  // A replacement comes from a value's slot in the list, so two captures of the
  // same shape agree even when the real numbers differ.
  test('timestamps agree when the real spacing differs', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (ts: number[]) => ({ response: { data: { entries: ts.map(t => ({ createdAt: t })) } } });
    const runA = sanitizeExampleForDocs(mk([1785974540000, 1785974537000, 1785974533000]));
    const runB = sanitizeExampleForDocs(mk([1785974541000, 1785974541000, 1785974530000]));
    expect(JSON.stringify(runA)).toBe(JSON.stringify(runB));
  });

  test('newest-first stays newest-first', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { entries: [
        { createdAt: 1785974540000 }, { createdAt: 1785974537000 }, { createdAt: 1785974533000 },
      ] } },
    });
    const t = out.response.data.entries.map((e: any) => e.createdAt);
    expect(t[0]).toBeGreaterThan(t[1]);
    expect(t[1]).toBeGreaterThan(t[2]);
    expect(new Set(t).size).toBe(3);
  });

  test('row ids agree when the counters started elsewhere', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (base: number, gap: number) => ({
      response: { data: { entries: [{ id: base + gap * 2 }, { id: base + gap }, { id: base }] } },
    });
    expect(JSON.stringify(sanitizeExampleForDocs(mk(1627, 1))))
      .toBe(JSON.stringify(sanitizeExampleForDocs(mk(1500, 7))));
  });
});

describe('ordering settles before positions are assigned', () => {
  // Sorting settles before slots are assigned, so the displayed order and the
  // values in it agree however the data arrived.
  test('a clients list matches however it arrived', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // Each client keeps its own lastSeen, so the two cases are the same data
    // in a different arrival order rather than different data.
    const seen: Record<string, number> = {
      'qsl-integration-test-v12': 1785974530000,
      'qsl-integration-test-v13': 1785974531000,
    };
    const mk = (order: string[]) => ({
      response: { data: { clients: order.map((id) => ({ clientId: id, lastSeen: seen[id] })) } },
    });
    const a = sanitizeExampleForDocs(mk(['qsl-integration-test-v12', 'qsl-integration-test-v13']));
    const b = sanitizeExampleForDocs(mk(['qsl-integration-test-v13', 'qsl-integration-test-v12']));
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });
});

describe('password redaction covers qualified names', () => {
  test('currentPassword and newPassword are redacted, not just password', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      request: { body: { currentPassword: 'TestPassword123!', newPassword: 'ChangedPassword2' } },
      response: { data: { encryptedPassword: 'gAAAAABn0ZxQ_realish_blob', password: 'hunter2hunter2' } },
    }) as any;
    expect(JSON.stringify(out)).not.toMatch(/TestPassword123|ChangedPassword2|hunter2|realish_blob/);
    expect(out.response.data.encryptedPassword).toBe('your-encryptedpassword-here');
    expect(out.response.data.password).toBe('your-password-here');
    // Each field keeps its own name in the placeholder, so encryptedPassword
    // doesn't read as though a plaintext password belongs there.
    expect(out.request.body.currentPassword).toBe('your-currentpassword-here');
    expect(out.request.body.newPassword).toBe('your-newpassword-here');
  });
});

describe('Content-Length describes the body the example shows', () => {
  test('recomputed after redaction changes the body length', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const body = '{"password":"hunter2"}';
    const snippet =
      `🔤POST /auth HTTP/1.1❌r❌nHost: localhost:3010❌r❌n` +
      `Content-Length: ${Buffer.byteLength(body)}❌r❌n❌r❌n${body}🔤 ➡️ request`;
    const out = sanitizeExampleForDocs({ codeExamples: { emojicode: snippet } }) as any;
    const got = out.codeExamples.emojicode as string;
    const declared = Number(/Content-Length: (\d+)/.exec(got)![1]);
    const actual = Buffer.byteLength(/❌r❌n❌r❌n([\s\S]*?)🔤/.exec(got)![1]);
    expect(declared).toBe(actual);
    expect(declared).not.toBe(Buffer.byteLength(body)); // the body did change
  });
});

describe('timestamp query parameters', () => {
  test('canonicalized in URLs without flattening instants that are values', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      codeExamples: {
        curl: "curl 'http://localhost:3010/audit-log?since=2026-08-06T13%3A45%3A09.000Z&limit=5'",
        python: "url = 'http://localhost:3010/audit-log?since=2026-08-06T13:45:09.000Z'",
        // The object form the JS/TS/Python snippets emit
        javascript: "const params = {\n  since: '2026-08-06T13:45:09.000Z'\n};",
        typescript: "const params = {\n    'since': '2026-08-06T13:45:09.000Z'\n  };",
      },
      // Distinct instants as values must stay distinct: they carry ordering.
      response: { data: { entries: [
        { createdAt: '2026-08-06T13:45:07Z' },
        { createdAt: '2026-08-06T13:45:09Z' },
      ] } },
    }) as any;
    expect(out.codeExamples.curl).toContain('since=2025-01-01T00%3A00%3A00.000Z');
    expect(out.codeExamples.python).toContain('since=2025-01-01T00:00:00.000Z');
    expect(out.codeExamples.javascript).toContain("since: '2025-01-01T00:00:00.000Z'");
    expect(out.codeExamples.typescript).toContain("'since': '2025-01-01T00:00:00.000Z'");
    expect(JSON.stringify(out)).not.toMatch(/2026-08-06/);
    const [a, b] = out.response.data.entries.map((e: any) => e.createdAt);
    expect(a).not.toBe(b);
  });
});

describe('request header redaction', () => {
  test('auth-bearing headers are replaced regardless of casing', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      request: {
        url: 'http://localhost:3010/get',
        headers: {
          'X-Api-Key': 'qsl_live_0123456789abcdef',
          'Authorization': 'Bearer eyJhbGciOi.eyJzdWIi.SflKxwRJ',
          'Cookie': 'session=deadbeefcafe',
          'Content-Type': 'application/json',
        },
      },
    }) as any;
    const headers = out.request.headers;
    expect(headers['X-Api-Key']).toBe('your-api-key-here');
    expect(headers['Authorization']).toBe('your-api-key-here');
    expect(headers['Cookie']).toBe('your-api-key-here');
    expect(headers['Content-Type']).toBe('application/json');
    expect(JSON.stringify(out)).not.toMatch(/qsl_live|eyJhbGciOi|deadbeef/);
  });
});

describe('dotted temporal settings keys', () => {
  test('core.time is canonicalized like any other instant', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { settings: { world: { 'core.time': 1785974527, 'core.moduleConfiguration': { dae: false } } } } },
    }) as any;
    const world = out.response.data.settings.world;
    expect(world['core.time']).not.toBe(1785974527);
    expect(world['core.time']).toBeLessThan(1e10); // still epoch seconds
    expect(world['core.moduleConfiguration']).toEqual({ dae: false });
  });
});

// Each case below came out of running the harness twice and diffing the two
// captured trees: every one of them is a value that changed with nothing else
// changing. See CHANGELOG for the run that found them.
describe('regressions found by the second pair of runs', () => {
  test('a fog user list is canonicalized like any other id list', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (id: string) => ({
      response: { data: { usersCreated: [id], usersUpdated: [id], failed: [] } },
    });
    const a = sanitizeExampleForDocs(mk('Erf4BFlSadYJF0nT'));
    const b = sanitizeExampleForDocs(mk('9Q168aLm0sd1wQNH'));
    expect(a.response.data.usersCreated[0]).toMatch(/^EXAMPLEID\d{7}$/);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  test('a flattened settings key that names an id is read as one', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (id: string) => ({
      response: { data: { settings: { client: { 'midi-qol.instanceId': id, 'core.noCanvas': false } } } },
    });
    const a = sanitizeExampleForDocs(mk('Nt5Jilg5hUcoRrDi')) as any;
    const b = sanitizeExampleForDocs(mk('jYlT78MncL1MTEbe')) as any;
    expect(a.response.data.settings.client['midi-qol.instanceId']).toMatch(/^EXAMPLEID\d{7}$/);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  test("a module's own short id keeps its hex shape and stops moving", () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // A calendar mints these when the world is made. The length varies because
    // the generator drops leading zeros, so the stand-in fixes it at eight.
    const mk = (month: string, weekday: string) => ({
      response: { data: { settings: { world: {
        'calendar.configuration': { months: [{ id: month }], weekdays: [{ id: weekday }] },
        'core.noCanvas': false,
      } } } },
    });
    const a = sanitizeExampleForDocs(mk('f0b54133', '642a436f')) as any;
    const b = sanitizeExampleForDocs(mk('12b44eef', 'aee188f')) as any;
    const config = a.response.data.settings.world['calendar.configuration'];
    expect(config.months[0].id).toMatch(/^[0-9a-f]{8}$/);
    expect(config.months[0].id).not.toBe(config.weekdays[0].id);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  test('a word under an id key is not mistaken for a short id', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { entries: [{ id: 'default' }, { id: 'reminder' }, { id: 'dnd5e.heroes' }] } },
    }) as any;
    expect(out.response.data.entries.map((e: any) => e.id))
      .toEqual(['default', 'reminder', 'dnd5e.heroes']);
  });

  test('an id written into a script the example echoes back is canonicalized', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // The module posts the script it ran to the chat log, so a user id typed
    // into a test script reaches GET /chat and changes on every run.
    const mk = (id: string) => ({
      response: { data: { messages: [
        { content: `<code>return game.users.get("${id}")?.active === true;</code>` },
      ] } },
    });
    const a = sanitizeExampleForDocs(mk('tpJtUgLK2iNsH6LP')) as any;
    const b = sanitizeExampleForDocs(mk('s3aRZ7Q3fuw6WqFX')) as any;
    expect(a.response.data.messages[0].content).toMatch(/EXAMPLEID\d{7}/);
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
  });

  test('a sixteen-character field name inside an embedded body survives', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // The body is embedded as a string in the generated snippets, so its keys
    // arrive in escaped quotes, the same shape as an id in a script. Matching
    // on the quotes alone renamed every one of them.
    const body = '{"compendiumSource":null,"useConditionText":"","autoTargetAction":"default"}';
    const out = sanitizeExampleForDocs({
      codeExamples: { curl: `curl -X POST 'http://localhost:3010/create' -d '${body}'` },
    }) as any;
    expect(out.codeExamples.curl).toContain('compendiumSource');
    expect(out.codeExamples.curl).toContain('useConditionText');
    expect(out.codeExamples.curl).toContain('autoTargetAction');
  });

  test('a settings map gets a stable key order', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const mk = (order: string[]) => {
      const world: Record<string, unknown> = {};
      for (const key of order) world[key] = key;
      return { response: { data: { settings: { world } } } };
    };
    const a = sanitizeExampleForDocs(mk(['core.noCanvas', 'midi-qol.ConfigSettings', 'dae.disableEffects']));
    const b = sanitizeExampleForDocs(mk(['midi-qol.ConfigSettings', 'dae.disableEffects', 'core.noCanvas']));
    expect(JSON.stringify(a)).toBe(JSON.stringify(b));
    expect(Object.keys((a as any).response.data.settings.world))
      .toEqual(['core.noCanvas', 'dae.disableEffects', 'midi-qol.ConfigSettings']);
  });

  test('an ordinary object keeps the order the API returned', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { type: 'get-actor-result', requestId: 'x', name: 'Aria', active: true } },
    });
    expect(Object.keys((out as any).response.data))
      .toEqual(['type', 'requestId', 'name', 'active']);
  });

  test("a module's in-flight bookkeeping flag stops deciding the file", () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // midi-qol writes flags["midi-qol"].actions after a rest, and the write
    // lands after the endpoint answers. Two runs of the same cell thus captured
    // the same actor clone with and without it.
    const mk = (flags: any) => ({ response: { data: { data: { result: { clone: { flags } } } } } });
    const withFlag = sanitizeExampleForDocs(mk({ 'midi-qol': { actions: { bonus: false } } })) as any;
    const without = sanitizeExampleForDocs(mk({})) as any;
    expect(withFlag.response.data.data.result.clone.flags).toEqual({});
    expect(JSON.stringify(withFlag)).toBe(JSON.stringify(without));
  });

  test('a real midi flag on an item is left alone', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const out = sanitizeExampleForDocs({
      response: { data: { items: [{ flags: { 'midi-qol': { onUseMacroParts: { items: [] } } } }] } },
    }) as any;
    expect(out.response.data.items[0].flags).toEqual({ 'midi-qol': { onUseMacroParts: { items: [] } } });
  });

  test('a second pass over a sanitized example changes nothing', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // updateDocsWithExamples runs the sanitizer again over committed files, so
    // a pass that renumbered its own placeholders would churn every one of them.
    const once = sanitizeExampleForDocs({
      response: { data: {
        settings: { world: { 'calendar.configuration': { months: [{ id: '1a2b3c4d' }] }, 'core.noCanvas': false } },
        users: ['Erf4BFlSadYJF0nT', 'tpJtUgLK2iNsH6LP'],
        messages: [{ content: '<code>game.users.get("s3aRZ7Q3fuw6WqFX")</code>' }],
      } },
    });
    expect(JSON.stringify(sanitizeExampleForDocs(once))).toBe(JSON.stringify(once));
  });
});

// The third pair of runs found this one.
describe('regressions found by the third pair of runs', () => {
  // Ids from a calendar. The first can read as a stand-in this file writes.
  const calendar = (first: string) => ({
    response: { data: { settings: { world: {
      'x.calendar-configuration': {
        leapYear: { id: first },
        months: [{ id: 'f0b54133' }, { id: '642a436f' }],
      },
      'core.noCanvas': false,
    } } } },
  });

  test('a real short id shaped like a placeholder is still canonicalized', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    // A short id is lowercase hex, thus a module can mint "e" and seven
    // digits. The pass read one as a placeholder, left it raw, and renumbered
    // every other short id.
    const collides = sanitizeExampleForDocs(calendar('e1948927')) as any;
    const plain = sanitizeExampleForDocs(calendar('aa123456')) as any;
    expect(collides.response.data.settings.world['x.calendar-configuration'].leapYear.id)
      .toBe('e0000001');
    expect(JSON.stringify(collides)).toBe(JSON.stringify(plain));
  });

  test('a placeholder is still read as one on a second pass', () => {
    const { sanitizeExampleForDocs } = sanitizer();
    const once = sanitizeExampleForDocs(calendar('aa123456'));
    expect(JSON.stringify(sanitizeExampleForDocs(once))).toBe(JSON.stringify(once));
  });
});

/**
 * A capture from a world that is not the Docker harness holds secrets that are
 * not hex, not a JWT and not under a plain key. Each case is one shape that
 * came through unchanged before its rule existed.
 */
describe('secret shapes from a world that is not the harness', () => {
  let sanitizeString: (s: string) => string;
  let sanitizeExampleForDocs: (e: unknown) => any;
  beforeEach(() => {
    ({ sanitizeString, sanitizeExampleForDocs } = sanitizer());
  });

  /** The rule removed the secret, and a second pass changes nothing. */
  function expectGone(input: string, ...secrets: string[]): string {
    const out = sanitizeString(input);
    for (const secret of secrets) expect(out).not.toContain(secret);
    expect(sanitizeString(out)).toBe(out);
    return out;
  }

  test.each([
    ['my-module.apiKey', 'your-apikey-here'],
    ['some_module.sub.webhookSecret', 'your-webhooksecret-here'],
    ['discord-bridge.token', 'your-token-here'],
  ])('a settings key with a namespace: %s', (key, placeholder) => {
    const out = expectGone(`{"${key}":"Zq8xLm3vR9tKp2Wn"}`, 'Zq8xLm3vR9tKp2Wn');
    expect(out).toBe(`{"${key}": "${placeholder}"}`);
  });

  test.each([
    'set-cookie', 'Set-Cookie', 'passwordSalt', 'password_salt', 'salt', 'resetToken', 'pairingToken',
    'keyHash', 'tokenHash', 'passwordHash', 'key_hash', 'pairingCode', 'access_token',
  ])('the value of %s is replaced', (key) => {
    expectGone(`{"${key}":"Zq8xLm3vR9tKp2Wn"}`, 'Zq8xLm3vR9tKp2Wn');
  });

  test('a field that only has the letters of a sensitive word is kept', () => {
    const body = '{"hashtag":"abc","tokenName":"Goblin","basalt":"rock","rehash":"soon","code":"plain text",'
      + '"attachToken":"default","hash":"SHA-256"}';
    expect(sanitizeString(body)).toBe(body);
  });

  test('JSON inside a string', () => {
    const inner = JSON.stringify({ token: 'Zq8xLm3vR9tKp2Wn', name: 'kept', 'mod.apiKey': 'Pw4kXy7zPw4kXy7z' });
    const out = expectGone(JSON.stringify({ note: inner }), 'Zq8xLm3vR9tKp2Wn', 'Pw4kXy7z');
    expect(JSON.parse(JSON.parse(out).note)).toEqual({
      token: 'your-token-here', name: 'kept', 'mod.apiKey': 'your-apikey-here',
    });
  });

  test('a Discord webhook URL loses its id and its token', () => {
    const out = expectGone(
      '{"url":"https://discord.com/api/webhooks/123456789012345678/Zq8xLm3vR9tKp2Wn-_AbCdEf"}',
      '123456789012345678', 'Zq8xLm3vR9tKp2Wn');
    expect(out).toContain('https://discord.com/api/webhooks/');
  });

  test('a URL on a private host loses its query', () => {
    const out = expectGone('{"hook":"https://hooks.myhost.net/in?token=abc123&sig=zzz9"}', 'abc123', 'zzz9', 'myhost');
    expect(out).toBe('{"hook":"https://example.com/in"}');
  });

  test('a URL on an allowed host loses the value of a secret query parameter', () => {
    const out = expectGone(
      '{"hook":"https://github.com/x/y?page=2&access_token=Zq8xLm3vR9tKp2Wn&sig=Pw4kXy7z"}',
      'Zq8xLm3vR9tKp2Wn', 'Pw4kXy7z');
    expect(out).toContain('https://github.com/x/y?page=2&');
  });

  test.each([
    ['redis://default:pw9Zq8xLm@10.0.0.5:6379', 'redis://example.com:6379'],
    ['postgres://relay:supersecret@db.internal:5432/relay', 'postgres://example.com:5432/relay'],
    ['amqps://guest:Zq8xLm3v@mq.myhost.net/vhost', 'amqps://example.com/vhost'],
    ['https://admin:Zq8xLm3v@localhost:3010/x', 'https://localhost:3010/x'],
    ['mongodb+srv://app:Zq8xLm3v@cluster0.myhost.net/db?authSource=admin', 'mongodb+srv://example.com/db'],
  ])('a URL with a user name and a password: %s', (url, expected) => {
    const out = expectGone(`{"url":"${url}"}`, 'pw9Zq8xLm', 'supersecret', 'Zq8xLm3v', 'myhost', 'db.internal', '10.0.0.5');
    expect(out).toBe(`{"url":"${expected}"}`);
  });

  test.each([
    ['ip', '192.168.1.77', '172.20.0.2'],
    ['ipAddress', '192.168.1.77', '172.20.0.2'],
    ['remoteAddr', '203.0.113.9:4455', '172.20.0.2:54321'],
    ['remoteAddress', '203.0.113.9', '172.20.0.2'],
    ['clientIp', '10.1.2.3', '172.20.0.2'],
    ['last_ip', '10.1.2.3', '172.20.0.2'],
  ])('an address under the key %s', (key, value, expected) => {
    const out = expectGone(`{"${key}":"${value}"}`, value);
    expect(out).toBe(`{"${key}": "${expected}"}`);
  });

  test('a loopback address under an address key is kept', () => {
    const body = '{"ip":"127.0.0.1","remoteAddr":"127.0.0.1:4455"}';
    expect(sanitizeString(body)).toBe(body);
  });

  test('a version with four parts is not an address', () => {
    const body = '{"version":"12.4.59.1","note":"needs 0.8.9.2 or later","tooltip":"1.2.3.4"}';
    expect(sanitizeString(body)).toBe(body);
  });

  test('a bare host and port as a full value', () => {
    expect(expectGone('{"bare":"private.myhost.net:30000"}', 'myhost')).toBe('{"bare":"example.com:30000"}');
    expect(expectGone('{"peers":["203.0.113.9:4455"]}', '203.0.113.9')).toBe('{"peers":["example.com:4455"]}');
    const kept = '{"a":"localhost:3010","b":"foundry:30000","c":"relay.example.com:443","d":"172.20.0.2:54321"}';
    expect(sanitizeString(kept)).toBe(kept);
  });

  test.each([
    ["const params = {\n  token: 'Zq8xLm3vR9tKp2Wn'\n};"],
    ["params = {\n    'token': 'Zq8xLm3vR9tKp2Wn'\n}"],
    ['const params = { password: "Zq8xLm3vR9tKp2Wn" };'],
    ["headers = {'x-foundry-password': 'Zq8xLm3vR9tKp2Wn'}"],
    ["headers: { 'X-Admin-Token': 'Zq8xLm3vR9tKp2Wn' }"],
    ["curl 'http://localhost:3010/x?token=Zq8xLm3vR9tKp2Wn&password=Zq8xLm3vR9tKp2Wn'"],
    ['curl "http://localhost:3010/x?clientId=your-client-id&apiKey=Zq8xLm3vR9tKp2Wn"'],
  ])('a secret parameter in a code sample: %s', (snippet) => {
    expectGone(snippet, 'Zq8xLm3vR9tKp2Wn');
  });

  test('a code sample keeps a parameter that is not a secret', () => {
    // `token` is also the name of a Foundry document reference. A placeholder
    // of the id pass is not a secret.
    const snippet = "curl 'http://localhost:3010/x?token=EXAMPLEID0000001&keyword=sword&monkey=1'\n"
      + "const params = {\n  token: 'EXAMPLEID0000001',\n  tokenName: 'Goblin',\n  'x-api-key': 'your-api-key-here'\n};";
    expect(sanitizeString(snippet)).toBe(snippet);
  });

  test('a Foundry license key with no dashes', () => {
    const out = expectGone('{"note":"license ABCD1234EFGH5678IJKL9012 here"}', 'ABCD1234EFGH5678IJKL9012');
    expect(out).toContain('XXXXXXXXXXXXXXXXXXXXXXXX');
  });

  test.each([
    ['a GitHub token', 'ghp_' + 'Zq8xLm3vR9tKp2WnZq8xLm3vR9tKp2WnAb12'],
    ['a GitHub fine-grained token', 'github_pat_' + '11ABCDEFG0Zq8xLm3vR9tK_p2WnZq8xLm3vR9tKp2WnAb12Zq8xLm3vR9tKp2WnAb12Zq8xLm3vR9tK'],
    ['an AWS access key id', 'AKIA' + 'IOSFODNN7EXAMPL3'],
    ['an sk- key', 'sk-proj-' + 'Zq8xLm3vR9tKp2WnZq8xLm3v'],
    ['a Slack token', 'xoxb-' + '1234567890-1234567890123-Zq8xLm3vR9tKp2WnZq8xLm3v'],
  ])('%s is replaced under any key', (_name, secret) => {
    expectGone(`{"note":"${secret}","list":["${secret}"]}`, secret, 'Zq8xLm3vR9tKp2Wn', 'IOSFODNN7');
  });

  test('a class name that starts with sk- is kept', () => {
    const body = '{"class":"sk-circle-fade-animation-item"}';
    expect(sanitizeString(body)).toBe(body);
  });

  test.each([
    ['/home/alex/foundrydata/Data/worlds/w/scenes/map.webp', '/home/user/foundrydata/Data/worlds/w/scenes/map.webp'],
    ['/home/alex', '/home/user'],
    ['/Users/alex/Library/Application Support/FoundryVTT', '/Users/user/Library/Application Support/FoundryVTT'],
    ['C:\\Users\\Alex Smith\\AppData\\Local\\FoundryVTT', 'C:\\Users\\user\\AppData\\Local\\FoundryVTT'],
    ['C:/Users/Alex Smith/FoundryVTT/Data', 'C:/Users/user/FoundryVTT/Data'],
  ])('a home directory path loses the user name: %s', (dir, expected) => {
    const out = sanitizeString(JSON.stringify({ path: dir }));
    expect(JSON.parse(out).path).toBe(expected);
    expect(sanitizeString(out)).toBe(out);
  });

  test('a route that starts with /users is not a home directory', () => {
    const body = '{"endpoint":"/users/EXAMPLEID0000001/kick","path":"/home/user/x","dir":"worlds/home/alex/x"}';
    expect(sanitizeString(body)).toBe(body);
  });

  test('a request header that is not on the allow list is replaced', () => {
    const out = sanitizeExampleForDocs({
      request: {
        url: 'http://localhost:3010/get',
        headers: {
          'X-Admin-Token': 'Zq8xLm3vR9tKp2Wn',
          'x-foundry-password': 'Pw4kXy7zPw4kXy7z',
          'Content-Type': 'application/json',
          'Accept': 'application/json',
        },
      },
    });
    expect(JSON.stringify(out)).not.toMatch(/Zq8xLm3vR9tKp2Wn|Pw4kXy7z/);
    expect(out.request.headers['X-Admin-Token']).toBe('your-x-admin-token-here');
    expect(out.request.headers['x-foundry-password']).toBe('your-x-foundry-password-here');
    expect(out.request.headers['Content-Type']).toBe('application/json');
    expect(out.request.headers['Accept']).toBe('application/json');
    expect(sanitizeExampleForDocs(out)).toEqual(out);
  });

  test('a code sample shows the same stand-in for a header as the header list', () => {
    const header = (value: string) => ({
      request: { url: 'http://localhost:3010/get', headers: { 'X-Foundry-Url': value } },
      codeExamples: {
        curl: `curl -X GET 'http://localhost:3010/get' -H "X-Foundry-Url: ${value}"`,
        python: `headers={\n        'X-Foundry-Url': '${value}'\n    }`,
        emojicode: `Host: localhost:3010❌r❌nX-Foundry-Url: ${value}❌r❌n`,
      },
    });
    const out = sanitizeExampleForDocs(header('http://localhost:30000'));
    expect(out).toEqual(header('your-x-foundry-url-here'));
    expect(sanitizeExampleForDocs(out)).toEqual(out);
  });

  test('a URL password that holds a slash', () => {
    const out = expectGone('{"url":"redis://default:abc/def@10.0.0.5:6379"}', 'abc', 'def', 'default', '10.0.0.5');
    expect(out).toBe('{"url":"redis://example.com:6379"}');
    expect(expectGone('{"url":"https://admin:Zq8x/Lm3v@localhost:3010/x"}', 'Zq8x', 'Lm3v', 'admin'))
      .toBe('{"url":"https://localhost:3010/x"}');
    // The password starts as a port does. The host and the port after the "@" show which part is which.
    expect(expectGone('{"url":"redis://default:1234/x@10.0.0.5:6379/0"}', '1234', '10.0.0.5'))
      .toBe('{"url":"redis://example.com:6379/0"}');
  });

  test('an @ in a path is not the end of a user name and a password', () => {
    const body = '{"a":"https://localhost:3010/npm/pkg@1.2.3/x.js","b":"http://foundry:30000/modules/@scope/pkg@2/x.js",'
      + '"c":"https://github.com/x/y@v1"}';
    expect(sanitizeString(body)).toBe(body);
    // The host of the URL is the text before the port, not the text after the "@".
    expect(sanitizeString('{"a":"https://private.myhost.net:8443/npm/pkg@1.2.3/x.js"}'))
      .toBe('{"a":"https://example.com:8443/npm/pkg@1.2.3/x.js"}');
  });

  test.each(['v10', 'v9', 'v6'])('a Discord webhook URL with the API version %s', (version) => {
    const out = expectGone(
      `{"url":"https://discord.com/api/${version}/webhooks/123456789012345678/AbCdEf-token_x"}`,
      '123456789012345678', 'AbCdEf-token_x');
    expect(out).toBe(`{"url":"https://discord.com/api/${version}/webhooks/000000000000000000/your-webhook-token-here"}`);
  });

  test('a secret parameter in a URL fragment', () => {
    expect(expectGone('{"cb":"https://my.private.host/cb#access_token=abcdef123456&state=1"}', 'abcdef123456', 'private'))
      .toBe('{"cb":"https://example.com/cb#access_token=your-access-token-here&state=1"}');
    expect(expectGone('{"cb":"https://github.com/cb#state=1&id_token=abcdef123456"}', 'abcdef123456'))
      .toBe('{"cb":"https://github.com/cb#state=1&id_token=your-id-token-here"}');
    const kept = '{"a":"https://github.com/x#readme","b":"#token-list","c":"Scene.x#tokens=3"}';
    expect(sanitizeString(kept)).toBe(kept);
  });

  test('an email address with a local part of more than 64 characters', () => {
    for (const length of [64, 65, 66, 200]) {
      const local = 'x'.repeat(length - 1) + 'a';
      expect(expectGone(`{"note":"${local}@secret-host.org"}`, 'secret-host', 'xxxx'))
        .toBe('{"note":"user@example.com"}');
    }
  });

  test.each([
    ["flags = {'attachToken': 'default'}"],
    ["flags = {\"attachToken\": 'default'}"],
    ["const flags = { 'tokenName': 'Goblin', 'basalt': 'rock', 'cookieJar': 'full' };"],
    ["const flags = { attachToken: 'default', 'myCookie': 'oat', 'retoken': 'soon' };"],
  ])('a key in quotes that only ends in a sensitive word is kept: %s', (snippet) => {
    expect(sanitizeString(snippet)).toBe(snippet);
  });

  test.each([
    ["headers = {'x-foundry-password': 'Zq8xLm3vR9tKp2Wn'}"],
    ["headers: { 'X-Admin-Token': 'Zq8xLm3vR9tKp2Wn' }"],
    ["params = {'my-module.token': 'Zq8xLm3vR9tKp2Wn'}"],
    ["params = {'access_token': 'Zq8xLm3vR9tKp2Wn', 'webhookSecret': 'Zq8xLm3vR9tKp2Wn'}"],
  ])('a key in quotes with a separator before the sensitive word is replaced: %s', (snippet) => {
    expectGone(snippet, 'Zq8xLm3vR9tKp2Wn');
  });

  test('a namespaced name with a colon and a number is not a host and a port', () => {
    const body = '{"time":"core.time:12","list":["core.time:12","system.attributes.hp:10"],"ref":"dnd5e.abilities:120"}';
    expect(sanitizeString(body)).toBe(body);
  });

  test('a bare host and port with an unknown last label, under a key that names a host', () => {
    expect(expectGone('{"host":"nas.attic:8080","serverUrl":"db.cellar:5432","relay_host": "a.b.garden:99"}',
      'attic', 'cellar', 'garden'))
      .toBe('{"host":"example.com:8080","serverUrl":"example.com:5432","relay_host": "example.com:99"}');
  });
});

describe('long input', () => {
  test('a long run of letters after a quote does not stall the code sample rule', () => {
    const { sanitizeString } = sanitizer();
    for (const input of [
      '"x": "' + 'q'.repeat(20000) + '"',
      "'x': '" + 'q_'.repeat(20000) + "'",
      '"x": "' + 'a.b-'.repeat(10000) + '"',
    ]) {
      const start = Date.now();
      expect(sanitizeString(input)).toBe(input);
      expect(Date.now() - start).toBeLessThan(1000);
    }
  });

  test('a long run before an @ does not stall the email rule', () => {
    const { sanitizeString } = sanitizer();
    for (const input of ['a-'.repeat(60000) + '@', 'a@'.repeat(60000), 'ab.'.repeat(40000) + '@x']) {
      const start = Date.now();
      expect(sanitizeString(input)).toBe(input);
      expect(Date.now() - start).toBeLessThan(1000);
    }
  });

  test('a long run of schemes does not stall the URL rule', () => {
    const { sanitizeString } = sanitizer();
    const input = 'x://y:'.repeat(20000);
    const start = Date.now();
    sanitizeString(input);
    expect(Date.now() - start).toBeLessThan(1000);
  });

  test('a long run after an @ does not stall the email rule', () => {
    const { sanitizeString } = sanitizer();
    const input = 'x@' + 'a-'.repeat(60000);
    const start = Date.now();
    expect(sanitizeString(input)).toBe(input);
    expect(Date.now() - start).toBeLessThan(1000);
  });

  test('an address with many labels is still replaced', () => {
    const { sanitizeString } = sanitizer();
    expect(sanitizeString('{"email":"gm@a.b.c.d.e.mail.example.co.uk"}')).toBe('{"email":"user@example.com"}');
  });
});

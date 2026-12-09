/**
 * @description Generic journal page read/append/update endpoint tests
 * @endpoints GET /journals/{uuid}/pages, GET /journals/{uuid}/pages/{pageId},
 *            POST /journals/{uuid}/pages, PATCH /journals/{uuid}/pages/{pageId},
 *            PUT /journals/{uuid}/pages/order, DELETE /journals/{uuid}/pages/{pageId}
 *
 * Seeds a journal via POST /create, then lists/reads/creates/appends
 * pages on it. The append path is the recap-archiving use case. The last
 * tests cover a page of 150 kB and an update that names a deleted page.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { registerForCleanup } from '../../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];
const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

function req(method: any, segments: string[], body?: any, query: any[] = [{ key: 'clientId', value: '{{clientId}}' }]): ApiRequestConfig {
  return {
    url: { raw: `{{baseUrl}}/${segments.join('/')}`, host: ['{{baseUrl}}'], path: segments, query },
    method,
    header: apiHeaders,
    body: body === undefined ? undefined : { mode: 'raw', raw: JSON.stringify(body) },
  };
}

const LARGE_PAGE_CHARS = 150_000;

/**
 * 150,000 characters of complete plain paragraphs, thus the HTML cleaner of
 * Foundry has nothing to change. The label makes each text different.
 */
function largeHtml(label: string): string {
  const emptyParagraph = '<p></p>'.length;
  let html = '';
  for (let i = 0; ; i++) {
    const next = `<p>${label} line ${i} of a long session recap with plain words only</p>`;
    if (html.length + next.length + emptyParagraph >= LARGE_PAGE_CHARS) break;
    html += next;
  }
  return `${html}<p>${'x'.repeat(LARGE_PAGE_CHARS - html.length - emptyParagraph)}</p>`;
}

function pageUuid(journalUuid: string, pageId: string): string {
  return `${journalUuid}.JournalEntryPage.${pageId}`;
}

async function readPageContent(journalUuid: string, pageId: string): Promise<string> {
  const got = await makeRequest(replaceVariables(req('GET', ['journals', journalUuid, 'pages', pageId], undefined), testVariables));
  expect(got.status).toBe(200);
  return got.data.page.content;
}

async function listPageIds(journalUuid: string): Promise<string[]> {
  const list = await makeRequest(replaceVariables(req('GET', ['journals', journalUuid, 'pages'], undefined), testVariables));
  expect(list.status).toBe(200);
  return list.data.pages.map((p: any) => p.id);
}

/** Compares two long texts. A failure shows the lengths and the first difference, not 150 kB of text. */
function expectLargeText(received: unknown, expected: string): void {
  expect(typeof received).toBe('string');
  const got = received as string;
  let at = 0;
  while (at < got.length && at < expected.length && got[at] === expected[at]) at++;
  const same = got.length === expected.length && at === expected.length;
  expect({ same, length: got.length, firstDifference: same ? '' : got.slice(Math.max(0, at - 20), at + 40) })
    .toEqual({ same: true, length: expected.length, firstDifference: '' });
}

describe('Journal Pages', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      saveExamples(capturedExamples, path.join(__dirname, '../../../docs/examples/journal-page-examples.json'));
    }
  });

  forEachVersion((version, getClientId) => {
    let journalUuid: string;
    let firstPageId: string;
    let newPageId: string;

    describe(`journal pages (v${version})`, () => {
      test('seeds a journal to operate on', async () => {
        setVariable('clientId', getClientId());
        const created = await makeRequest(replaceVariables(
          req('POST', ['create'], { entityType: 'JournalEntry', data: { name: 'test-journal-pages' } }), testVariables));
        expect(created.status).toBe(200);
        journalUuid = created.data.uuid ?? created.data.entity?.uuid;
        registerForCleanup(version, journalUuid);

        // A fresh JournalEntry has no pages, so add the one the rest of the
        // suite reads, appends to and reorders.
        const page = await makeRequest(replaceVariables(
          req('POST', ['journals', journalUuid, 'pages'], { name: 'Seed', content: '<p>seed</p>' }), testVariables));
        expect(page.status).toBe(200);
        firstPageId = page.data.pageId;
      }, 30000);

      test('GET pages lists the seeded page with a text preview', async () => {
        const captured = await captureExample(
          req('GET', ['journals', journalUuid, 'pages'], undefined), testVariables, '/journals/{uuid}/pages - list');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        expect(captured.response.data.pages.length).toBeGreaterThanOrEqual(1);
        const page = captured.response.data.pages.find((p: any) => p.id === firstPageId);
        expect(page).toBeDefined();
        expect(page.textPreview).not.toContain('<');
      }, 30000);

      test('POST creates a text page and GET returns its HTML body', async () => {
        const created = await captureExample(
          req('POST', ['journals', journalUuid, 'pages'], { name: 'Session 1 Recap', content: '<p>The party <b>survived</b>.</p>' }),
          testVariables, '/journals/{uuid}/pages - create');
        capturedExamples.push(created);
        expect(created.response.status).toBe(200);
        newPageId = created.response.data.pageId;
        expect(newPageId).toBeTruthy();

        const got = await makeRequest(replaceVariables(req('GET', ['journals', journalUuid, 'pages', newPageId], undefined), testVariables));
        expect(got.status).toBe(200);
        expect(got.data.page.content).toContain('<b>survived</b>');
      }, 30000);

      test('PATCH append concatenates onto the existing body', async () => {
        const captured = await captureExample(
          req('PATCH', ['journals', journalUuid, 'pages', newPageId], { content: '<p>Then they rested.</p>', mode: 'append' }),
          testVariables, '/journals/{uuid}/pages/{pageId} - append');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        expect(captured.response.data.mode).toBe('append');
        expect(captured.response.data.page.content).toContain('survived');
        expect(captured.response.data.page.content).toContain('Then they rested');
      }, 30000);

      test('PATCH replace overwrites and can rename', async () => {
        const res = await makeRequest(replaceVariables(
          req('PATCH', ['journals', journalUuid, 'pages', newPageId], { name: 'Renamed', content: '<p>fresh</p>' }), testVariables));
        expect(res.status).toBe(200);
        expect(res.data.page.name).toBe('Renamed');
        expect(res.data.page.content).toBe('<p>fresh</p>');
      }, 30000);

      test('PUT pages/order applies the given order', async () => {
        const captured = await captureExample(
          req('PUT', ['journals', journalUuid, 'pages', 'order'], { pageIds: [newPageId, firstPageId] }),
          testVariables, '/journals/{uuid}/pages/order - reorder');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        expect(captured.response.data.reordered).toBe(2);
        expect(captured.response.data.order.map((p: any) => p.id)).toEqual([newPageId, firstPageId]);
        expect(captured.response.data.unchanged).toEqual([]);

        const list = await makeRequest(replaceVariables(
          req('GET', ['journals', journalUuid, 'pages'], undefined), testVariables));
        expect(list.status).toBe(200);
        expect(list.data.pages.map((p: any) => p.id)).toEqual([newPageId, firstPageId]);
      }, 30000);

      test('PUT pages/order rejects an unknown page id without reordering', async () => {
        const res = await makeRequest(replaceVariables(
          req('PUT', ['journals', journalUuid, 'pages', 'order'], { pageIds: ['nope', firstPageId] }), testVariables));
        expect(res.status).toBe(400);
        expect(JSON.stringify(res.data)).toMatch(/Page not found/);

        const list = await makeRequest(replaceVariables(
          req('GET', ['journals', journalUuid, 'pages'], undefined), testVariables));
        expect(list.data.pages.map((p: any) => p.id)).toEqual([newPageId, firstPageId]);
      }, 30000);

      test('400 for an unknown page id', async () => {
        const badPage = await makeRequest(replaceVariables(
          req('GET', ['journals', journalUuid, 'pages', 'nope'], undefined), testVariables));
        expect(badPage.status).toBe(400);
        expect(JSON.stringify(badPage.data)).toMatch(/Page not found/);
      }, 30000);

      // These requests use makeRequest, not captureExample: a captured example
      // would put 150 kB of text into the generated docs.
      test('a text page of 150 kB survives create, PATCH and PUT /update', async () => {
        const created = await makeRequest(replaceVariables(
          req('POST', ['journals', journalUuid, 'pages'], { name: 'Large page', content: largeHtml('create') }), testVariables));
        expect(created.status).toBe(200);
        const largePageId: string = created.data.pageId;
        expect(largePageId).toBeTruthy();
        expectLargeText(await readPageContent(journalUuid, largePageId), largeHtml('create'));

        const patched = await makeRequest(replaceVariables(
          req('PATCH', ['journals', journalUuid, 'pages', largePageId], { content: largeHtml('patch') }), testVariables));
        expect(patched.status).toBe(200);
        expectLargeText(await readPageContent(journalUuid, largePageId), largeHtml('patch'));

        const updated = await makeRequest(replaceVariables(
          req('PUT', ['update'], { data: { 'text.content': largeHtml('update') } },
            [{ key: 'clientId', value: '{{clientId}}' }, { key: 'uuid', value: pageUuid(journalUuid, largePageId) }]),
          testVariables));
        expect(updated.status).toBe(200);
        expectLargeText(await readPageContent(journalUuid, largePageId), largeHtml('update'));
      }, 120000);

      test('an update that names a deleted page fails and makes no page', async () => {
        const created = await makeRequest(replaceVariables(
          req('POST', ['journals', journalUuid, 'pages'], { name: 'Deleted page', content: '<p>gone</p>' }), testVariables));
        expect(created.status).toBe(200);
        const deletedPageId: string = created.data.pageId;

        const before = await listPageIds(journalUuid);
        expect(before).toContain(deletedPageId);

        const deleted = await makeRequest(replaceVariables(
          req('DELETE', ['journals', journalUuid, 'pages', deletedPageId], undefined), testVariables));
        expect(deleted.status).toBe(200);
        expect(deleted.data.deleted).toBe(true);
        const afterDelete = before.filter((id) => id !== deletedPageId);
        expect(await listPageIds(journalUuid)).toEqual(afterDelete);

        // The page route finds no page. The relay gives 400 for each error of
        // the module, a document that is not found included.
        const patched = await makeRequest(replaceVariables(
          req('PATCH', ['journals', journalUuid, 'pages', deletedPageId], { name: 'Back again', content: '<p>back</p>' }), testVariables));
        expect(patched.status).toBe(400);
        expect(JSON.stringify(patched.data)).toMatch(/Page not found/);

        // PUT /update with the UUID of the page finds no document.
        const updated = await makeRequest(replaceVariables(
          req('PUT', ['update'], { data: { name: 'Back again', 'text.content': '<p>back</p>' } },
            [{ key: 'clientId', value: '{{clientId}}' }, { key: 'uuid', value: pageUuid(journalUuid, deletedPageId) }]),
          testVariables));
        expect(updated.status).toBe(400);
        expect(JSON.stringify(updated.data)).toMatch(/Entity not found/);

        const list = await makeRequest(replaceVariables(
          req('GET', ['journals', journalUuid, 'pages'], undefined), testVariables));
        expect(list.status).toBe(200);
        expect(list.data.pages.map((p: any) => p.id)).toEqual(afterDelete);
        expect(list.data.pages.some((p: any) => p.name === 'Back again')).toBe(false);
      }, 60000);

      // The reported case. `PUT /update` on the journal gives `data` to Foundry,
      // and Foundry makes each page of `data.pages` that the journal does not
      // have. Thus the ID of a deleted page makes a new page with that ID. This
      // is the same on Foundry 12, 13 and 14, and the docs of the route say so.
      test('PUT /update on the journal with the ID of a deleted page makes that page again and keeps the other pages', async () => {
        const created = await makeRequest(replaceVariables(
          req('POST', ['journals', journalUuid, 'pages'], { name: 'Deleted page 2', content: '<p>gone</p>' }), testVariables));
        expect(created.status).toBe(200);
        const deletedPageId: string = created.data.pageId;
        const deleted = await makeRequest(replaceVariables(
          req('DELETE', ['journals', journalUuid, 'pages', deletedPageId], undefined), testVariables));
        expect(deleted.status).toBe(200);
        const others = await listPageIds(journalUuid);
        expect(others).not.toContain(deletedPageId);

        const updated = await makeRequest(replaceVariables(
          req('PUT', ['update'],
            { data: { pages: [{ _id: deletedPageId, name: 'Back by update', type: 'text', text: { content: '<p>back</p>' } }] } },
            [{ key: 'clientId', value: '{{clientId}}' }, { key: 'uuid', value: journalUuid }]),
          testVariables));
        expect(updated.status).toBe(200);

        const list = await makeRequest(replaceVariables(
          req('GET', ['journals', journalUuid, 'pages'], undefined), testVariables));
        expect(list.status).toBe(200);
        const ids: string[] = list.data.pages.map((p: any) => p.id);
        expect(new Set(ids).size).toBe(ids.length);
        expect(ids.filter((id) => id !== deletedPageId)).toEqual(others);

        const back = list.data.pages.filter((p: any) => p.id === deletedPageId);
        expect(back).toHaveLength(1);
        expect(back[0].name).toBe('Back by update');
      }, 60000);
    });
  });
});

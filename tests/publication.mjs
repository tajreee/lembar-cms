import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import http from 'node:http';
import https from 'node:https';
import { parseArgs } from 'node:util';

async function readWithFetch(url) {
  const response = await fetch(url, { redirect: 'manual', signal: AbortSignal.timeout(10000) });
  return { status: response.status, cache: response.headers.get('cache-control'), origin: response.headers.get('access-control-allow-origin'), body: await response.text() };
}

function readWithHttp(url) {
  const client = url.protocol === 'https:' ? https : http;
  return new Promise((resolve, reject) => {
    const request = client.get(url, { signal: AbortSignal.timeout(10000) }, (response) => {
      const chunks = [];
      response.on('data', (chunk) => chunks.push(chunk));
      response.on('error', reject);
      response.on('end', () => resolve({
        status: response.statusCode,
        cache: response.headers['cache-control'],
        origin: response.headers['access-control-allow-origin'],
        body: Buffer.concat(chunks).toString('utf8'),
      }));
    });
    request.on('error', reject);
  });
}

const { values } = parseArgs({ options: {
  base: { type: 'string' }, id: { type: 'string' }, status: { type: 'string' },
  title: { type: 'string' }, markdown: { type: 'string' },
} });
assert(values.base && /^[1-9]\d*$/.test(values.id) && ['draft', 'publish'].includes(values.status),
  'Gunakan --base URL --id ID --status draft|publish');
const id = Number(values.id);
assert(Number.isSafeInteger(id), 'ID harus berupa bilangan bulat aman');
const listURL = new URL('/api/articles', values.base);
const detailURL = new URL(listURL.pathname + '/' + id, listURL);
let expected;
if (values.status === 'publish') {
  assert(values.title && values.markdown, 'Untuk artikel terbit, sertakan --title dan --markdown FILE');
  expected = { id, title: values.title, body_md: await readFile(values.markdown, 'utf8') };
}

for (const read of [readWithFetch, readWithHttp]) {
  const [list, detail] = await Promise.all([read(listURL), read(detailURL)]);
  for (const response of [list, detail]) {
    assert.equal(response.origin, '*');
    assert.match(response.cache ?? '', /(?:^|,)\s*no-store\s*(?:,|$)/i);
  }
  assert.equal(list.status, 200);
  const matches = JSON.parse(list.body).filter((article) => article.id === id);
  if (expected) {
    assert.equal(matches.length, 1);
    assert.equal(matches[0].title, expected.title);
    assert.equal(detail.status, 200);
    const { cover, body_md, ...metadata } = JSON.parse(detail.body);
    assert.deepEqual({ id: metadata.id, title: metadata.title, body_md }, expected);
    assert.equal(metadata.status, undefined);
    const { cover: listCover, ...listed } = matches[0];
    assert.deepEqual(listed, metadata);
    assert.equal(listCover, cover);
    const bySlug = await read(new URL(listURL.pathname + '/' + metadata.slug, listURL));
    assert.equal(bySlug.status, 200);
    assert.equal(bySlug.body, detail.body);
    if (cover !== undefined) {
      assert.equal(cover, detailURL.pathname + '/cover');
      const response = await read(new URL(cover, detailURL));
      assert.equal(response.status, 200);
      assert.equal(response.cache, 'no-store');
      assert(response.body.length > 0);
    }
  } else {
    assert.deepEqual(matches, []);
    assert.equal(detail.status, 404);
    assert.equal((await read(new URL(detailURL.pathname + '/cover', detailURL))).status, 404);
  }
}
console.log('Kedua klien membaca keadaan yang diharapkan.');

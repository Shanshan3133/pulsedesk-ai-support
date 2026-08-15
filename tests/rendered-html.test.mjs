import assert from "node:assert/strict";
import test from "node:test";

async function render() {
  const workerUrl = new URL("../dist/server/index.js", import.meta.url);
  workerUrl.searchParams.set("test", `${process.pid}-${Date.now()}`);
  const { default: worker } = await import(workerUrl.href);
  return worker.fetch(
    new Request("http://localhost/", { headers: { accept: "text/html", host: "localhost" } }),
    { ASSETS: { fetch: async () => new Response("Not found", { status: 404 }) } },
    { waitUntil() {}, passThroughOnException() {} },
  );
}

test("server-renders the PulseDesk support workspace", async () => {
  const response = await render();
  assert.equal(response.status, 200);
  assert.match(response.headers.get("content-type") ?? "", /^text\/html\b/i);
  const html = await response.text();
  assert.match(html, /<title>PulseDesk — AI Support Operations<\/title>/i);
  assert.match(html, /Priority inbox/);
  assert.match(html, /Production API returning 503 errors/);
  assert.match(html, /AI analysis/);
  assert.match(html, /Suggested reply/);
  assert.doesNotMatch(html, /codex-preview|SkeletonPreview|react-loading-skeleton/);
});

test("emits product-specific social metadata", async () => {
  const response = await render();
  const html = await response.text();
  assert.match(html, /property="og:title" content="PulseDesk — AI Support Operations"/);
  assert.match(html, /property="og:image" content="http:\/\/localhost\/og.png"/);
  assert.match(html, /name="twitter:card" content="summary_large_image"/);
});

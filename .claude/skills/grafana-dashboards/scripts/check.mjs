// Load dashboards in a local Grafana and report broken or empty panels, with a
// screenshot of every panel at each viewport width, and how long each panel's
// queries took and how many series they returned.
//
// Usage (from the repo root, with the dashboards rig running):
//   node .claude/skills/grafana-dashboards/scripts/check.mjs [uid ...]
//
// Environment:
//   GRAFANA  Grafana URL (default http://127.0.0.1:3000). Anonymous access only.
//   WIDTHS   comma-separated viewport widths (default 1440,1920).
//   HOSTS    comma-separated oxide_host values to check (default: all).
//   RANGE    Grafana time range (default now-6h).
//   OUT      output directory (default ./dashboard-check).
import { chromium } from "@playwright/test";
import fs from "fs";
import path from "path";

const base = process.env.GRAFANA || "http://127.0.0.1:3000";
const widths = (process.env.WIDTHS || "1440,1920").split(",").map(Number);
const onlyHosts = process.env.HOSTS?.split(",");
const range = process.env.RANGE || "now-6h";
const out = process.env.OUT || "dashboard-check";
fs.mkdirSync(out, { recursive: true });

const api = async (p) => {
  const r = await fetch(base + p, { signal: AbortSignal.timeout(30000) });
  if (!r.ok) throw new Error(`${p}: ${r.status}`);
  return r.json();
};

let uids = process.argv.slice(2);
if (uids.length === 0) {
  uids = (await api("/api/search?type=dash-db")).map((d) => d.uid);
}

const browser = await chromium.launch();
const results = [];
for (const uid of uids) {
  const dash = (await api(`/api/dashboards/uid/${uid}`)).dashboard;
  const vars = dash.templating?.list ?? [];
  // Panel id -> title (prefixed with its row's title) and type.
  const info = {};
  let row = "";
  for (const p of dash.panels ?? []) {
    if (p.type === "row") {
      row = p.title;
      for (const c of p.panels ?? []) info[c.id] = { title: `${row} / ${c.title}`, type: c.type };
    } else {
      info[p.id] = { title: row ? `${row} / ${p.title}` : p.title, type: p.type };
    }
  }
  let hosts = [null];
  if (vars.some((v) => v.name === "oxide_host")) {
    const ds = vars.find((v) => v.type === "datasource")?.query || "prometheus";
    const p =
      ds === "loki"
        ? "/api/datasources/uid/loki/resources/label/oxide_host/values"
        : "/api/datasources/uid/prometheus/resources/api/v1/label/oxide_host/values";
    hosts = (await api(p)).data.filter((h) => !onlyHosts || onlyHosts.includes(h));
  }
  for (const host of hosts) {
    for (const width of widths) {
      // A tall viewport makes Grafana render every panel; the width is what
      // decides truncation, so screenshots use each width.
      const page = await browser.newPage({ viewport: { width, height: 6000 } });
      const queryErrors = [];
      const queries = [];
      const started = new Map();
      page.on("request", (r) => {
        if (r.url().includes("/api/ds/query")) started.set(r, Date.now());
      });
      page.on("response", async (r) => {
        if (!r.url().includes("/api/ds/query")) return;
        const secs = (Date.now() - started.get(r.request())) / 1000;
        const body = await r.json().catch(() => null);
        if (r.status() >= 400) queryErrors.push(`${r.status()} ${JSON.stringify(body).slice(0, 300)}`);
        // requestId is the panel id followed by the query's refId, e.g. "12A".
        for (const q of r.request().postDataJSON()?.queries ?? []) {
          const m = String(q.requestId ?? "").match(/^(\d+)([A-Z]+)$/);
          queries.push({
            panel: (m && info[m[1]]?.title) ?? q.requestId,
            type: m && info[m[1]]?.type,
            refId: q.refId,
            secs,
            series: body?.results?.[q.refId]?.frames?.length ?? 0,
          });
        }
      });
      const q = new URLSearchParams({ from: range, to: "now" });
      if (host) q.set("var-oxide_host", host);
      await page.goto(`${base}/d/${uid}?${q}`, { waitUntil: "load", timeout: 60000 });
      for (const b of await page.locator('button[aria-expanded="false"]').all()) {
        await b.click().catch(() => {});
      }
      await page.waitForTimeout(4000);
      await page
        .waitForFunction(() => !document.querySelector('[aria-label="Panel loading bar"]'), null, {
          timeout: 120000,
        })
        .catch(() => {});
      await page.waitForTimeout(2000);

      const name = `${uid}${host ? "_" + host.replace(/[^a-z0-9]+/gi, "-") : ""}_${width}`;
      const dir = path.join(out, name);
      fs.mkdirSync(dir, { recursive: true });
      const panels = [];
      const els = await page.locator("[data-viz-panel-key]").all();
      for (const [i, el] of els.entries()) {
        const info = await el.evaluate((e) => ({
          title: e.querySelector("h2")?.textContent?.trim() ?? "",
          error: e.querySelector('[data-testid="data-testid Panel status error"]')?.getAttribute("aria-label") ?? null,
          noData: /\bNo data\b/.test(e.innerText),
          loading: !!e.querySelector('[aria-label="Panel loading bar"]'),
        }));
        if (!info.title) continue;
        const file = path.join(dir, `${String(i).padStart(2, "0")}-${info.title.replace(/[^a-z0-9]+/gi, "-")}.png`);
        await el.screenshot({ path: file }).catch(() => {});
        panels.push({ ...info, screenshot: file });
      }
      results.push({ uid, host, width, queryErrors, queries, panels });
      await page.close();
    }
  }
}
await browser.close();

fs.writeFileSync(path.join(out, "results.json"), JSON.stringify(results, null, 1));
for (const r of results) {
  const bad = r.panels.filter((p) => p.error || p.noData || p.loading);
  console.log(`${r.uid} @ ${r.host ?? "-"} (${r.width}px): ${r.panels.length} panels, ${bad.length} flagged, ${r.queryErrors.length} query errors`);
  for (const p of bad) {
    console.log(`  - ${p.title}: ${p.error ? "error: " + p.error : p.noData ? "no data" : "still loading"}`);
  }
  for (const e of r.queryErrors) console.log(`  ! ${e}`);
  // Only once per dashboard and host: queries don't depend on the width.
  if (r.width !== widths[0]) continue;
  // Slow queries, and time series with more lines than anyone can read.
  // Heatmaps have a series per bucket, and tables are meant to be scanned.
  for (const q of r.queries.filter((q) => q.secs > 5 || (q.type === "timeseries" && q.series > 30))) {
    console.log(`  ~ ${q.panel} [${q.refId}]: ${q.series} series, ${q.secs.toFixed(1)}s`);
  }
}
console.log(`Screenshots and results.json in ${out}/`);

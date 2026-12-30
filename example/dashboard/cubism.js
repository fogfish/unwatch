//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// A page in the style of Cubism: many rows of horizon charts over one time axis,
// and a rule that reads all of them at one moment. It shows either every metric of
// one database or one metric of every database, and a click on a name turns the
// one view into the other. The last column links to the dashboard of uplot.html.
(() => {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const { trim, compact, millis, bytes, perSecond, span, clock, day, timeAxis } = Format;
  const colors = (name) => getComputedStyle(document.documentElement).getPropertyValue(name).trim().split(/\s+/);
  const HOUR = 3600, DAY = 86400;
  const RANGES = { "1h": HOUR, "6h": 6 * HOUR, "24h": DAY, "7d": 7 * DAY, "30d": 30 * DAY, "400d": 400 * DAY };
  const percent = (x) => trim(x * 100, 2) + "%";

  // ---- metrics, each a list of points out of one snapshot
  const of = (name, func) => (snap) => snap.series.find((s) => s.urn === "urn:gateway:" + name && s.func === func);
  const plain = (name, func) => (snap) => of(name, func)(snap)?.values ?? null;
  const add = (lists) => lists[0].map((_, i) => lists.reduce((sum, list) => sum + list[i], 0));
  const calls = (snap) => add(Mock.OPERATIONS.map((n) => plain("requests:" + n, "rate")(snap)));
  const failed = (snap) => add(Mock.CODES.map((n) => plain("failures:" + n, "sum")(snap)));

  const METRICS = [
    { id: "requests", panel: "traffic", format: perSecond, values: calls },
    ...Mock.OPERATIONS.map((n) => ({ id: "requests:" + n, panel: "traffic", op: n, format: perSecond, values: plain("requests:" + n, "rate") })),
    { id: "failure rate", panel: "failures", format: percent, values: (snap) => {
      const all = calls(snap), bad = failed(snap);
      return all.map((rate, i) => (rate ? Math.min(1, bad[i] / (rate * snap.step)) : null));
    } },
    ...Mock.CODES.map((n) => ({ id: "failures:" + n, panel: "failures", format: compact, values: plain("failures:" + n, "sum") })),
    ...Mock.OPERATIONS.flatMap((n) => [["p50", 2], ["p99", 100]].map(([func, enough]) => ({
      id: `latency:${n} ${func}`, panel: "latency", op: n, ratios: true, format: millis, values: plain("latency:" + n, func),
      count: (snap) => of("latency:" + n, func)(snap).count, enough,
    }))),
    { id: "connections", panel: "connections", format: compact, values: plain("connections", "last") },
    { id: "storage", panel: "storage", format: bytes, values: plain("storage", "last"), level: true },
  ];

  const state = { view: "database", db: Mock.DATABASES[0], metric: "requests", range: "6h", zoom: null,
    bands: 4, before: 0, shared: false, log: false, theme: "", to: Mock.NOW };
  let rows = [], shown = null, rule = null, replay = null;
  let extents = new Map(); // kept while a replay runs, so that the colors do not jump

  // ---- data
  function fetchRows() {
    const to = state.zoom ? state.zoom[1] : state.to;
    const length = state.zoom ? state.zoom[1] - state.zoom[0] : RANGES[state.range];
    const from = to - length, before = state.before;
    const dbs = state.view === "database" ? [state.db] : Mock.DATABASES;
    const metrics = state.view === "database" ? METRICS : METRICS.filter((m) => m.id === state.metric);

    // One read covers the past to compare with as well. Two reads could come from
    // two archives, and then their steps would differ.
    let points = Math.max(60, Math.floor(plotWidth() * (length + before) / length)), snaps;
    do {
      snaps = dbs.map((db) => Mock.fetchAll({ db, from: from - before, to, points }));
      points *= 2;
    } while (before % snaps[0].step !== 0);

    const { time, step } = snaps[0], shift = before / step;
    const expired = time.map((t) => t + step <= Mock.NOW - 400 * DAY);
    rows = snaps.flatMap((snap, i) => metrics.map((metric) => {
      const values = metric.values(snap)?.map((v, k) => (expired[k] ? null : v));
      if (!values) return null;
      const count = metric.count?.(snap);
      return {
        id: dbs[i] + " " + metric.id, name: state.view === "database" ? metric.id : dbs[i], db: dbs[i], metric, values,
        change: before ? values.map((v, k) => ratio(v, values[k - shift])) : null,
        weak: (k) => Boolean(count && count[k] < metric.enough),
      };
    }).filter(Boolean));
    shown = { from, to, step, time, before, first: (from - time[0]) / step, last: (to - time[0]) / step };
  }

  // ratio is a power of two: 1 is twice as much as before, and -1 half as much.
  function ratio(now, then) {
    if (now === null || then === null || then === undefined) return null;
    if (now === then) return 0;
    return Math.max(-2, Math.min(2, Math.log2(now / then)));
  }

  const isLog = (row) => state.log && !state.before && Boolean(row.metric.ratios);

  function extentOf(row) {
    const seen = row.values.slice(Math.floor(shown.first)).filter((v) => v !== null);
    const least = Math.min(...seen, Infinity);
    let low = row.metric.level ? least : 0, high = Math.max(...seen, -Infinity);
    // A logarithmic scale has no zero. It starts at 10 ms, or at 1 ms if it must.
    if (isLog(row)) low = least < 10 ? 1 : 10;
    const old = extents.get(row.id);
    if (old) { low = Math.min(low, old.low); high = Math.max(high, old.high); }
    const extent = { low, high };
    extents.set(row.id, extent);
    return extent;
  }

  // ---- drawing
  const plotWidth = () => $("axis").clientWidth;
  // A theme has four colors. Eight bands take mixtures of its neighbours as well.
  const PICKS = { 1: [1], 2: [0, 2], 3: [0, 1, 3], 4: [0, 1, 2, 3], 8: [0, 1, 2, 3, 4, 5, 6, 7].map((i) => (i * 3) / 7) };
  const pick = (ramp) => PICKS[state.bands].map((at) => mix(ramp[Math.floor(at)], ramp[Math.ceil(at)], at % 1));
  function mix(a, b, share) {
    const part = (color, i) => parseInt(color.slice(i, i + 2), 16);
    return "#" + [1, 3, 5].map((i) => Math.round(part(a, i) + (part(b, i) - part(a, i)) * share).toString(16).padStart(2, "0")).join("");
  }

  function draw() {
    if (state.theme) document.documentElement.dataset.theme = state.theme;
    else delete document.documentElement.dataset.theme;
    history.replaceState(null, "", "#" + address());
    fetchRows();
    const above = pick(colors("--more")), below = pick(colors("--less")), hatch = colors("--hatch")[0];
    const ranges = rows.map(extentOf);
    const shared = state.view === "metric" && state.shared && !state.before && {
      low: Math.min(...ranges.map((r) => r.low)), high: Math.max(...ranges.map((r) => r.high)) };

    if ($("rows").children.length !== rows.length)
      $("rows").innerHTML = rows.map(() => `<div class="row"><button></button><small></small><canvas role="img"></canvas><output></output><a>charts</a></div>`).join("");
    rows.forEach((row, i) => {
      const [button, scale, canvas, , link] = $("rows").children[i].children;
      const { low, high } = shared || ranges[i], f = row.metric.format;
      const known = Number.isFinite(high), log = isLog(row);
      button.textContent = row.name;
      button.title = state.view === "database" ? "Compare this metric across all databases" : "Show all metrics of this database";
      scale.textContent = row.change ? "¼× to 4×" : !known ? "no data" : log ? `${f(low)} to ${f(high)}, log` : row.metric.level ? `${f(low)} to ${f(high)}` : `0 to ${f(high)}`;
      canvas.setAttribute("aria-label", `${row.name}, ${scale.textContent}`);
      link.href = addressOf(row);
      link.setAttribute("aria-label", `Charts of ${row.metric.id} of ${row.db}`);
      Horizon.draw(canvas, {
        values: row.change ?? (log ? row.values.map((v) => v === null ? null : Math.max(0, Math.log(v / low))) : row.values), from: shown.first, to: shown.last,
        low: row.change || log || !known ? 0 : low, high: row.change ? 2 : !known ? 1 : log ? Math.log(high / low) : high, above, below, hatch,
        faint: (k) => row.weak(k) || shown.time[k] + shown.step > Mock.NOW,
      });
    });
    drawAxis();
    drawControls(above, below);
    readRule();
  }

  // ---- addresses: that of this page keeps its state, so that a link can come back
  const KEPT = { view: String, db: String, metric: String, range: String, theme: String, bands: Number, before: Number };
  function address() {
    const query = new URLSearchParams();
    for (const key of Object.keys(KEPT)) if (state[key] !== "") query.set(key, state[key]);
    if (state.shared) query.set("shared", "1");
    if (state.log) query.set("log", "1");
    if (state.zoom) { query.set("from", Math.floor(state.zoom[0])); query.set("to", Math.ceil(state.zoom[1])); }
    return query.toString();
  }
  function readAddress() {
    const query = new URLSearchParams(location.hash.slice(1));
    const allowed = {
      view: ["database", "metric"], db: Mock.DATABASES, metric: METRICS.map((m) => m.id), range: Object.keys(RANGES),
      theme: [...$("theme").options].map((o) => o.value), bands: [1, 2, 3, 4, 8], before: [0, DAY, 7 * DAY],
    };
    for (const [key, type] of Object.entries(KEPT)) {
      if (query.has(key) && allowed[key].includes(type(query.get(key)))) state[key] = type(query.get(key));
    }
    state.shared = query.get("shared") === "1";
    const [from, to] = [Number(query.get("from")), Number(query.get("to"))];
    if (from > Mock.NOW - 400 * DAY && to <= Mock.NOW && to - from >= 300) state.zoom = [from, to];
    for (const key of ["theme", "bands", "before"]) $(key).value = state[key];
    $("shared").checked = state.shared;
    state.log = query.get("log") === "1";
    $("log").checked = state.log;
  }

  // addressOf is the dashboard of a row: its database, its panel and the same time.
  // The dashboard has only a light and a dark theme.
  function addressOf(row) {
    const query = new URLSearchParams({ db: row.db, panel: row.metric.panel });
    if (row.metric.op) query.set("op", row.metric.op);
    if (state.zoom || state.to !== Mock.NOW) {
      query.set("from", Math.floor(shown.from));
      query.set("to", Math.min(Mock.NOW, Math.ceil(shown.to)));
    } else query.set("range", state.range);
    if (state.theme) query.set("theme", getComputedStyle(document.documentElement).colorScheme);
    query.set("back", address());
    return "uplot.html#" + query;
  }

  function drawAxis() {
    const axis = timeAxis(shown.from, shown.to, plotWidth());
    $("axis").innerHTML = axis.ticks.map((t) => {
      const x = ((t - shown.from) / (shown.to - shown.from)) * 100;
      return x < 2 || x > 97 ? "" : `<span style="left:${x}%">${axis.format(t)}</span>`;
    }).join("");
  }

  function drawControls(above, below) {
    const byDatabase = state.view === "database";
    $("db").value = state.db;
    $("metric").value = state.metric;
    $("db").hidden = !byDatabase;
    $("metric").hidden = byDatabase;
    $("sharing").hidden = byDatabase || Boolean(state.before);
    $("logging").hidden = Boolean(state.before) || !rows.some((row) => row.metric.ratios);
    $("reset").hidden = !state.zoom;
    $("replay").textContent = replay ? "Stop" : "Replay";
    for (const [id, value] of [["views", state.view], ["ranges", state.zoom ? "" : state.range]])
      for (const b of $(id).children) b.setAttribute("aria-pressed", String(b.value === value));
    $("status").textContent = `one interval is ${span(shown.step)}`;
    const swatches = (list) => list.map((c) => `<i style="background:${c}"></i>`).join("");
    $("legend").innerHTML = (state.before
      ? `<span>lower than before ${swatches(below.toReversed())}${swatches(above)} higher</span>`
      : `<span>low ${swatches(above)} high, ${!byDatabase && state.shared ? "in one scale for all rows" : "in the scale of each row"}</span>`) +
      `<span><i class="hatch"></i> unknown</span><span><i style="background:${above[1] ?? above[0]};opacity:.45"></i> pale: few samples or incomplete</span>`;
  }

  // ---- the rule: all values at one moment
  function describe(row, k) {
    const f = row.metric.format, value = row.values[k];
    if (value === null || value === undefined) return "unknown";
    if (!row.change) return f(value);
    const change = row.change[k];
    if (change === null) return f(value) + " · ?";
    const then = row.values[k - shown.before / shown.step];
    return f(value) + (then === 0 ? (value === 0 ? " · 1×" : " · from 0") : ` · ${trim(value / then, 2)}×`);
  }

  function readRule() {
    const { from, to, step, time } = shown;
    const latest = time.findLastIndex((t) => t + step <= Mock.NOW); // the last complete interval
    const k = rule === null ? latest : Math.max(Math.floor(shown.first), Math.min(time.length - 1, Math.floor((rule - time[0]) / step)));
    rows.forEach((row, i) => { $("rows").children[i].querySelector("output").textContent = describe(row, k); });
    const active = rule !== null && rule >= from && rule <= to;
    $("rule").hidden = !active;
    $("rule").style.left = ((rule - from) / (to - from)) * 100 + "%";
    $("moment").textContent = (active ? "" : "latest ") + day(time[k]) + (step < DAY ? " " + clock(time[k]) : "");
  }

  function timeAt(event) {
    const box = $("axis").getBoundingClientRect();
    const share = Math.max(0, Math.min(1, (event.clientX - box.left) / box.width));
    return shown.from + share * (shown.to - shown.from);
  }

  // ---- controls
  function change(next) {
    if (!("to" in next)) stop();
    Object.assign(state, next);
    draw();
  }
  function stop() {
    clearInterval(replay);
    replay = null;
    state.to = Mock.NOW;
    extents = new Map();
  }
  // A replay moves the window from one length ago to the present, as it would
  // have moved live.
  function toggleReplay() {
    if (replay) { change({}); return; }
    change({ zoom: null });
    const length = RANGES[state.range], ticks = 120;
    draw(); // the scale of the end, before the start
    let tick = 0;
    replay = setInterval(() => {
      tick += 1;
      if (tick > ticks) { change({}); return; }
      change({ to: Mock.NOW - length * (1 - tick / ticks) });
    }, 80);
    change({ to: Mock.NOW - length });
  }

  $("db").innerHTML = Mock.DATABASES.map((d) => `<option>${d}</option>`).join("");
  $("metric").innerHTML = METRICS.map((m) => `<option>${m.id}</option>`).join("");
  $("ranges").innerHTML = Object.keys(RANGES).map((r) => `<button value="${r}">${r}</button>`).join("");
  $("db").onchange = (e) => change({ db: e.target.value });
  $("metric").onchange = (e) => change({ metric: e.target.value });
  $("before").onchange = (e) => change({ before: Number(e.target.value) });
  $("bands").onchange = (e) => change({ bands: Number(e.target.value) });
  $("shared").onchange = (e) => change({ shared: e.target.checked });
  $("log").onchange = (e) => change({ log: e.target.checked });
  $("views").onclick = (e) => { if (e.target.value) change({ view: e.target.value }); };
  $("ranges").onclick = (e) => { if (e.target.value) change({ range: e.target.value, zoom: null }); };
  $("reset").onclick = () => change({ zoom: null });
  $("replay").onclick = toggleReplay;
  $("rows").addEventListener("click", (e) => {
    if (e.target.tagName !== "BUTTON") return;
    const row = rows[[...$("rows").children].indexOf(e.target.parentElement)];
    change(state.view === "database" ? { view: "metric", metric: row.metric.id } : { view: "database", db: row.db });
  });

  let start = null;
  const board = $("board");
  board.addEventListener("pointermove", (e) => {
    const box = $("axis").getBoundingClientRect();
    const inside = e.clientX >= box.left && e.clientX <= box.right;
    rule = inside || start !== null ? timeAt(e) : null;
    if (start !== null) {
      const share = (t) => ((t - shown.from) / (shown.to - shown.from)) * 100;
      $("drag").hidden = false;
      $("drag").style.left = share(Math.min(start, rule)) + "%";
      $("drag").style.width = share(shown.from + Math.abs(rule - start)) + "%";
    }
    readRule();
  });
  board.addEventListener("pointerleave", () => { rule = null; readRule(); });
  board.addEventListener("pointerdown", (e) => { if (e.target.tagName === "CANVAS") start = timeAt(e); });
  addEventListener("pointerup", (e) => {
    if (start === null) return;
    const [a, b] = [start, timeAt(e)].sort((p, q) => p - q);
    start = null;
    $("drag").hidden = true;
    if (b - a >= 5 * 60 && (b - a) / (shown.to - shown.from) > 0.01) change({ zoom: [a, b] });
  });
  board.addEventListener("keydown", (e) => {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
    if (!step) return;
    e.preventDefault();
    rule = Math.max(shown.from, Math.min(shown.to - 1, (rule ?? shown.to) + step * shown.step));
    readRule();
  });

  // A theme changes colors only, so a replay goes on.
  $("theme").onchange = (e) => { state.theme = e.target.value; draw(); };
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", draw);
  let timer;
  addEventListener("resize", () => { clearTimeout(timer); timer = setTimeout(draw, 150); });
  addEventListener("hashchange", () => location.reload());
  readAddress();
  draw();
})();

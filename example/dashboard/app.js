//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// The dashboard without its charts: state, panels, tiles, tooltips and table. A
// chart is drawn by the global Charts of charts-uplot.js:
//   Charts.line(el, spec), Charts.heat(el, spec), Charts.clear()
(() => {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const css = (name) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  const DAY = 86400;
  const RANGES = { "1h": 3600, "6h": 21600, "24h": DAY, "7d": 7 * DAY, "30d": 30 * DAY, "400d": 400 * DAY };
  const state = { db: Mock.DATABASES[0], range: "6h", zoom: null, points: 1500, op: "query" };

  // The address can name what to show, so that cubism.html links to it:
  //   uplot.html#db=tenant:acme&op=query&range=6h&panel=latency&theme=dark
  // from and to, in seconds, replace range. What is not valid is ignored.
  const asked = new URLSearchParams(location.hash.slice(1));
  function readAddress() {
    if (Mock.DATABASES.includes(asked.get("db"))) state.db = asked.get("db");
    if (Mock.OPERATIONS.includes(asked.get("op"))) state.op = asked.get("op");
    if (Object.hasOwn(RANGES, asked.get("range") ?? "")) state.range = asked.get("range");
    const [from, to] = [Number(asked.get("from")), Number(asked.get("to"))];
    if (from > Mock.NOW - 400 * DAY && to <= Mock.NOW && to - from >= 300) state.zoom = [from, to];
    if (["light", "dark"].includes(asked.get("theme"))) document.documentElement.dataset.theme = asked.get("theme");
    $("db").value = state.db;
    $("op").value = state.op;
    if (asked.get("back")) $("overview").href = "cubism.html#" + asked.get("back");
  }
  function showPanel() {
    const panel = ["traffic", "failures", "latency", "storage", "connections"].find((p) => p === asked.get("panel"));
    if (!panel) return;
    $(panel).classList.add("asked");
    $(panel).scrollIntoView({ block: "center" });
  }

  const { trim, compact, millis, bytes, perSecond, span, clock, day, timeAxis } = Format;

  // ---- axes
  function linear(values, fromZero = true) {
    const known = values.filter((v) => v !== null);
    let lo = fromZero ? 0 : Math.min(...known), hi = Math.max(...known);
    if (!known.length) [lo, hi] = [0, 1];
    if (hi === lo) hi = lo + (Math.abs(lo) * 0.01 || 1);
    const raw = (hi - lo) / 4, power = 10 ** Math.floor(Math.log10(raw));
    const step = [1, 2, 2.5, 5, 10].map((m) => m * power).find((s) => s >= raw);
    const min = Math.floor(lo / step) * step, max = Math.ceil(hi / step) * step;
    const ticks = Array.from({ length: Math.round((max - min) / step) + 1 }, (_, i) => Number((min + i * step).toPrecision(12)));
    return { min, max, ticks, log: false };
  }
  function logarithmic(lo, hi) {
    const all = [1, 3, 10, 30, 100, 300, 1000, 3000, 10000, 30000];
    return { min: lo, max: hi, ticks: all.filter((t) => t >= lo && t <= hi), log: true };
  }

  // ---- panels
  function card(id, title, note, legend = []) {
    const keys = legend.map(([name, color, kind = "line"]) =>
      `<span class="key"><i class="${kind}" style="background:${color}"></i>${name}</span>`).join("");
    $(id).innerHTML = `<header><h2>${title}</h2><p>${note}</p></header><div class="legend">${keys}</div><div class="plot"></div>`;
    return $(id).querySelector(".plot");
  }
  const tipRow = (color, name, value) =>
    `<div><i style="background:${color}"></i><span>${name}</span><b>${value}</b></div>`;

  function draw() {
    Charts.clear();
    const to = state.zoom ? state.zoom[1] : Mock.NOW;
    const from = state.zoom ? state.zoom[0] : to - RANGES[state.range];
    const snap = Mock.fetchAll({ db: state.db, from, to, points: state.points });
    const { time, step } = snap;
    const get = (name, func) => snap.series.find((s) => s.urn === "urn:gateway:" + name && s.func === func);
    const color = Object.fromEntries(["query", "mutate", "timeout", "throttled", "internal", "p50", "p99", "gauge", "wash"]
      .map((n) => [n, css("--" + n)]));

    $("status").textContent = `${time.length} points of ${span(step)}`;
    $("reset").hidden = !state.zoom;
    document.querySelectorAll("#ranges button").forEach((b) =>
      b.setAttribute("aria-pressed", String(!state.zoom && b.value === state.range)));

    // The row that holds the present is incomplete, so its sums are too low.
    const running = time.map((t) => t + step > snap.now);
    const indexAt = (t) => Math.max(0, Math.min(time.length - 1, Math.floor((t - time[0]) / step)));
    const head = (i) => `<p>${day(time[i])} ${step < DAY ? clock(time[i]) : ""} · ${span(step)}${running[i] ? " · incomplete" : ""}</p>`;
    const x = (el) => timeAxis(time[0], to, el.clientWidth - 60);
    const onZoom = (a, b) => {
      if (b - a < 300) return; // shorter than five of the finest rows
      state.zoom = [Math.max(a, time[0]), Math.min(b, to)];
      draw();
    };

    const stacked = (el, parts, format) => {
      const totals = time.map((_, i) => parts.reduce((sum, p) => sum + p.values[i], 0));
      Charts.line(el, {
        time, x: x(el), y: linear(totals), format, stacked: true, onZoom, soft: running,
        series: parts,
        tip: (t) => { const i = indexAt(t);
          return head(i) + parts.toReversed().map((p) => tipRow(p.color, p.name, format(p.values[i]))).join("") +
            tipRow("transparent", "total", format(totals[i])); },
      });
    };

    stacked(card("traffic", "Requests", "rate per second, stacked", Mock.OPERATIONS.map((n) => [n, color[n], "area"])),
      Mock.OPERATIONS.map((n) => ({ name: n, color: color[n], values: get("requests:" + n, "rate").values })), perSecond);
    stacked(card("failures", "Failures", `count per ${span(step)}, stacked`, Mock.CODES.map((n) => [n, color[n], "area"])),
      Mock.CODES.map((n) => ({ name: n, color: color[n], values: get("failures:" + n, "sum").values })), compact);

    // Latency. A p99 of fewer than 100 samples is weak, so it is drawn faintly.
    const lat = (func) => get("latency:" + state.op, func);
    const [p50, p99, low, high] = ["p50", "p99", "min", "max"].map(lat);
    const weak = p99.count.map((n) => n > 0 && n < 100);
    const el = card("latency", `Latency of ${state.op}`,
      weak.some(Boolean) ? "log scale · dashed p99: fewer than 100 samples" : "log scale · gaps are unknown, not zero",
      [["p50", color.p50], ["p99", color.p99], ["min–max", color.wash, "area"]]);
    const known = (values) => values.filter((v) => v !== null);
    const bottom = Math.min(...known(low.values), 1000), top = Math.max(...known(high.values), bottom * 10);
    Charts.line(el, {
      time, x: x(el), y: logarithmic(bottom / 1.1, top * 1.1), format: millis, onZoom, soft: running,
      band: { low: low.values, high: high.values, color: color.wash },
      series: [
        { name: "p50", color: color.p50, values: p50.values },
        { name: "p99", color: color.p99, values: p99.values, soft: weak.map((w, i) => w || running[i]) },
      ],
      tip: (t) => { const i = indexAt(t);
        if (p99.values[i] === null) return head(i) + tipRow("transparent", "no samples", "unknown");
        return head(i) + tipRow(color.p99, "p99" + (weak[i] ? " (weak)" : ""), millis(p99.values[i])) +
          tipRow(color.p50, "p50", millis(p50.values[i])) +
          tipRow(color.wash, "min–max", millis(low.values[i]) + " – " + millis(high.values[i])) +
          tipRow("transparent", "samples", compact(p99.count[i])); },
    });

    drawHeat(snap, { x, onZoom, from: time[0], to });

    // Gauges. The fleet has none.
    const storage = get("storage", "last"), connections = get("connections", "last");
    $("gauges").hidden = !storage;
    if (storage) {
      const single = (id, title, note, values, y, format, band) => {
        const box = card(id, title, note, band ? [["last", color.gauge], ["min–max", color.wash, "area"]] : []);
        Charts.line(box, {
          time, x: x(box), y, format, onZoom, band, soft: time.map(() => false),
          series: [{ name: "last", color: color.gauge, values, stepped: true }],
          tip: (t) => { const i = indexAt(t);
            return head(i) + tipRow(color.gauge, "last", values[i] === null ? "unknown" : format(values[i])) +
              (band && band.low[i] !== null ? tipRow(color.wash, "min–max", format(band.low[i]) + " – " + format(band.high[i])) : ""); },
        });
      };
      single("storage", "Storage", "carried for a heartbeat of 24 h", storage.values, linear(storage.values, false), bytes);
      const lows = get("connections", "min").values, highs = get("connections", "max").values;
      single("connections", "Connections", "gaps are unknown, not zero", connections.values, linear(highs), compact,
        { low: lows, high: highs, color: color.wash });
    }

    drawTiles(snap, get);
    drawTable(snap);
    $("json").textContent = JSON.stringify({ ...snap,
      time: snap.time.slice(0, 4),
      series: snap.series.map((s) => ({ ...s, values: s.values.slice(0, 4), ...(s.count && { count: s.count.slice(0, 4) }) })),
      buckets: snap.buckets.map((b) => ({ ...b, points: b.points.slice(0, 1) })),
    }, (_, v) => typeof v === "number" ? Number(v.toPrecision(12)) : v)
      .replace(/\{"urn"/g, '\n  {"urn"').replace(/,"(time|series|buckets)":/g, ',\n"$1":');
  }

  // The heatmap folds points until a column is wide enough to see, and joins two
  // buckets into one row. Both are exact, because buckets add up.
  function drawHeat(snap, { x, onZoom, from, to }) {
    const { time, step } = snap;
    const ramp = css("--ramp").split(/\s+/);
    const el = card("heat", `Latency distribution of ${state.op}`, "samples per cell, log scale");
    const points = snap.buckets.find((b) => b.urn.endsWith(":" + state.op)).points;
    const fold = Math.max(1, Math.ceil(points.length / (el.clientWidth / 5))), width = fold * step;
    const cells = new Map();
    let most = 1, lowest = 80, highest = 0;
    points.forEach((point, i) => {
      const column = Math.floor(i / fold);
      for (const [b, n] of point) {
        const row = b >> 1, id = column + ":" + row;
        const cell = cells.get(id) ?? { column, row, n: 0 };
        cell.n += n;
        cells.set(id, cell);
        most = Math.max(most, cell.n);
        lowest = Math.min(lowest, row);
        highest = Math.max(highest, row);
      }
    });
    if (!cells.size) [lowest, highest] = [12, 40];
    const shade = (n) => ramp[Math.min(ramp.length - 1, Math.floor((Math.log(n) / Math.log(most + 1)) * ramp.length))];
    $("heat").querySelector(".legend").innerHTML =
      `<span class="key">1<span class="ramp" style="background:linear-gradient(90deg,${ramp.join()})"></span>${compact(most)}</span>`;
    Charts.heat(el, {
      x: x(el), y: logarithmic(Mock.edge(lowest * 2), Mock.edge(highest * 2 + 2)), format: millis, onZoom,
      cells: [...cells.values()].map((c) => ({
        x0: Math.max(from, time[0] + c.column * width), x1: Math.min(to, time[0] + (c.column + 1) * width),
        y0: Mock.edge(c.row * 2), y1: Mock.edge(c.row * 2 + 2), color: shade(c.n),
      })),
      tip: (t, value) => {
        const column = Math.floor((t - time[0]) / width), row = Math.floor(4 * Math.log2(value));
        const start = time[0] + column * width;
        const n = cells.get(column + ":" + row)?.n ?? 0;
        return `<p>${day(start)} ${clock(start)} · ${span(width)}</p>` +
          tipRow(n ? shade(n) : "transparent", millis(Mock.edge(row * 2)) + " – " + millis(Mock.edge(row * 2 + 2)), compact(n) + (n === 1 ? " sample" : " samples"));
      },
    });
  }

  // ---- tiles and table
  function spark(values, width = 150, height = 28) {
    const known = values.filter((v) => v !== null);
    if (!known.length) return "";
    const lo = Math.min(...known), hi = Math.max(...known), size = Math.max(1, Math.ceil(values.length / width));
    let path = "", pen = "M";
    for (let i = 0; i < values.length; i += size) {
      const part = values.slice(i, i + size).filter((v) => v !== null);
      if (!part.length) { pen = "M"; continue; }
      const v = Math.max(...part);
      path += `${pen}${((i / Math.max(1, values.length - 1)) * (width - 2) + 1).toFixed(1)} ${(height - 2 - ((v - lo) / (hi - lo || 1)) * (height - 4)).toFixed(1)}`;
      pen = "L";
    }
    return `<svg viewBox="0 0 ${width} ${height}" width="${width}" height="${height}" aria-hidden="true"><path d="${path}"/></svg>`;
  }
  const total = (values) => values.reduce((a, b) => a + b, 0);

  function drawTiles(snap, get) {
    const complete = (values) => values.filter((_, i) => snap.time[i] + snap.step <= snap.now);
    const rates = Mock.OPERATIONS.map((n) => get("requests:" + n, "rate").values);
    const failed = Mock.CODES.map((n) => get("failures:" + n, "sum").values);
    const rate = snap.time.map((_, i) => rates[0][i] + rates[1][i]);
    const failures = snap.time.map((_, i) => total(failed.map((f) => f[i])));
    const calls = total(rate) * snap.step;
    const p99 = Mock.quantileOf(snap.buckets.find((b) => b.urn.endsWith(":" + state.op)).points, 0.99);
    const storage = get("storage", "last");
    const tiles = [
      ["Requests", compact(Math.round(calls)), "in this range", rate],
      ["Failure rate", calls ? trim((total(failures) / calls) * 100, 2) + "%" : "unknown", "of requests in this range",
        failures.map((f, i) => rate[i] ? f / (rate[i] * snap.step) : null)],
      [`p99 of ${state.op}`, p99 === null ? "unknown" : millis(p99), "over the whole range, from buckets", get("latency:" + state.op, "p99").values],
      ["Storage", storage ? bytes(storage.values.findLast((v) => v !== null)) : "–", storage ? "last value" : "the fleet records no gauges", storage?.values ?? []],
    ];
    $("tiles").innerHTML = tiles.map(([label, value, note, values]) =>
      `<div class="tile"><h2>${label}</h2><strong>${value}</strong>${spark(complete(values))}<p>${note}</p></div>`).join("");
  }

  function drawTable(snap) {
    const format = { ms: millis, B: bytes };
    const last = snap.time.at(-1) + snap.step > snap.now ? -2 : -1; // the last complete point
    $("rows").innerHTML = snap.series.map((s) => {
      const f = s.func === "rate" ? perSecond : format[s.unit] ?? compact;
      const known = s.values.filter((v) => v !== null), show = (v) => v === null || v === undefined ? "unknown" : f(v);
      const least = known.length ? Math.min(...known) : null, most = known.length ? Math.max(...known) : null;
      return `<tr><td>${s.urn}</td><td>${s.func}</td><td>${show(s.values.at(last))}</td><td>${show(least)}</td><td>${show(most)}</td>` +
        `<td>${s.values.length - known.length}</td><td>${spark(s.values, 120, 22)}</td></tr>`;
    }).join("");
  }

  // ---- controls
  $("db").innerHTML = Mock.DATABASES.map((d) => `<option>${d}</option>`).join("");
  $("ranges").innerHTML = Object.keys(RANGES).map((r) => `<button value="${r}">${r}</button>`).join("");
  $("db").onchange = (e) => { state.db = e.target.value; draw(); };
  $("op").onchange = (e) => { state.op = e.target.value; draw(); };
  $("points").onchange = (e) => { state.points = Number(e.target.value); draw(); };
  $("ranges").onclick = (e) => { if (e.target.value) { state.range = e.target.value; state.zoom = null; draw(); } };
  $("reset").onclick = () => { state.zoom = null; draw(); };
  $("theme").onclick = () => {
    const dark = document.documentElement.dataset.theme
      ? document.documentElement.dataset.theme === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
    document.documentElement.dataset.theme = dark ? "light" : "dark";
    draw();
  };
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", draw);
  let timer, width = innerWidth;
  addEventListener("resize", () => {
    if (innerWidth === width) return;
    width = innerWidth;
    clearTimeout(timer);
    timer = setTimeout(draw, 150);
  });
  readAddress();
  draw();
  showPanel();
  addEventListener("hashchange", () => location.reload());
})();

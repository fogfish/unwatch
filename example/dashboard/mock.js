//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// A stand-in for the Reader: it invents rows and folds them as unwatch does, so
// that the pages work without a server. fetchAll returns what GET /api/snapshot
// could return. All data is simulated and the same at every load.
const Mock = (() => {
  "use strict";
  const MIN = 60, HOUR = 3600, DAY = 86400;
  const at = (s) => Date.parse(s) / 1000;

  // The simulated present. It lies inside a row, so the last row is incomplete.
  const NOW = at("2026-12-28T14:37:20Z");

  // The default archives of unwatch.Config.
  const ARCHIVES = [
    { step: MIN, retention: 2 * DAY },
    { step: 15 * MIN, retention: 32 * DAY },
    { step: 4 * HOUR, retention: 400 * DAY },
  ];

  const OPERATIONS = ["query", "mutate"];
  const CODES = ["timeout", "throttled", "internal"];

  const QUIET = [at("2026-12-28T10:00:00Z"), at("2026-12-28T10:30:00Z")];
  const SILENT_GAUGE = [at("2026-12-28T11:20:00Z"), at("2026-12-28T11:50:00Z")];
  const INCIDENTS = [
    [at("2026-12-28T12:40:00Z"), at("2026-12-28T13:05:00Z")],
    [at("2026-12-25T18:00:00Z"), at("2026-12-25T20:30:00Z")],
    [at("2026-12-09T07:00:00Z"), at("2026-12-09T12:00:00Z")],
    [at("2026-09-14T09:00:00Z"), at("2026-09-15T06:00:00Z")],
    [at("2026-04-02T00:00:00Z"), at("2026-04-03T10:00:00Z")],
  ];

  // The tenants: calls per second at full load, bytes, connections, the hours by
  // which their day is shifted, and a salt that makes their noise different.
  const TENANTS = {
    acme: { rate: 6, bytes: 42e9, connections: 60, shift: 0, salt: 0, quiet: QUIET, incidents: INCIDENTS },
    globex: { rate: 0.07, bytes: 3e9, connections: 4, shift: 0, salt: 500, incidents: [] },
    initech: { rate: 2.2, bytes: 18e9, connections: 25, shift: 6, salt: 1000, incidents: [] },
    hooli: { rate: 11, bytes: 120e9, connections: 110, shift: -8, salt: 1500,
      incidents: [[at("2026-12-28T11:05:00Z"), at("2026-12-28T11:25:00Z")], [at("2026-12-19T02:00:00Z"), at("2026-12-19T09:00:00Z")]] },
    umbrella: { rate: 0.9, bytes: 7e9, connections: 12, shift: 11, salt: 2000,
      quiet: [at("2026-12-28T13:30:00Z"), at("2026-12-28T14:10:00Z")], incidents: [] },
  };
  const DATABASES = [...Object.keys(TENANTS).map((t) => "tenant:" + t), "fleet:all"];
  const within = (t, [a, b]) => t >= a && t < b;

  // noise is a number in [0, 1) that depends on its arguments only.
  function noise(t, salt) {
    let h = (Math.imul(t | 0, 0x9e3779b1) ^ Math.imul(salt + 1, 0x85ebca6b)) >>> 0;
    h = Math.imul(h ^ (h >>> 15), 0x2c1b3c6d);
    h = Math.imul(h ^ (h >>> 12), 0x297a2d39);
    return ((h ^ (h >>> 15)) >>> 0) / 4294967296;
  }
  const whole = (x, t, salt) => Math.floor(x + noise(t, salt)); // rounds without bias

  function load(t) {
    const hour = (t % DAY) / HOUR;
    const weekday = new Date(t * 1000).getUTCDay();
    const day = 0.3 + 0.7 * Math.max(0, Math.sin(((hour - 5) / 16) * Math.PI));
    return day * (weekday % 6 === 0 ? 0.55 : 1) * (1 - 0.45 * (NOW - t) / (400 * DAY));
  }

  // Buckets grow by 2^(1/8): bucket i holds the values from 2^(i/8) to 2^((i+1)/8).
  const BUCKETS = 120;
  const edge = (i) => 2 ** (i / 8);
  function normal(z) {
    const k = 1 / (1 + 0.2316419 * Math.abs(z));
    const tail = 0.3989423 * Math.exp((-z * z) / 2) * k *
      (0.3193815 + k * (-0.3565638 + k * (1.781478 + k * (-1.821256 + k * 1.330274))));
    return z > 0 ? 1 - tail : tail;
  }
  const shapes = new Map();
  function shapeOf(median) {
    const id = Math.round(8 * Math.log2(median));
    if (!shapes.has(id)) {
      const mid = edge(id);
      const below = (x) => x <= 0.5 ? 0 :
        0.985 * normal(Math.log(x / mid) / 0.42) + 0.015 * normal(Math.log(x / (mid * 7)) / 0.5);
      // Samples are whole milliseconds, so a bucket holds the whole numbers in it.
      shapes.set(id, Array.from({ length: BUCKETS }, (_, i) =>
        below(Math.ceil(edge(i + 1)) - 0.5) - below(Math.ceil(edge(i)) - 0.5)));
    }
    return shapes.get(id);
  }

  const emptyRow = () => ({
    latency: OPERATIONS.map(() => new Float64Array(BUCKETS)),
    failures: [0, 0, 0],
    storage: null, connections: null,
  });

  // rowOf invents the row [t, t+step) of one tenant.
  function rowOf(tenant, t, step) {
    const row = emptyRow();
    if (t >= NOW) return row;
    const { rate, bytes, connections, shift, salt, quiet, incidents } = TENANTS[tenant];
    const parts = step === MIN ? 1 : 15, span = step / parts;
    let lo = Infinity, hi = -Infinity, last = null;
    for (let p = 0; p < parts; p++) {
      const s = t + p * span;
      const seconds = Math.min(span, NOW - s);
      if (seconds <= 0) break;
      const level = load(s + shift * HOUR), incident = incidents.some((i) => within(s, i));
      const calls = quiet && within(s, quiet) ? 0 :
        rate * level * seconds * (0.88 + 0.24 * noise(s, salt));
      [0.78, 0.22].forEach((share, op) => {
        const median = [26, 70][op] * (1 + 0.35 * level) * (incident ? 9 : 1);
        const shape = shapeOf(median);
        for (let b = 0; b < BUCKETS; b++) row.latency[op][b] += calls * share * shape[b];
      });
      row.failures[0] += calls * (incident ? 0.21 : 0.002);
      row.failures[1] += calls * (level > 0.9 ? 0.006 : 0.0008);
      row.failures[2] += calls * (incident ? 0.04 : 0.0006);
      if (!within(s, SILENT_GAUGE)) {
        const base = connections * level * (incident ? 1.7 : 1) + 2;
        last = Math.round(base * (0.92 + 0.16 * noise(s, salt + 9)));
        lo = Math.min(lo, Math.round(base * 0.8));
        hi = Math.max(hi, Math.round(base * (1.12 + 0.2 * noise(s, salt + 8))));
      }
    }
    row.latency.forEach((cells, op) => cells.forEach((x, b) => {
      cells[b] = whole(x, t, salt + 10 + op * BUCKETS + b);
    }));
    row.failures = row.failures.map((x, i) => whole(x, t, salt + 300 + i));
    if (last !== null) row.connections = { last, min: lo, max: hi };
    // Storage is observed once an hour, and its heartbeat carries it in between.
    const observed = Math.floor((Math.min(t + step, NOW) - 1) / HOUR) * HOUR;
    row.storage = Math.round(bytes * (1 - 0.6 * (NOW - observed) / (400 * DAY)) +
      bytes * 0.014 * noise(Math.floor(observed / HOUR), salt + 7));
    return row;
  }

  function merge(rows) {
    const sum = emptyRow();
    for (const row of rows) {
      row.latency.forEach((cells, op) => cells.forEach((n, b) => { sum.latency[op][b] += n; }));
      row.failures.forEach((n, i) => { sum.failures[i] += n; });
    }
    return sum;
  }
  // The fleet records every sample of its tenants, but no gauges.
  const read = (db, t, step) => db === "fleet:all"
    ? merge(Object.keys(TENANTS).map((tenant) => cached(tenant, t, step)))
    : cached(db.split(":")[1], t, step);

  // Rows never change, so they are kept: a page asks for the same ones often.
  const cache = new Map();
  function cached(tenant, t, step) {
    const key = tenant + t + ":" + step;
    if (!cache.has(key)) {
      if (cache.size > 30000) cache.clear();
      cache.set(key, rowOf(tenant, t, step));
    }
    return cache.get(key);
  }

  // stepOf follows ADR 008: the finest archive that covers from and stays within
  // the points, or else a multiple of the step of the coarsest one.
  const pointsOf = (from, to, step) => Math.ceil(to / step) - Math.floor(from / step);
  function stepOf(from, to, maxPoints) {
    const found = ARCHIVES.find((a) => from >= NOW - a.retention && pointsOf(from, to, a.step) <= maxPoints);
    if (found) return { step: found.step, row: found.step };
    const row = ARCHIVES.at(-1).step;
    let step = row;
    while (pointsOf(from, to, step) > maxPoints) step += row;
    return { step, row };
  }

  const count = (cells) => cells.reduce((a, b) => a + b, 0);

  // quantile takes the sample of rank q·count, as the geometric middle of its bucket.
  function quantile(cells, q) {
    const n = count(cells);
    if (n === 0) return null;
    const first = cells.findIndex((x) => x > 0), last = cells.findLastIndex((x) => x > 0);
    const rank = Math.ceil(q * n);
    if (rank <= 1) return Math.ceil(edge(first));
    if (rank >= n) return Math.floor(edge(last + 1));
    let seen = 0;
    for (let b = first; b <= last; b++) {
      seen += cells[b];
      if (seen >= rank) return 2 ** ((2 * b + 1) / 16);
    }
    return null;
  }

  function fetchAll({ db, from, to, points }) {
    const { step, row } = stepOf(from, to, points);
    const start = Math.floor(from / step) * step;
    const time = [], rows = [];
    for (let t = start; t < to; t += step) {
      time.push(t);
      const parts = [];
      for (let r = t; r < t + step; r += row) parts.push(read(db, r, row));
      if (parts.length === 1) { rows.push(parts[0]); continue; }
      const point = merge(parts);
      const known = parts.map((p) => p.connections).filter(Boolean);
      if (known.length) point.connections = {
        last: known.at(-1).last,
        min: Math.min(...known.map((c) => c.min)), max: Math.max(...known.map((c) => c.max)),
      };
      point.storage = parts.findLast((p) => p.storage !== null)?.storage ?? null;
      rows.push(point);
    }

    // A null value is a Point with Known false.
    const series = [];
    const add = (stream, label, func, unit, values, counts) =>
      series.push({ urn: `urn:gateway:${stream}${label ? ":" + label : ""}`, func, unit, values, ...(counts && { count: counts }) });
    OPERATIONS.forEach((label, op) =>
      add("requests", label, "rate", "", rows.map((r) => count(r.latency[op]) / step)));
    CODES.forEach((label, i) => add("failures", label, "sum", "", rows.map((r) => r.failures[i])));
    OPERATIONS.forEach((label, op) => {
      const counts = rows.map((r) => count(r.latency[op]));
      for (const [func, q] of [["p50", 0.5], ["p99", 0.99], ["min", 0], ["max", 1]])
        add("latency", label, func, "ms", rows.map((r) => quantile(r.latency[op], q)), counts);
    });
    if (db !== "fleet:all") {
      add("storage", "", "last", "B", rows.map((r) => r.storage));
      for (const func of ["last", "min", "max"])
        add("connections", "", func, "", rows.map((r) => r.connections && r.connections[func]));
    }

    // Buckets are what Snapshot does not offer today: rows of [bucket, count].
    const buckets = OPERATIONS.map((label, op) => ({
      urn: `urn:gateway:latency:${label}`,
      points: rows.map((r) => Array.from(r.latency[op].entries()).filter(([, n]) => n > 0)),
    }));
    return { db, now: NOW, from, to, step, time, series, buckets };
  }

  // quantileOf answers for a whole range: buckets add up, percentiles do not.
  function quantileOf(points, q) {
    const cells = new Float64Array(BUCKETS);
    for (const point of points) for (const [b, n] of point) cells[b] += n;
    return quantile(cells, q);
  }

  return { NOW, DATABASES, OPERATIONS, CODES, edge, fetchAll, quantileOf };
})();
if (typeof module !== "undefined") module.exports = Mock;

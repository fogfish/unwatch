//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Text of numbers and times, and the ticks of a time axis, for every page.
const Format = (() => {
  "use strict";
  const DAY = 86400;
  const trim = (x, digits = 3) => String(Number(x.toPrecision(digits)));
  function compact(x) {
    for (const [size, unit] of [[1e9, "B"], [1e6, "M"], [1e4, "K"]])
      if (Math.abs(x) >= size) return trim(x / (unit === "K" ? 1e3 : size)) + unit;
    return Math.abs(x) >= 1000 ? Math.round(x).toLocaleString("en-US") : trim(x);
  }
  const millis = (x) => x >= 1000 ? trim(x / 1000) + " s" : trim(x) + " ms";
  const bytes = (x) => x >= 1e9 ? trim(x / 1e9, 4) + " GB" : trim(x / 1e6, 4) + " MB";
  const perSecond = (x) => compact(x) + "/s";
  const span = (s) => s % DAY === 0 ? s / DAY + " d" : s % 3600 === 0 ? s / 3600 + " h" : s / 60 + " min";
  const utc = (t, options) => new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", ...options }).format(t * 1000);
  const clock = (t) => utc(t, { hour: "2-digit", minute: "2-digit" });
  const day = (t) => utc(t, { day: "numeric", month: "short" });

  function timeAxis(from, to, width) {
    const steps = [300, 600, 900, 1800, 3600, 7200, 10800, 21600, 43200, DAY, 2 * DAY, 7 * DAY, 14 * DAY, 30 * DAY, 60 * DAY, 90 * DAY];
    const step = steps.find((s) => (to - from) / s <= width / 80) ?? 120 * DAY;
    const ticks = [];
    for (let t = Math.ceil(from / step) * step; t <= to; t += step) ticks.push(t);
    return { min: from, max: to, ticks, format: (t) => step >= DAY || t % DAY === 0 ? day(t) : clock(t) };
  }

  return { trim, compact, millis, bytes, perSecond, span, clock, day, timeAxis };
})();

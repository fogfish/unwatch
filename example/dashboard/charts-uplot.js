//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// What the charts need from the page and from a series.
const Kit = {
  css: (name) => getComputedStyle(document.documentElement).getPropertyValue(name).trim(),
  font: '11px system-ui, -apple-system, "Segoe UI", sans-serif',
  height: 220,
  fill: "c0", // the opacity of a stacked part, as the end of a hex color
  left: 58, // the same width of the y axis everywhere, so that the crosshairs align

  // split divides a series into its firm part and its soft part, which is drawn
  // dashed. The soft part includes its neighbours, so that the line is connected.
  split(values, soft) {
    return [
      values.map((v, i) => (soft[i] ? null : v)),
      values.map((v, i) => (soft[i] || soft[i - 1] || soft[i + 1] ? v : null)),
    ];
  },

  // stack returns the running totals of the series.
  stack(series) {
    let sum = null;
    return series.map((s) => (sum = s.values.map((v, i) => v + (sum ? sum[i] : 0))));
  },
};

// The charts of the dashboard on uPlot. The library has no heatmap and no
// stacking: a draw hook paints the cells, and bands fill between running totals.
const Charts = (() => {
  "use strict";
  let plots = [];
  const tooltip = document.body.appendChild(Object.assign(document.createElement("div"), { className: "tooltip", hidden: true }));

  // hover shows the tooltip of the plot under the pointer. The others only show
  // the crosshair, which uPlot moves in all plots with the same sync key.
  function hover(spec) {
    return (u) => {
      if (!u.over.matches(":hover")) return;
      const { left, top } = u.cursor;
      if (left < 0) { tooltip.hidden = true; return; }
      tooltip.innerHTML = spec.tip(u.posToVal(left, "x"), u.posToVal(top, "y"));
      tooltip.hidden = false;
      const box = u.over.getBoundingClientRect();
      const side = box.left + left + 16 + tooltip.offsetWidth > innerWidth ? -tooltip.offsetWidth - 14 : 14;
      tooltip.style.left = box.left + left + side + scrollX + "px";
      tooltip.style.top = box.top + top + 12 + scrollY + "px";
    };
  }

  function make(el, spec, options, data) {
    const axis = { stroke: Kit.css("--ink-2"), font: Kit.font, ticks: { show: false } };
    const grid = { stroke: Kit.css("--grid"), width: 1 };
    const plot = new uPlot({
      width: el.clientWidth, height: Kit.height, padding: [8, 8, 0, 0],
      legend: { show: false },
      cursor: { sync: { key: "dashboard" }, y: false, points: { show: false }, drag: { x: true, y: false, setScale: false } },
      scales: {
        x: { time: false, range: () => [spec.x.min, spec.x.max] },
        y: { distr: spec.y.log ? 3 : 1, range: () => [spec.y.min, spec.y.max] },
      },
      axes: [
        { ...axis, grid: { show: false }, size: 28, splits: () => spec.x.ticks, values: (_, ts) => ts.map(spec.x.format) },
        { ...axis, grid, size: Kit.left, splits: () => spec.y.ticks, filter: (_, ts) => ts, values: (_, ts) => ts.map(spec.format) },
      ],
      ...options,
      hooks: {
        ...options.hooks,
        setCursor: [hover(spec)],
        setSelect: [(u) => {
          if (!u.over.matches(":hover") || u.select.width < 4) return;
          const from = u.posToVal(u.select.left, "x"), to = u.posToVal(u.select.left + u.select.width, "x");
          setTimeout(() => spec.onZoom(from, to)); // after uPlot has finished with the event
        }],
      },
    }, data, el);
    plot.over.addEventListener("mouseleave", () => { tooltip.hidden = true; });
    plots.push(plot);
  }

  function line(el, spec) {
    const data = [spec.time], series = [{}], bands = [];
    const add = (values, options) => series.push({ points: { show: false }, ...options }) && data.push(values);
    const hidden = { stroke: "transparent", width: 0 };
    const stepped = spec.series.some((s) => s.stepped) ? { paths: uPlot.paths.stepped({ align: 1 }) } : {};

    if (spec.band) {
      add(spec.band.high, { ...hidden, ...stepped });
      add(spec.band.low, { ...hidden, ...stepped });
      bands.push({ series: [1, 2], fill: spec.band.color });
    }

    if (spec.stacked) {
      // Fills without lines: a line would show a part also where it is zero.
      const totals = Kit.stack(spec.series);
      spec.series.forEach((s, i) => {
        const fill = s.color + Kit.fill, at = series.length;
        add(Kit.split(totals[i], spec.soft)[0], { ...hidden, ...(i === 0 ? { fill } : {}) });
        if (i > 0) bands.push({ series: [at, at - 1], fill });
      });
      add(Kit.split(totals.at(-1), spec.soft)[1], { stroke: Kit.css("--ink-2"), width: 2, dash: [3, 4] });
    } else {
      for (const s of spec.series) {
        const [firm, soft] = Kit.split(s.values, s.soft ?? spec.soft);
        add(firm, { stroke: s.color, width: 2, ...stepped });
        add(soft, { stroke: s.color + "90", width: 2, dash: [3, 4], ...stepped });
      }
    }
    make(el, spec, { series, bands }, data);
  }

  function heat(el, spec) {
    const paint = (u) => {
      const { ctx, bbox } = u;
      ctx.save();
      ctx.beginPath();
      ctx.rect(bbox.left, bbox.top, bbox.width, bbox.height);
      ctx.clip();
      for (const c of spec.cells) {
        const x0 = Math.round(u.valToPos(c.x0, "x", true)), x1 = Math.round(u.valToPos(c.x1, "x", true));
        const y0 = Math.round(u.valToPos(c.y0, "y", true)), y1 = Math.round(u.valToPos(c.y1, "y", true));
        ctx.fillStyle = c.color;
        ctx.fillRect(x0, y1, Math.max(1, x1 - x0), Math.max(1, y0 - y1));
      }
      ctx.restore();
    };
    make(el, spec, { series: [{}, { stroke: "transparent" }], hooks: { draw: [paint] } },
      [[spec.x.min, spec.x.max], [null, null]]);
  }

  function clear() {
    plots.forEach((p) => p.destroy());
    plots = [];
    tooltip.hidden = true;
  }

  return { line, heat, clear };
})();

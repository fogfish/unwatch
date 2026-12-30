//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// A horizon chart on a canvas, without a library. The range of a row is cut into
// bands, which lie on top of each other in ever stronger colors. A row of 28
// pixels with 4 bands so resolves as much as a chart of 112 pixels.
//
//   Horizon.draw(canvas, {
//     values,       one number for each interval, or null if it is unknown
//     from, to,     the first and last position to show, in intervals
//     low, high,    the range; a value below low is drawn in the colors of below
//     above, below, the colors of the bands, from the weakest to the strongest
//     faint,        (i) => true for a value to doubt
//     hatch,        the color of an unknown interval
//   })
//
// Zero leaves a row empty, so an unknown interval is hatched: the two must not
// look the same.
const Horizon = (() => {
  "use strict";

  function hatching(ctx, color, scale) {
    const size = Math.round(6 * scale);
    const tile = Object.assign(document.createElement("canvas"), { width: size, height: size });
    const pen = tile.getContext("2d");
    pen.strokeStyle = color;
    pen.lineWidth = scale;
    for (const shift of [-size, 0, size]) {
      pen.moveTo(shift, size);
      pen.lineTo(shift + size, 0);
    }
    pen.stroke();
    return ctx.createPattern(tile, "repeat");
  }

  function draw(canvas, { values, from, to, low, high, above, below = above, faint = () => false, hatch }) {
    const scale = devicePixelRatio || 1;
    const width = canvas.width = Math.round(canvas.clientWidth * scale);
    const height = canvas.height = Math.round(canvas.clientHeight * scale);
    const ctx = canvas.getContext("2d");
    const unknown = hatching(ctx, hatch, scale);
    const x = (i) => Math.max(0, Math.min(width, Math.round(((i - from) / (to - from)) * width)));

    for (let i = Math.max(0, Math.floor(from)); i < Math.min(values.length, Math.ceil(to)); i++) {
      const left = x(i), wide = Math.max(1, x(i + 1) - left);
      if (values[i] === null) {
        ctx.fillStyle = unknown;
        ctx.fillRect(left, 0, wide, height);
        continue;
      }
      const colors = values[i] < low ? below : above;
      const level = Math.min(1, Math.abs(values[i] - low) / (high - low || 1)) * colors.length;
      const full = Math.min(colors.length - 1, Math.floor(level));
      ctx.globalAlpha = faint(i) ? 0.45 : 1;
      if (full > 0) {
        ctx.fillStyle = colors[full - 1];
        ctx.fillRect(left, 0, wide, height);
      }
      const tall = Math.round((level - full) * height);
      if (full > 0) ctx.clearRect(left, height - tall, wide, tall); // so that faint bands do not mix
      ctx.fillStyle = colors[full];
      ctx.fillRect(left, height - tall, wide, tall);
      ctx.globalAlpha = 1;
    }
  }

  return { draw };
})();

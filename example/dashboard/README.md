# Dashboard examples

Open `cubism.html` in a browser. The pages need no server, no build and no network.

- **`cubism.html`** is the overview. It shows many series at once as horizon charts in the style of [Cubism](https://square.github.io/cubism/), without a library, and has several color themes. Latency can have a logarithmic scale, which shows a change of the normal latency also beside an incident. The link at the end of a row opens the charts of its database at the same time range.
- **`uplot.html`** is the detail: the dashboard of one database, drawn with [uPlot](https://github.com/leeoniya/uPlot).

All data is simulated. `mock.js` stands in for the `Reader`, with its default archives, choice of step, gaps and percentiles, and returns what an endpoint `GET /api/snapshot` could return. That endpoint does not exist yet, and `Snapshot` does not offer the buckets that the heatmap needs.

| File | Content |
| --- | --- |
| `mock.js` | The simulated data |
| `format.js`, `style.css` | Text, time axis and style of both pages |
| `horizon.js` | The horizon chart: one function that draws a row on a canvas |
| `cubism.js`, `themes.css` | The rows, the rule, the controls and the themes of `cubism.html` |
| `app.js` | Controls, tiles, tooltips and table of `uplot.html` |
| `charts-uplot.js` | The charts of `uplot.html` |
| `lib/` | uPlot 1.6.32 (MIT), unchanged |

To add a theme, write a block in `themes.css` and an option in the list `theme` of `cubism.html`. A theme has four colors from weak to strong for higher values, `--more`, and four for lower ones, `--less`.

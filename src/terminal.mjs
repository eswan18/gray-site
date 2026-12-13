// Real output of gray, the command-line client, as HTML: each run is a file of
// src/cli/, a command as typed ("$ gray ...") and then what it printed.
// Terminal.astro and a guide's ```terminal blocks (src/markdown.mjs) both draw
// it with this, so the two look alike.

const escape = (s) =>
  s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

/**
 * @param {string[]} runs files' contents, shown one after another
 * @param {string} label what the figure shows, for a screen reader
 */
export function terminalHtml(runs, label) {
  const code = runs
    .map((run, i) => {
      const [command, ...output] = run.replace(/\n+$/, "").split("\n");
      return (
        (i > 0 ? "\n" : "") +
        `<span class="text-muted select-none">$ </span>` +
        `<span class="font-medium text-fg">${escape(command.replace(/^\$ /, ""))}</span>\n` +
        `<span class="text-body">${escape(output.join("\n"))}</span>\n`
      );
    })
    .join("");
  return (
    `<figure class="overflow-hidden rounded-xl border border-line bg-raised" role="group" aria-label="${escape(label)}">` +
    `<pre class="overflow-x-auto px-4 py-4 text-[11.5px] leading-[1.65] sm:px-5 sm:text-[13px]"><code>${code}</code></pre>` +
    `</figure>`
  );
}

// License texts are hard-wrapped for 70 to 80 columns, which wraps a second time on a phone.
// For display only: join the lines that were broken for width. Only whitespace changes.
const WRAPPED = 64;
const STARTS_OWN_LINE = /^([*•-]|\(?([0-9]{1,2}|[a-z]|[ivx]+)[.)]\s|#|Copyright\b|===)/;

export function reflow(paragraph: string): string {
  let out = '';
  let previous = '';
  for (const line of paragraph.split('\n')) {
    const text = line.trim();
    if (!text) continue;
    const wrapped =
      previous.length + 1 + text.split(/\s+/)[0].length > WRAPPED &&
      !/^(\s{16,}|---|#)/.test(previous) && // centred headings, file markers, comments
      !STARTS_OWN_LINE.test(text);
    out += (out ? (wrapped ? ' ' : '\n') : '') + text;
    previous = line.trimEnd();
  }
  return out;
}

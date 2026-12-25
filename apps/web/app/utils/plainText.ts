const BLOCK_TAGS: ReadonlySet<string> = new Set(['P', 'UL', 'OL', 'LI', 'BR']);

export function plainText(html: string): string {
  if (html === '' || typeof DOMParser === 'undefined') return '';
  const parsed = new DOMParser().parseFromString(html, 'text/html');
  let out = '';
  const walk = (node: ChildNode): void => {
    if (node.nodeType === 3) {
      out += node.textContent ?? '';
      return;
    }
    const block = node.nodeType === 1
      && BLOCK_TAGS.has((node as Element).tagName);
    if (block) out += ' ';
    node.childNodes.forEach(walk);
    if (block) out += ' ';
  };
  parsed.body.childNodes.forEach(walk);
  return out.replace(/\s+/gu, ' ').trim();
}

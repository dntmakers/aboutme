export const MARK_WORD_LIMIT = 800;
export const MARK_BLOCK_LIMIT = 200;

export interface Segment {
  readonly text: string;
  readonly marked: boolean;
}

export type WordMarks
  = | { readonly skipped: true }
    | {
      readonly skipped: false;
      readonly current: readonly Segment[];
      readonly proposed: readonly Segment[];
      readonly added: number;
      readonly removed: number;
    };

export type RichTextMarks = {
  readonly current: string;
  readonly proposed: string;
} & (
  | { readonly skipped: true }
  | {
    readonly skipped: false;
    readonly changed: number;
    readonly added: number;
    readonly removed: number;
  }
);

export function commonPairs<T>(
  a: readonly T[],
  b: readonly T[],
): readonly (readonly [number, number])[] {
  const rows = a.length + 1;
  const cols = b.length + 1;
  const table = new Int32Array(rows * cols);
  for (let i = a.length - 1; i >= 0; i -= 1) {
    for (let j = b.length - 1; j >= 0; j -= 1) {
      table[i * cols + j] = a[i] === b[j]
        ? table[(i + 1) * cols + j + 1]! + 1
        : Math.max(table[(i + 1) * cols + j]!, table[i * cols + j + 1]!);
    }
  }
  const pairs: [number, number][] = [];
  let i = 0;
  let j = 0;
  while (i < a.length && j < b.length) {
    if (a[i] === b[j]) {
      pairs.push([i, j]);
      i += 1;
      j += 1;
    } else if (table[(i + 1) * cols + j]! >= table[i * cols + j + 1]!) {
      i += 1;
    } else {
      j += 1;
    }
  }
  return pairs;
}

export function words(text: string): readonly string[] {
  return text.split(/\s+/u).filter((word) => word !== '');
}

function segments(
  text: string,
  kept: ReadonlySet<number>,
): readonly Segment[] {
  const tokens = text.split(/(\s+)/u).filter((token) => token !== '');
  const flags: boolean[] = [];
  let index = 0;
  for (const token of tokens) {
    if (/^\s+$/u.test(token)) {
      flags.push(false);
    } else {
      flags.push(!kept.has(index));
      index += 1;
    }
  }
  tokens.forEach((token, at) => {
    if (/^\s+$/u.test(token) && flags[at - 1] && flags[at + 1]) {
      flags[at] = true;
    }
  });
  const result: { text: string; marked: boolean }[] = [];
  tokens.forEach((token, at) => {
    const last = result.at(-1);
    if (last !== undefined && last.marked === flags[at]) last.text += token;
    else result.push({ text: token, marked: flags[at]! });
  });
  return result;
}

export function wordMarks(current: string, proposed: string): WordMarks {
  const before = words(current);
  const after = words(proposed);
  if (before.length + after.length > MARK_WORD_LIMIT) {
    return { skipped: true };
  }
  const pairs = commonPairs(before, after);
  return {
    skipped: false,
    current: segments(current, new Set(pairs.map(([i]) => i))),
    proposed: segments(proposed, new Set(pairs.map(([, j]) => j))),
    added: after.length - pairs.length,
    removed: before.length - pairs.length,
  };
}

function inertLinks(body: HTMLElement): void {
  const document = body.ownerDocument;
  for (const anchor of [...body.querySelectorAll('a')]) {
    const link = document.createElement('span');
    link.setAttribute('data-link', '');
    link.append(...anchor.childNodes);
    const replacement: (Node | string)[] = [link];
    const href = anchor.getAttribute('href');
    if (href !== null && href !== '') {
      const address = document.createElement('span');
      address.setAttribute('data-link-address', '');
      address.textContent = href;
      replacement.push(' ', address);
    }
    anchor.replaceWith(...replacement);
  }
}

const BLOCK_TAGS = new Set(['P', 'UL', 'OL', 'LI']);

function wrapInlineRuns(body: HTMLElement): void {
  let run: HTMLElement | null = null;
  for (const node of [...body.childNodes]) {
    const block = node.nodeType === 1
      && BLOCK_TAGS.has((node as Element).tagName);
    const blank = node.nodeType === 3 && node.textContent?.trim() === '';
    if (block) {
      run = null;
    } else if (run !== null) {
      run.append(node);
    } else if (!blank) {
      run = body.ownerDocument.createElement('p');
      node.before(run);
      run.append(node);
    }
  }
}

function prepare(html: string): HTMLElement {
  const body = new DOMParser().parseFromString(html, 'text/html').body;
  inertLinks(body);
  wrapInlineRuns(body);
  return body;
}

export function inertRichText(html: string): string {
  return prepare(html).innerHTML;
}

interface Block {
  readonly element: Element;
  readonly signature: string;
  readonly words: number;
}

function blocks(body: HTMLElement): readonly Block[] {
  return [...body.querySelectorAll('p, li')]
    .filter((element) => element.tagName === 'LI'
      || element.closest('li') === null)
    .map((element) => {
      const copy = element.cloneNode(true) as Element;
      for (const list of [...copy.querySelectorAll('ul, ol')]) list.remove();
      const only = copy.children.length === 1 ? copy.children[0] : undefined;
      const inner = only?.tagName === 'P' ? only : copy;
      return {
        element,
        signature: inner.innerHTML.trim(),
        words: words(inner.textContent ?? '').length,
      };
    });
}

export function richTextMarks(
  current: string,
  proposed: string,
): RichTextMarks {
  const before = prepare(current);
  const after = prepare(proposed);
  const left = blocks(before);
  const right = blocks(after);
  const total = [...left, ...right].reduce((sum, item) => sum + item.words, 0);
  if (
    total > MARK_WORD_LIMIT
    || left.length + right.length > MARK_BLOCK_LIMIT
  ) {
    return {
      current: before.innerHTML,
      proposed: after.innerHTML,
      skipped: true,
    };
  }
  const pairs = commonPairs(
    left.map((block) => block.signature),
    right.map((block) => block.signature),
  );
  let changed = 0;
  let added = 0;
  let removed = 0;
  let i = 0;
  let j = 0;
  for (const [nextI, nextJ] of [...pairs, [left.length, right.length]]) {
    const gapLeft = nextI! - i;
    const gapRight = nextJ! - j;
    const paired = Math.min(gapLeft, gapRight);
    changed += paired;
    removed += gapLeft - paired;
    added += gapRight - paired;
    for (let at = i + paired; at < nextI!; at += 1) {
      left[at]!.element.setAttribute('data-mark', 'removed');
    }
    for (let at = j; at < nextJ!; at += 1) {
      right[at]!.element.setAttribute('data-mark', 'changed');
    }
    i = nextI! + 1;
    j = nextJ! + 1;
  }
  return {
    current: before.innerHTML,
    proposed: after.innerHTML,
    skipped: false,
    changed,
    added,
    removed,
  };
}

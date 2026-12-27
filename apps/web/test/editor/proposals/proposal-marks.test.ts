// @vitest-environment happy-dom
import { describe, expect, it } from 'vitest';

import {
  MARK_BLOCK_LIMIT,
  MARK_WORD_LIMIT,
  commonPairs,
  inertRichText,
  richTextMarks,
  wordMarks,
  words,
} from '../../../app/editor/proposalMarks';

const body = (html: string): HTMLElement => {
  const element = document.createElement('div');
  element.innerHTML = html;
  return element;
};
const marked = (html: string, kind: 'changed' | 'removed') =>
  [...body(html).querySelectorAll(`[data-mark="${kind}"]`)]
    .map((element) => element.textContent);

describe('commonPairs', () => {
  it('returns index pairs of a longest common subsequence', () => {
    expect(commonPairs(['a', 'b', 'c', 'd'], ['b', 'x', 'd']))
      .toEqual([[1, 0], [3, 2]]);
  });

  it('returns nothing when either side is empty', () => {
    expect(commonPairs([], ['a'])).toEqual([]);
    expect(commonPairs(['a'], [])).toEqual([]);
  });
});

describe('words', () => {
  it('splits on any white space', () => {
    expect(words('  led\n a  team ')).toEqual(['led', 'a', 'team']);
    expect(words('   ')).toEqual([]);
  });
});

describe('wordMarks', () => {
  const read = (current: string, proposed: string) => {
    const marks = wordMarks(current, proposed);
    if (marks.skipped) throw new Error('skipped');
    return marks;
  };

  it('marks added and removed words and keeps the text whole', () => {
    const marks = read('Software Engineer', 'Senior Software Developer');
    expect(marks.added).toBe(2);
    expect(marks.removed).toBe(1);
    expect(marks.current.filter((part) => part.marked))
      .toEqual([{ text: 'Engineer', marked: true }]);
    expect(marks.proposed.filter((part) => part.marked).map((p) => p.text))
      .toEqual(['Senior', 'Developer']);
    expect(marks.proposed.map((part) => part.text).join(''))
      .toBe('Senior Software Developer');
  });

  it('joins the space between two marked words into one mark', () => {
    const marks = read('Engineer', 'Lead Platform Engineer');
    expect(marks.proposed[0]).toEqual(
      { text: 'Lead Platform', marked: true });
  });

  it('keeps Vietnamese words with their marks', () => {
    const marks = read('Kỹ sư phần mềm', 'Trưởng nhóm phần mềm');
    expect(marks.proposed.filter((part) => part.marked).map((p) => p.text))
      .toEqual(['Trưởng nhóm']);
  });

  it('marks nothing for equal text and everything for new text', () => {
    expect(read('same text', 'same text').added).toBe(0);
    expect(read('', 'new text').proposed)
      .toEqual([{ text: 'new text', marked: true }]);
  });

  it('skips marks past the word limit counted over both sides', () => {
    const half = Array(MARK_WORD_LIMIT / 2).fill('a').join(' ');
    expect(wordMarks(half, half).skipped).toBe(false);
    expect(wordMarks(half, `${half} b`).skipped).toBe(true);
  });
});

describe('inertRichText', () => {
  it('replaces a link with its text and its address', () => {
    const result = body(inertRichText(
      '<p>See <a href="https://example.com/x">the <em>report</em></a>.</p>',
    ));
    expect(result.querySelector('a')).toBeNull();
    expect(result.querySelector('[data-link]')?.innerHTML)
      .toBe('the <em>report</em>');
    expect(result.querySelector('[data-link-address]')?.textContent)
      .toBe('https://example.com/x');
  });

  it('shows no address for a link without one', () => {
    const result = body(inertRichText('<p><a>text</a></p>'));
    expect(result.querySelector('[data-link-address]')).toBeNull();
  });

  it('wraps bare inline content in a paragraph', () => {
    expect(inertRichText('plain <strong>text</strong>'))
      .toBe('<p>plain <strong>text</strong></p>');
    expect(inertRichText('<ul><li>a</li></ul> tail'))
      .toBe('<ul><li>a</li></ul><p> tail</p>');
  });
});

describe('richTextMarks', () => {
  const read = (current: string, proposed: string) => {
    const marks = richTextMarks(current, proposed);
    if (marks.skipped) throw new Error('skipped');
    return marks;
  };

  it('marks a changed paragraph on the proposed side only', () => {
    const marks = read('<p>One</p><p>Two</p>', '<p>One</p><p>Three</p>');
    expect(marked(marks.proposed, 'changed')).toEqual(['Three']);
    expect(marked(marks.current, 'removed')).toEqual([]);
    expect([marks.changed, marks.added, marks.removed]).toEqual([1, 0, 0]);
  });

  it('marks an added list item and a removed one', () => {
    const added = read(
      '<ul><li><p>a</p></li></ul>',
      '<ul><li><p>a</p></li><li><p>b</p></li></ul>',
    );
    expect(marked(added.proposed, 'changed')).toEqual(['b']);
    expect(added.added).toBe(1);
    const removed = read('<p>a</p><p>b</p>', '<p>a</p>');
    expect(marked(removed.current, 'removed')).toEqual(['b']);
    expect(removed.removed).toBe(1);
  });

  it('counts a change of formatting or of a link address as a change', () => {
    expect(read('<p>a b</p>', '<p>a <strong>b</strong></p>').changed).toBe(1);
    expect(read(
      '<p><a href="https://one.example">x</a></p>',
      '<p><a href="https://two.example">x</a></p>',
    ).changed).toBe(1);
  });

  it('keeps a parent item unmarked when only its nested item changed', () => {
    const marks = read(
      '<ul><li><p>parent</p><ul><li><p>old</p></li></ul></li></ul>',
      '<ul><li><p>parent</p><ul><li><p>new</p></li></ul></li></ul>',
    );
    const changed = body(marks.proposed)
      .querySelectorAll('[data-mark="changed"]');
    expect(changed).toHaveLength(1);
    expect(changed[0]?.textContent).toBe('new');
  });

  it('skips marks past the word or block limit and keeps the text', () => {
    const many = (n: number) => '<p>w</p>'.repeat(n);
    const half = MARK_BLOCK_LIMIT / 2;
    expect(richTextMarks(many(half), many(half)).skipped).toBe(false);
    const over = richTextMarks(many(half), many(half + 1));
    expect(over.skipped).toBe(true);
    expect(body(over.proposed).querySelectorAll('p')).toHaveLength(half + 1);
    expect(over.proposed).not.toContain('data-mark');
    const long = `<p>${'w '.repeat(MARK_WORD_LIMIT + 1)}</p>`;
    expect(richTextMarks(long, long).skipped).toBe(true);
  });
});

import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const pages = [
  'app/pages/app/reviews.vue',
  'app/pages/app/review/[slug].vue',
];

describe('shared review pages', () => {
  it.each(pages)('%s loads only in the browser', (page) => {
    const source = readFileSync(page, 'utf8');
    expect(source).toContain('onMounted(');
    expect(source).not.toContain('useAsyncData');
    expect(source).not.toContain('useFetch');
  });
});

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { defineComponent, h } from 'vue';

import ReviewForm from '../../app/components/shared-review/ReviewForm.vue';
import type { SharedReviewApi } from '../../app/composables/sharedReviewApi';
import {
  useSharedReview,
  type SharedReviewController,
} from '../../app/composables/useSharedReview';
import type { Locale } from '../../app/i18n/locale';
import { sharedReviewCopy } from '../../app/i18n/shared-review';
import { partOptions } from '../../app/shared-review/anchors';
import { cleanText } from '../../app/shared-review/textRules';
import { setSiteLocale } from '../support/locale';
import {
  comment,
  failed,
  fakeApi,
  fakeAuth,
  ok,
  published,
  written,
} from './support';

const options = [
  { value: 'work', label: 'Work', sectionType: 'work' as const },
  { value: 'skill', label: 'Skills', sectionType: 'skill' as const },
];

async function mountForm(
  api: SharedReviewApi = fakeApi(),
  locale: Locale = 'en',
) {
  setSiteLocale(locale);
  let controller!: SharedReviewController;
  const wrapper = await mountSuspended(defineComponent({
    async setup() {
      controller = useSharedReview({
        slug: 'sample-person',
        auth: fakeAuth(),
        api,
      });
      await controller.load();
      return () => h(ReviewForm, { controller, locale, options });
    },
  }), { attachTo: document.body });
  await flushPromises();
  const send = async () => {
    await wrapper.get('[data-action="review-send"]').trigger('click');
    await flushPromises();
  };
  const add = async () => {
    await wrapper.get('[data-action="review-add-comment"]').trigger('click');
    await flushPromises();
  };
  return { wrapper, controller, send, add };
}

describe('what a paste brings along', () => {
  it.each([
    ['one\ttwo', 'one two'],
    ['one\u200btwo\u2060', 'onetwo'],
    ['a\u00adb\u200ec\ufeff', 'abc'],
    ['one\r\ntwo\rthree', 'one\ntwo\nthree'],
    ['one\u2028two\u2029three\u0085four', 'one\ntwo\nthree\nfour'],
    ['one\u3164two', 'one two'],
  ])('cleans %j', (raw, clean) => {
    expect(cleanText(raw)).toBe(clean);
  });

  it.each([
    '  Tiếng Việt có dấu,  hai dấu cách  ',
    'Vie\u0302\u0323t',
    'Great \u{1f469}\u200d\u{1f4bb} \u2764\ufe0f \u2764\ufe0e',
    'see www.example.com\u00a0now',
    'line\n\nline',
  ])('leaves the visible text of %j alone', (text) => {
    expect(cleanText(text)).toBe(text);
  });

  it('puts a name on one line', () => {
    expect(cleanText('Ada\nLovelace', true)).toBe('Ada Lovelace');
  });

  it('cleans pasted text at once and keeps the caret', async () => {
    const { wrapper, controller } = await mountForm();
    const field = wrapper.get('[data-review-overall]')
      .element as HTMLTextAreaElement;
    field.focus();
    field.value = 'one\ttwo\u200b, three';
    field.setSelectionRange(8, 8);
    field.dispatchEvent(new InputEvent('input', {
      bubbles: true,
      inputType: 'insertFromPaste',
    }));
    await flushPromises();
    expect(field.value).toBe('one two, three');
    expect(controller.draft.value.overall.body).toBe('one two, three');
    expect(field.selectionStart).toBe(7);
    wrapper.unmount();
  });

  it('waits for the field to be left while a person types', async () => {
    const { wrapper, controller } = await mountForm();
    const field = wrapper.get('[data-review-overall]')
      .element as HTMLTextAreaElement;
    field.value = 'Vie\u200b';
    field.dispatchEvent(new InputEvent('input', {
      bubbles: true,
      inputType: 'insertCompositionText',
    }));
    expect(field.value).toBe('Vie\u200b');
    field.dispatchEvent(new Event('change', { bubbles: true }));
    await flushPromises();
    expect(controller.draft.value.overall.body).toBe('Vie');
    wrapper.unmount();
  });

  it('sends clean text without blaming the writer', async () => {
    const save = vi.fn(async (..._args: unknown[]) => ok(written()));
    const { wrapper, controller, send } = await mountForm(
      fakeApi({ save } as never));
    controller.draft.value.name = 'Ada\u200b';
    controller.draft.value.overall.body = 'one\ttwo';
    await send();
    expect(save.mock.calls[0]![1]).toEqual({
      reviewerName: 'Ada',
      comments: [{ anchor: null, body: 'one two' }],
    });
    wrapper.unmount();
  });
});

describe('where the result of a send appears', () => {
  it.each([
    ['network', { kind: 'network' as const }],
    ['failed', failed(500)],
    ['busy', failed(429)],
    ['sessionEnded', failed(401)],
    ['changed', failed(412)],
    ['closedWhileWriting', failed(404)],
    ['accountFull', failed(409, 'review_account_full')],
    ['dailyLimit', failed(409, 'review_daily_limit')],
  ])('puts %s beside the buttons and focuses it', async (name, result) => {
    const { wrapper, controller, send } = await mountForm(
      fakeApi({ save: async () => result }));
    controller.draft.value.overall.body = 'Fine';
    await send();
    const banner = wrapper.get(`[data-banner="${name}"]`);
    expect(document.activeElement).toBe(banner.element);
    expect(wrapper.get('[data-review-actions]').element
      .contains(banner.element)).toBe(true);
    wrapper.unmount();
  });

  it('focuses the result again when the next send fails too', async () => {
    const { wrapper, controller, send } = await mountForm(
      fakeApi({ save: async () => ({ kind: 'network' }) }));
    controller.draft.value.overall.body = 'Fine';
    await send();
    wrapper.get<HTMLElement>('[data-action="review-send"]').element.focus();
    await send();
    expect(document.activeElement)
      .toBe(wrapper.get('[data-banner="network"]').element);
    wrapper.unmount();
  });
});

describe('a comment that was removed', () => {
  it.each(['en', 'vi'] as const)('comes back with Undo (%s)', async (
    locale,
  ) => {
    const copy = sharedReviewCopy[locale];
    const { wrapper, controller, add } = await mountForm(fakeApi(), locale);
    await add();
    await add();
    controller.setPart(controller.draft.value.comments[0]!.key, 'work');
    controller.setBody(controller.draft.value.comments[0]!.key, 'Long text');
    const key = controller.draft.value.comments[0]!.key;
    await flushPromises();
    await wrapper.get('[data-action="review-remove-comment"]')
      .trigger('click');
    await flushPromises();
    const note = wrapper.get('[data-comment-removed]');
    expect(note.text()).toContain(copy.commentRemoved);
    expect(controller.draft.value.comments).toHaveLength(1);
    const undo = note.get('[data-action="review-undo-remove"]');
    expect(undo.text()).toBe(copy.undo);
    await undo.trigger('click');
    await flushPromises();
    expect(controller.draft.value.comments[0])
      .toMatchObject({ key, part: 'work', body: 'Long text' });
    expect(document.activeElement?.id).toBe(`review-field-comment-${key}-body`);
    expect(wrapper.find('[data-comment-removed]').exists()).toBe(false);
    wrapper.unmount();
  });

  it('offers no Undo for an empty comment', async () => {
    const { wrapper, add } = await mountForm();
    await add();
    await wrapper.get('[data-action="review-remove-comment"]')
      .trigger('click');
    await flushPromises();
    expect(wrapper.find('[data-action="review-undo-remove"]').exists())
      .toBe(false);
    wrapper.unmount();
  });

  it('is announced each time', async () => {
    const { wrapper, add } = await mountForm();
    await add();
    await add();
    const remove = () => wrapper.get('[data-action="review-remove-comment"]')
      .trigger('click');
    await remove();
    await flushPromises();
    const first = wrapper.get('[data-review-status] span').element;
    await remove();
    await flushPromises();
    const second = wrapper.get('[data-review-status] span').element;
    expect(second.textContent).toBe(first.textContent);
    expect(second).not.toBe(first);
    wrapper.unmount();
  });
});

describe('Enter in the name field', () => {
  it('moves on and sends nothing', async () => {
    const save = vi.fn(async () => ok(written()));
    const { wrapper, controller } = await mountForm(
      fakeApi({ save } as never));
    controller.draft.value.overall.body = 'Half written';
    const name = wrapper.get('[data-review-name]');
    expect(name.attributes('enterkeyhint')).toBe('next');
    (name.element as HTMLElement).focus();
    await name.trigger('keydown', { key: 'Enter' });
    await wrapper.get('form').trigger('submit');
    await flushPromises();
    expect(save).not.toHaveBeenCalled();
    expect(wrapper.find('[data-banner]').exists()).toBe(false);
    expect(document.activeElement?.hasAttribute('data-review-overall'))
      .toBe(true);
    wrapper.unmount();
  });
});

describe('messages that outlive their cause', () => {
  it('clears a field error once the field changes', async () => {
    const { wrapper, controller, send, add } = await mountForm();
    await add();
    await send();
    const { key } = controller.draft.value.comments[0]!;
    expect(Object.keys(controller.errors.value)).toEqual(
      expect.arrayContaining([`comment:${key}:part`, `comment:${key}:body`]));
    await wrapper.get('[data-review-body]').setValue('Text');
    expect(controller.errors.value[`comment:${key}:body`]).toBeUndefined();
    expect(wrapper.find('[data-banner="fixErrors"]').exists()).toBe(true);
    const part = wrapper.get<HTMLSelectElement>('[data-review-part]');
    part.element.value = 'work';
    await part.trigger('change');
    expect(controller.errors.value).toEqual({});
    expect(wrapper.find('[data-banner="fixErrors"]').exists()).toBe(false);
    wrapper.unmount();
  });

  it('clears the whole-review error on any new text', async () => {
    const { wrapper, controller, send, add } = await mountForm();
    await send();
    expect(controller.errors.value.overall?.code).toBe('emptyReview');
    await add();
    await wrapper.get('[data-review-body]').setValue('Text');
    expect(controller.errors.value.overall).toBeUndefined();
    wrapper.unmount();
  });

  it('drops the sent banner on the first new edit', async () => {
    const { wrapper, send } = await mountForm();
    await wrapper.get('[data-review-overall]').setValue('Good start');
    await send();
    expect(wrapper.find('[data-banner="saved"]').exists()).toBe(true);
    await wrapper.get('[data-review-overall]').setValue('Good start.');
    expect(wrapper.find('[data-banner="saved"]').exists()).toBe(false);
    wrapper.unmount();
  });
});

describe('a part the resume no longer has', () => {
  it('leaves the list after the server refuses it', async () => {
    const publicResume = vi.fn(async () => ok(published));
    const { wrapper, controller, send, add } = await mountForm(fakeApi({
      publicResume,
      save: async () => failed(422, 'review_invalid', [
        { path: 'comments[0].anchor', code: 'anchor_unknown' },
      ]),
    }));
    await add();
    const { key } = controller.draft.value.comments[0]!;
    controller.setPart(key, 'work', 'work');
    controller.setBody(key, 'Text');
    expect(publicResume).toHaveBeenCalledTimes(1);
    await send();
    expect(controller.errors.value[`comment:${key}:part`]?.code)
      .toBe('partMissing');
    expect(publicResume).toHaveBeenCalledTimes(2);
    expect(controller.draft.value.comments[0]!.sectionType).toBe('work');
    wrapper.unmount();
  });

  it('carries its section type in every option', () => {
    const list = partOptions({
      content: { work: { sectionType: 'work', entries: [{ id: 'e1' }] } },
      customization: { layout: { sections: { main: ['work'], sidebar: [] } } },
    }, 'en');
    expect(list.map((item) => item.sectionType)).toEqual(['work', 'work']);
  });
});

describe('a send without a readable account', () => {
  it('says the connection failed, not that the session ended', async () => {
    const auth = fakeAuth();
    const api = fakeApi();
    const controller = useSharedReview({ slug: 'sample-person', auth, api });
    await controller.load();
    controller.draft.value.overall.body = 'Fine';
    (auth.csrfToken as { value: string | null }).value = null;
    (auth.authState as { value: string }).value = 'error';
    await controller.send();
    expect(api.save).not.toHaveBeenCalled();
    expect(controller.banner.value).toBe('network');
  });
});

describe('the words for one comment and for all of it', () => {
  beforeEach(() => setSiteLocale('vi'));

  it('names a comment nhận xét and the whole góp ý', async () => {
    const copy = sharedReviewCopy.vi;
    for (const text of [
      copy.comment, copy.commentLabel(1), copy.addComment,
      copy.removeComment(1), copy.commentRemoved, copy.commentsTitle,
      copy.choosePart, copy.resolvedHint, copy.rowDetail(3, 1, '09:00'),
    ]) {
      expect(text.toLowerCase()).toContain('nhận xét');
      expect(text.toLowerCase()).not.toMatch(/góp ý|mục/);
    }
    for (const locale of ['vi', 'en'] as const) {
      const { delete: remove, deleteTitle } = sharedReviewCopy[locale];
      expect(remove).toMatch(
        locale === 'vi' ? /toàn bộ góp ý/ : /all feedback/);
      expect(deleteTitle).toMatch(
        locale === 'vi' ? /toàn bộ góp ý/ : /all of this feedback/);
    }
  });

  it('counts one comment in the singular in English', () => {
    expect(sharedReviewCopy.en.rowDetail(1, 0, '09:00'))
      .toContain('1 comment,');
  });
});

describe('touch targets in the form', () => {
  it('are 44 px on a coarse pointer', async () => {
    const { wrapper, controller, send } = await mountForm(fakeApi({
      target: async () => ok({
        review: written([comment('c1', 'Text', 'work')]),
      }),
      save: async () => failed(412),
    }));
    await wrapper.get('[data-action="review-remove-comment"]')
      .trigger('click');
    controller.setOverall('Changed');
    await send();
    for (const name of [
      'review-add-comment', 'review-load-saved', 'review-keep-mine',
      'review-undo-remove',
    ]) {
      expect(wrapper.get(`[data-action="${name}"]`).classes(), name)
        .toContain('pointer-coarse:min-h-11');
    }
    wrapper.unmount();
  });
});

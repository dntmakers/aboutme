import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mountSuspended } from '@nuxt/test-utils/runtime';
import GuidePage from '../../app/pages/guide/mcp.vue';
import {
  addServerCommand,
  loginCommand,
  mcpServerUrl,
} from '../../app/i18n/guide';
import { setSiteLocale } from '../support/locale';

type Wrapper = Awaited<ReturnType<typeof mountSuspended>>;

const clipboardDescriptor = Object.getOwnPropertyDescriptor(
  navigator,
  'clipboard',
);

function stubClipboard(writeText: (text: string) => Promise<void>): void {
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: { writeText },
  });
}

function restoreClipboard(): void {
  if (clipboardDescriptor === undefined) {
    Reflect.deleteProperty(navigator, 'clipboard');
  } else {
    Object.defineProperty(navigator, 'clipboard', clipboardDescriptor);
  }
}

const mounted: Wrapper[] = [];

async function mountGuide(): Promise<Wrapper> {
  const wrapper = await mountSuspended(GuidePage);
  mounted.push(wrapper);
  return wrapper;
}

beforeEach(() => {
  setSiteLocale(undefined);
  clearNuxtData();
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
  restoreClipboard();
  vi.restoreAllMocks();
});

describe('guide mcp page structure', () => {
  it('keeps one h1, h2 per section, and h3 only inside Connect Claude',
    async () => {
      const wrapper = await mountGuide();
      const headings = wrapper.findAll('h1, h2, h3')
        .map((heading) => heading.element.tagName.toLowerCase());
      expect(headings).toEqual([
        'h1', 'h2', 'h2', 'h3', 'h3', 'h2', 'h2', 'h2', 'h2',
      ]);
      expect(wrapper.get('[data-page-title]').element.tagName)
        .toBe('H1');
    });

  it('renders in the site language, Vietnamese by default', async () => {
    const wrapper = await mountGuide();
    expect(wrapper.get('h1').text())
      .toBe('Kết nối trợ lý AI với aboutme.vn');

    setSiteLocale('en');
    const english = await mountGuide();
    expect(english.get('h1').text())
      .toBe('Connect your AI assistant to aboutme.vn');
    expect(english.text()).toContain('Add custom connector');
  });

  it.each([
    {
      locale: 'vi',
      can: 'Đánh giá một CV hoặc so sánh CV với tin tuyển dụng theo hướng '
        + 'dẫn của aboutme.vn. Tin tuyển dụng ở lại trong cuộc trò chuyện '
        + 'với trợ lý; aboutme.vn không nhận nội dung đó.',
      examples: [
        'Đánh giá CV “Backend 2026” của tôi theo hướng dẫn của aboutme.',
        'So sánh CV “Backend 2026” của tôi với tin tuyển dụng này theo '
        + 'hướng dẫn của aboutme: (dán tin vào đây)',
      ],
      note: 'Kết quả là gợi ý, không phải điểm số. Hãy kiểm tra từng ý '
        + 'trước khi dùng.',
    },
    {
      locale: 'en',
      can: 'Review a resume, or compare it with a job post, using '
        + 'aboutme.vn\'s guide. The job post stays in your chat with the '
        + 'assistant; aboutme.vn does not receive it.',
      examples: [
        'Review my resume “Backend 2026” with the aboutme guide.',
        'Compare my resume “Backend 2026” with this job post using the '
        + 'aboutme guide: (paste the post here)',
      ],
      note: 'The result is advice, not a score. Check each point before '
        + 'you use it.',
    },
  ] as const)('offers resume review and job comparison in $locale',
    async (copy) => {
      setSiteLocale(copy.locale);
      const wrapper = await mountGuide();
      const can = wrapper.findAll('[data-testid="guide-can"] li');
      expect(can[6]!.text()).toBe(copy.can);
      const examples = wrapper
        .findAll('[data-testid="guide-try-request"] li')
        .map((example) => example.text());
      expect(examples.slice(3, 5)).toEqual(copy.examples);
      expect(wrapper.get('[data-testid="guide-try-note"]').text())
        .toBe(copy.note);
    });

  it('numbers each Claude step list from 1', async () => {
    const wrapper = await mountGuide();
    const lists = wrapper.get('[data-testid="guide-claude"]').findAll('ol');
    const numbers = lists.map((list) => list.findAll('li')
      .map((item) => item.get('.guide-disk').text()));
    expect(numbers).toEqual([
      ['1', '2', '3', '4', '5', '6'],
      ['1', '2', '3'],
    ]);
  });

  it.each([
    {
      locale: 'vi',
      can: [
        'Đọc trang Kỹ năng của bạn để gợi ý khoảng trống và bước tiếp '
        + 'theo cho vị trí bạn nhắm tới. Đó là lời khuyên, không phải điểm '
        + 'số.',
        'Đặt câu hỏi luyện phỏng vấn từ CV, dự án và tin tuyển dụng bạn '
        + 'dán vào cuộc trò chuyện. aboutme.vn không lưu câu hỏi, câu trả '
        + 'lời hay tin tuyển dụng.',
      ],
      cannot:
        'Xác nhận một kỹ năng, gắn bằng chứng GitHub hoặc chấm điểm bạn. '
        + 'Bằng chứng do bạn tự gắn trong mục Dự án.',
      examples: [
        'Dựa trên CV “Backend 2026”, tôi cần làm gì để ứng tuyển vị trí '
        + 'Senior Backend Engineer? Hãy dùng hướng dẫn lộ trình nghề nghiệp '
        + 'của aboutme.',
        'Giúp tôi luyện phỏng vấn với CV “Backend 2026” và tin tuyển dụng '
        + 'này theo hướng dẫn của aboutme: (dán tin vào đây)',
      ],
    },
    {
      locale: 'en',
      can: [
        'Read your Skills page to suggest gaps and next steps for the '
        + 'role you want. It is advice, not a score.',
        'Ask interview practice questions drawn from your resume, your '
        + 'projects and a job post you paste in the chat. aboutme.vn keeps '
        + 'none of the questions, answers or the post.',
      ],
      cannot:
        'Confirm a skill, attach GitHub evidence, or score you. You '
        + 'attach evidence yourself under Projects.',
      examples: [
        'From my resume “Backend 2026”, what should I do next to apply '
        + 'for a Senior Backend Engineer role? Use the aboutme career path '
        + 'guide.',
        'Help me practice for an interview with my resume “Backend 2026” '
        + 'and this job post, using the aboutme guide: (paste the post '
        + 'here)',
      ],
    },
  ] as const)('offers career planning and interview practice in $locale',
    async (copy) => {
      setSiteLocale(copy.locale);
      const wrapper = await mountGuide();
      const can = wrapper.findAll('[data-testid="guide-can"] li');
      expect(can).toHaveLength(9);
      expect(can.slice(-2).map((item) => item.text())).toEqual(copy.can);
      const cannot = wrapper.findAll('[data-testid="guide-cannot"] li');
      expect(cannot).toHaveLength(6);
      expect(cannot.at(-1)!.text()).toBe(copy.cannot);
      const examples = wrapper
        .findAll('[data-testid="guide-try-request"] li')
        .map((item) => item.text());
      expect(examples).toHaveLength(7);
      expect(examples.slice(-2)).toEqual(copy.examples);
    });

  it('shows the exact server URL and Claude Code commands', async () => {
    const wrapper = await mountGuide();
    expect(mcpServerUrl).toBe('https://aboutme.vn/mcp');
    expect(wrapper.get('[data-testid="guide-url"]').text())
      .toContain(mcpServerUrl);
    expect(wrapper.get('[data-testid="guide-command-add"]').text())
      .toContain(addServerCommand);
    expect(addServerCommand).toBe(
      'claude mcp add --transport http --scope user aboutme '
      + 'https://aboutme.vn/mcp',
    );
    expect(wrapper.get('[data-testid="guide-command-login"]').text())
      .toContain(loginCommand);
    expect(loginCommand).toBe('claude mcp login aboutme');
  });

  it.each([
    {
      locale: 'vi',
      login: 'Đăng nhập. Trên trang aboutme.vn, kiểm tra bên yêu cầu truy '
        + 'cập là claude.ai và nơi quay lại là trợ lý trên máy tính này '
        + '(localhost), rồi chọn Cho phép. Bạn cần cho phép mỗi lần đăng '
        + 'nhập lại.',
      approve: 'Cho phép',
      remove: 'Để gỡ, chạy claude mcp remove aboutme, rồi vào Cài đặt > '
        + 'Trợ lý AI đã kết nối trên aboutme.vn để thu hồi quyền của Claude '
        + 'Code.',
      settings: ['Cài đặt', 'Trợ lý AI đã kết nối'],
      requirements: 'Để dùng https://aboutme.vn/mcp, trợ lý AI cần hỗ trợ '
        + 'MCP từ xa (Streamable HTTP) và đăng nhập OAuth. Trợ lý phải '
        + 'tự đăng ký hoặc dùng tài liệu mô tả ứng dụng (client ID metadata '
        + 'document) qua HTTPS.',
    },
    {
      locale: 'en',
      login: 'Sign in. On the aboutme.vn page, check that claude.ai is '
        + 'requesting access and you return to an assistant on this '
        + 'computer (localhost), then choose Allow. You need to allow it '
        + 'each time you sign in again.',
      approve: 'Allow',
      remove: 'To remove it, run claude mcp remove aboutme, then revoke '
        + 'Claude Code\'s access in aboutme.vn Settings > Connected AI '
        + 'assistants.',
      settings: ['Settings', 'Connected AI assistants'],
      requirements: 'To use https://aboutme.vn/mcp, an AI assistant needs '
        + 'remote MCP support (Streamable HTTP) and OAuth sign-in. It must '
        + 'support automatic client registration or use a client ID metadata '
        + 'document served over HTTPS.',
    },
  ] as const)('renders Claude Code consent, removal, and assistant '
    + 'requirements in $locale', async (copy) => {
    setSiteLocale(copy.locale);
    const wrapper = await mountGuide();
    const codeSteps = wrapper.get('[data-testid="guide-claude"]')
      .findAll('ol')[1]!.findAll('li');
    const login = codeSteps[1]!.get('p');
    expect(login.text()).toBe(copy.login);
    expect(login.get('.font-semibold').text()).toBe(copy.approve);
    expect(login.find('code').exists()).toBe(false);

    const remove = codeSteps[2]!.get('p');
    expect(remove.text()).toBe(copy.remove);
    expect(remove.get('code').text()).toBe('claude mcp remove aboutme');
    expect(remove.findAll('.font-semibold').map((part) => part.text()))
      .toEqual(copy.settings);

    const requirements = wrapper.get('[data-testid="guide-other-apps"]')
      .findAll('p')[0]!;
    expect(requirements.text()).toBe(copy.requirements);
    expect(requirements.get('code').text()).toBe(mcpServerUrl);
  });

  it('names the copy buttons in Vietnamese and English', async () => {
    const wrapper = await mountGuide();
    expect(wrapper.findAll('[aria-label="Sao chép địa chỉ"]')).toHaveLength(1);
    expect(wrapper.findAll('[aria-label="Sao chép lệnh"]')).toHaveLength(2);

    setSiteLocale('en');
    const english = await mountGuide();
    expect(english.findAll('[aria-label="Copy URL"]')).toHaveLength(1);
    expect(english.findAll('[aria-label="Copy command"]')).toHaveLength(2);
  });

  it('keeps one polite live region', async () => {
    const wrapper = await mountGuide();
    const regions = wrapper.findAll('[role="status"]');
    expect(regions).toHaveLength(1);
    expect(regions[0]?.attributes('aria-live')).toBe('polite');
  });

  it('makes every scrolling block focusable, named, and untranslated',
    async () => {
      const wrapper = await mountGuide();
      const blocks = wrapper.findAll('pre');
      expect(blocks.length).toBeGreaterThanOrEqual(3);
      for (const block of blocks) {
        expect(block.attributes('tabindex')).toBe('0');
        expect(block.attributes('aria-label')?.length).toBeGreaterThan(0);
        const code = block.find('code');
        expect(code.attributes('translate')).toBe('no');
      }
    });

  it('opens external links in the same tab with rel noopener noreferrer',
    async () => {
      const wrapper = await mountGuide();
      const external = wrapper.findAll('a[href^="http"]');
      expect(external.length).toBeGreaterThan(0);
      for (const link of external) {
        expect(link.attributes('rel')).toBe('noopener noreferrer');
        expect(link.attributes('target')).toBeUndefined();
      }
    });

  it('links Create an account, sign in, Privacy Policy, and Settings '
    + 'internally with no rel', async () => {
    const wrapper = await mountGuide();
    expect(wrapper.get('a[href="/register"]').attributes('rel'))
      .toBeUndefined();
    expect(wrapper.get('a[href="/login"]').attributes('rel')).toBeUndefined();
    expect(wrapper.get('a[href="/privacy"]').attributes('rel'))
      .toBeUndefined();
    expect(wrapper.get('a[href="/app/settings/sessions"]').attributes('rel'))
      .toBeUndefined();
  });

  it('reads only the public capabilities', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch');
    await mountGuide();
    expect(fetchSpy.mock.calls.map(([url]) => url))
      .toEqual(['/api/v1/capabilities']);
  });
});

describe('guide mcp page copy buttons', () => {
  it('copies the server URL and announces it', async () => {
    const wrapper = await mountGuide();
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubClipboard(writeText);

    await wrapper.get('[aria-label="Sao chép địa chỉ"]').trigger('click');
    expect(writeText).toHaveBeenCalledWith(mcpServerUrl);
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Đã sao chép địa chỉ máy chủ MCP.');
    });
  });

  it('copies each command without the $ prompt', async () => {
    const wrapper = await mountGuide();
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubClipboard(writeText);

    const addBlock = wrapper.get('[data-testid="guide-command-add"]');
    await addBlock.get('[aria-label="Sao chép lệnh"]').trigger('click');
    expect(writeText).toHaveBeenCalledWith(addServerCommand);
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Đã sao chép lệnh.');
    });
  });

  it('announces the failure sentence when the clipboard write rejects',
    async () => {
      const wrapper = await mountGuide();
      const writeText = vi.fn().mockRejectedValue(new Error('denied'));
      stubClipboard(writeText);

      await wrapper.get('[aria-label="Sao chép địa chỉ"]').trigger('click');
      await vi.waitFor(() => {
        expect(wrapper.text()).toContain(
          'Không sao chép được. Hãy chọn địa chỉ và tự sao chép.',
        );
      });
    });

  it.each([
    [
      'Vietnamese add command',
      undefined,
      'Sao chép lệnh',
      'guide-command-add',
      'Không sao chép được. Hãy chọn lệnh và tự sao chép.',
    ],
    [
      'Vietnamese login command',
      undefined,
      'Sao chép lệnh',
      'guide-command-login',
      'Không sao chép được. Hãy chọn lệnh và tự sao chép.',
    ],
    [
      'English add command',
      'en',
      'Copy command',
      'guide-command-add',
      'Could not copy. Select the command and copy it yourself.',
    ],
    [
      'English login command',
      'en',
      'Copy command',
      'guide-command-login',
      'Could not copy. Select the command and copy it yourself.',
    ],
  ] as const)('announces the command failure sentence for %s',
    async (_localeName, locale, copyLabel, testid, expected) => {
      setSiteLocale(locale);
      const wrapper = await mountGuide();
      const writeText = vi.fn().mockRejectedValue(new Error('denied'));
      stubClipboard(writeText);

      const command = wrapper.get(`[data-testid="${testid}"]`);
      await command.get(`[aria-label="${copyLabel}"]`).trigger('click');
      await vi.waitFor(() => {
        expect(wrapper.text()).toContain(expected);
      });
    });
});

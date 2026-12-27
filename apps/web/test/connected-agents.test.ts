import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { nextTick } from 'vue';
import { setResponseStatus } from 'h3';
import ConnectedAgents from '../app/components/settings/ConnectedAgents.vue';
import SessionsPage from '../app/pages/app/settings/sessions.vue';
import { registerCapabilities } from './support/capabilities';
import { setSiteLocale } from './support/locale';

registerCapabilities();

mockNuxtImport('navigateTo', () => vi.fn());

const me = {
  data: {
    user: {
      id: 'user-1',
      email: 'ada@example.com',
      name: 'Ada',
      avatarKey: null,
      hasPassword: true,
    },
    csrfToken: 'csrf-token',
    identities: [],
  },
};

const grant = {
  id: 'grant-1',
  clientName: '<img src=x onerror=alert(1)>',
  clientKind: 'cimd', clientHost: 'client.example',
  connected: true,
  scopes: ['resumes:read', 'resumes:write'],
  createdAt: '2026-09-01T09:00:00Z',
  lastUsedAt: null,
};

let meHandler: () => unknown = () => me;
let agentHandler: () => unknown = () => ({ data: { grants: [grant] } });
let agentStatus: number | null = null;
let failAgentAfterFirst = false;
let agentRequests = 0;
let deleteHandler: (
  event: Parameters<typeof setResponseStatus>[0],
) => unknown = (event) => {
  setResponseStatus(event, 204);
  return null;
};

registerEndpoint('/api/v1/me', () => meHandler());
registerEndpoint('/api/v1/me/agents', (event) => {
  agentRequests += 1;
  const status = failAgentAfterFirst && agentRequests > 1 ? 401 : agentStatus;
  if (status !== null) setResponseStatus(event, status);
  if (status === 401 && failAgentAfterFirst) {
    return { error: { code: 'session_required', message: 'secret' } };
  }
  return agentHandler();
});
registerEndpoint('/api/v1/me/agents/grant-1', {
  method: 'DELETE',
  handler: (event) => deleteHandler(event),
});

function registerCommon(grants: unknown = [grant]): void {
  registerEndpoint('/api/v1/sessions', () => ({ data: [] }));
  meHandler = () => me;
  agentHandler = () => ({ data: { grants } });
  agentStatus = null;
  failAgentAfterFirst = false;
  agentRequests = 0;
  deleteHandler = (event) => {
    setResponseStatus(event, 204);
    return null;
  };
}

describe('ConnectedAgents', () => {
  beforeEach(() => {
    setSiteLocale('en');
    registerCommon();
    vi.mocked(navigateTo).mockClear();
  });

  it(
    'renders hostile client names as text without ' + 'injecting elements',
    async () => {
      const wrapper = await mountSuspended(ConnectedAgents);
      await flushPromises();
      expect(wrapper.get('[data-testid="connected-agents"] h2').text()).toBe(
        'Connected AI assistants',
      );
      expect(
        wrapper.find('[data-testid="connected-agents"] [as]').exists(),
      ).toBe(false);
      expect(wrapper.text()).toContain(grant.clientName);
      expect(wrapper.get('[data-testid="agent-row"] h3').text()).toBe(
        `${grant.clientName} (client.example)`,
      );
      expect(wrapper.get('[data-testid="agent-client-host"]').text())
        .toBe('(client.example)');
      const host = wrapper.get('[data-testid="agent-client-host"]');
      expect(host.element.textContent).toBe(' (client.example)');
      expect(host.element.tagName).toBe('BDI');
      expect(host.attributes('dir')).toBe('ltr');
      expect(wrapper.find('[onerror]').exists()).toBe(false);
    },
  );

  it(
    'renders closed scopes, the date and an unused assistant',
    async () => {
      const wrapper = await mountSuspended(ConnectedAgents);
      await flushPromises();
      expect(wrapper.text()).toContain('Read resumes');
      expect(wrapper.text()).toContain('Write resumes');
      expect(wrapper.text()).toContain('Created September 1, 2026');
      expect(wrapper.text()).toContain('Never used');
      expect(wrapper.get('[datetime]').attributes('datetime')).toBe(
        grant.createdAt,
      );
    },
  );

  it('shows the date of the time zone the person is in', async () => {
    vi.stubEnv('TZ', 'Asia/Ho_Chi_Minh');
    registerCommon([{
      ...grant,
      createdAt: '2026-09-01T18:30:00Z',
      lastUsedAt: '2026-09-30T17:05:00Z',
    }]);
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    vi.unstubAllEnvs();
    expect(wrapper.text()).toContain('Created September 2, 2026');
    expect(wrapper.text()).toContain('Last used October 1, 2026');
  });

  it('names the assistant on its button and in the question', async () => {
    registerCommon([
      { ...grant, id: 'one', clientName: 'Claude' },
      { ...grant, clientName: 'Writer', connected: false },
    ]);
    const wrapper = await mountSuspended(ConnectedAgents, {
      attachTo: document.body,
    });
    await flushPromises();
    const buttons = wrapper.findAll('[data-testid="agent-revoke"]');
    expect(buttons.map((button) => button.attributes('aria-label')))
      .toEqual(['Revoke Claude\'s access', 'Withdraw changes from Writer']);
    expect(wrapper.get('[data-testid="agent-row"]').classes())
      .toContain('justify-items-start');
    await buttons[0]!.trigger('click');
    await flushPromises();
    expect(document.body.querySelector('[role="alertdialog"]')?.textContent)
      .toContain('Revoke Claude\'s access?');
    wrapper.unmount();
  });

  it('renders Vietnamese copy and local dates', async () => {
    setSiteLocale('vi');
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();

    expect(wrapper.get('[data-testid="connected-agents"] h2').text()).toBe(
      'Trợ lý AI đã kết nối',
    );
    expect(wrapper.text()).toContain('Đọc CV');
    expect(wrapper.text()).toContain('Chỉnh sửa CV');
    expect(wrapper.text()).toContain('Đã tạo ngày 1 tháng 9, 2026');
    expect(wrapper.text()).toContain('Chưa từng dùng');
    expect(wrapper.get('[data-testid="agent-row"] h3').text()).toBe(
      `${grant.clientName} (client.example)`,
    );
    const host = wrapper.get('[data-testid="agent-client-host"]');
    expect(host.element.textContent).toBe(' (client.example)');
    expect(host.element.tagName).toBe('BDI');
    expect(host.attributes('dir')).toBe('ltr');
  });

  it(
    'explains MCP in the empty state and links the MCP guide, not an '
    + 'external site',
    async () => {
      agentHandler = () => ({ data: { grants: [] } });
      const wrapper = await mountSuspended(ConnectedAgents);
      await flushPromises();
      expect(wrapper.text()).toContain('appears here after you connect it');
      const link = wrapper.get('[data-testid="agents-guide-link"]');
      expect(link.attributes('href')).toBe('/guide/mcp');
      expect(link.text()).toBe('See how to connect an AI assistant');
      expect(wrapper.findAll('[href]')).toHaveLength(1);
    },
  );

  it('links the MCP guide under the connected agent list too', async () => {
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    expect(wrapper.find('[data-testid="agent-row"]').exists()).toBe(true);
    const link = wrapper.get('[data-testid="agents-guide-link"]');
    expect(link.attributes('href')).toBe('/guide/mcp');
    expect(link.text()).toBe('See how to connect an AI assistant');
  });

  it('speaks Vietnamese for the connected-agents guide link', async () => {
    setSiteLocale('vi');
    agentHandler = () => ({ data: { grants: [] } });
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    expect(wrapper.get('[data-testid="agents-guide-link"]').text()).toBe(
      'Xem cách kết nối trợ lý AI',
    );
  });

  it(
    'shows fixed loading and unavailable copy with keyboard ' + 'Retry',
    async () => {
      agentHandler = () => ({
        error: { code: 'other', message: 'secret raw error' },
      });
      const wrapper = await mountSuspended(ConnectedAgents);
      expect(wrapper.text()).toContain('Loading connected AI assistants');
      await flushPromises();
      expect(wrapper.text())
        .toContain('Couldn\'t load your connected AI assistants');
      expect(wrapper.text()).not.toContain('secret raw error');
      expect(
        wrapper.get('[data-testid="agents-retry"]').attributes('data-slot'),
      ).toBe('button');
    },
  );

  it('retries a failed list successfully from the Retry button', async () => {
    agentStatus = 500;
    agentHandler = () => ({ error: { code: 'other', message: 'secret' } });
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    expect(wrapper.get('[data-testid="agents-error"]').exists()).toBe(true);

    agentStatus = null;
    agentHandler = () => ({ data: { grants: [grant] } });
    await wrapper.get('[data-testid="agents-retry"]').trigger('click');
    await flushPromises();
    expect(wrapper.find('[data-testid="agents-error"]').exists()).toBe(false);
    expect(wrapper.find('[data-testid="agent-row"]').exists()).toBe(true);
  });

  it(
    'navigates to login for an exact initial list session ' + 'failure',
    async () => {
      agentStatus = 401;
      agentHandler = () => ({
        error: { code: 'session_required', message: 'secret' },
      });
      await mountSuspended(ConnectedAgents);
      await flushPromises();
      expect(navigateTo).toHaveBeenCalledWith(
        '/login?next=%2Fapp%2Fsettings%2Fsessions');
    },
  );

  it(
    'opens, cancels, escapes, and returns focus from ' + 'confirmation',
    async () => {
      const wrapper = await mountSuspended(ConnectedAgents, {
        attachTo: document.body,
      });
      await flushPromises();
      const revoke = wrapper.get('[data-testid="agent-revoke"]');
      (revoke.element as HTMLButtonElement).focus();
      await revoke.trigger('click');
      await flushPromises();
      expect(
        document.body.querySelector('[role="alertdialog"]'),
      ).not.toBeNull();
      expect(document.activeElement?.textContent).toContain('Cancel');
      document.body
        .querySelector('[role="alertdialog"]')!
        .dispatchEvent(
          new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
        );
      await flushPromises();
      expect(document.body.querySelector('[role="alertdialog"]')).toBeNull();
      expect(document.activeElement).toBe(revoke.element);

      await revoke.trigger('click');
      await flushPromises();
      document.body
        .querySelector<HTMLButtonElement>(
          '[data-action="agent-revoke-cancel"]',
        )!
        .click();
      await flushPromises();
      expect(document.body.querySelector('[role="alertdialog"]')).toBeNull();
      expect(document.activeElement).toBe(revoke.element);
    },
  );

  it(
    'keeps the selected grant and request count while the revoke dialog '
    + 'changes language',
    async () => {
      setSiteLocale('vi');
      const wrapper = await mountSuspended(ConnectedAgents, {
        attachTo: document.body,
      });
      await flushPromises();
      await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
      await flushPromises();

      const english = document.body.querySelector<HTMLButtonElement>(
        '[role="alertdialog"] [aria-label="English"]',
      )!;
      english.dispatchEvent(new Event('pointerdown', { bubbles: true }));
      english.click();
      await flushPromises();

      const dialog = document.body.querySelector('[role="alertdialog"]')!;
      expect(dialog.textContent).toContain('Revoke access');
      expect(agentRequests).toBe(1);
      expect(wrapper.text()).toContain(grant.clientName);
      expect(wrapper.get('[data-testid="agent-client-host"]').text())
        .toBe('(client.example)');

      document.body.querySelector<HTMLButtonElement>(
        '[data-action="agent-revoke-cancel"]',
      )!.click();
      await flushPromises();
      wrapper.unmount();
    },
  );

  it(
    'confirms by keyboard, refreshes exactly, and closes a 404 ' + 'quietly',
    async () => {
      let gets = 0;
      let deletes = 0;
      agentHandler = () => {
        gets += 1;
        return { data: { grants: gets === 1 ? [grant] : [] } };
      };
      deleteHandler = (event) => {
        deletes += 1;
        setResponseStatus(event, 404);
        return { error: { code: 'not_found', message: 'raw' } };
      };
      const wrapper = await mountSuspended(ConnectedAgents);
      await flushPromises();
      await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
      document.body
        .querySelector<HTMLButtonElement>(
          '[data-action="agent-revoke-confirm"]',
        )!
        .click();
      await flushPromises();
      await flushPromises();
      await new Promise((resolve) => setTimeout(resolve, 20));
      expect(deletes).toBe(1);
      expect(gets).toBe(2);
      expect(document.body.querySelector('[role="alertdialog"]')).toBeNull();
      expect(wrapper.find('[data-testid="agents-error"]').exists()).toBe(false);
    },
  );

  it('revokes through the confirm dialog and returns focus', async () => {
    const wrapper = await mountSuspended(ConnectedAgents, {
      attachTo: document.body,
    });
    await flushPromises();
    const trigger = wrapper.get('[data-testid="agent-revoke"]');
    (trigger.element as HTMLButtonElement).focus();
    await trigger.trigger('click');
    await nextTick();
    const dialog = document.body.querySelector('[role="alertdialog"]')!;
    expect(dialog.textContent).toContain('Revoke access');
    document.body
      .querySelector<HTMLButtonElement>('[data-action="agent-revoke-confirm"]')!
      .click();
    await flushPromises();
    await new Promise((resolve) => setTimeout(resolve, 250));
    expect(document.body.querySelector('[role="alertdialog"]')).toBeNull();
    expect(document.activeElement).toBe(trigger.element);
    wrapper.unmount();
  });

  it.each([
    ['vi', 'Đã ngắt kết nối, còn thay đổi đang chờ', 'Hủy các thay đổi',
      'Hủy các thay đổi đang chờ?'],
    ['en', 'Disconnected, changes waiting', 'Withdraw changes',
      'Withdraw the waiting changes?'],
  ] as const)('withdraws the changes of a disconnected agent in %s', async (
    locale, label, action, title,
  ) => {
    setSiteLocale(locale);
    let grants: unknown[] = [
      { ...grant, id: 'live' }, { ...grant, connected: false },
    ];
    agentHandler = () => ({ data: { grants } });
    deleteHandler = (event) => {
      grants = grants.slice(0, 1);
      setResponseStatus(event, 204);
      return null;
    };
    const wrapper = await mountSuspended(ConnectedAgents, {
      attachTo: document.body,
    });
    await flushPromises();
    const [live, gone] = wrapper.findAll('[data-testid="agent-row"]');
    expect(live!.find('[data-testid="agent-disconnected"]').exists())
      .toBe(false);
    expect(gone!.get('[data-testid="agent-disconnected"]').text())
      .toBe(label);
    const look = gone!.get('[data-testid="agent-look-first"]');
    expect(look.text().replace(/\s+/gu, ' ')).toBe(locale === 'vi'
      ? 'Xem các thay đổi này trong CV hoặc Dự án trước khi hủy.'
      : 'Look at them in Resumes or Projects before you withdraw them.');
    expect(look.findAll('a').map((link) => link.attributes('href')))
      .toEqual(['/app/resumes', '/app/projects']);
    expect(live!.find('[data-testid="agent-look-first"]').exists())
      .toBe(false);
    expect(live!.get('h3').classes()).toContain('font-semibold');
    const button = gone!.get('[data-testid="agent-revoke"]');
    expect(button.text()).toBe(action);
    await button.trigger('click');
    await flushPromises();
    expect(document.body.querySelector('[role="alertdialog"] h2')?.textContent)
      .toContain(title);
    document.body.querySelector<HTMLButtonElement>(
      '[data-action="agent-revoke-confirm"]',
    )!.click();
    await vi.waitFor(() => expect(
      wrapper.findAll('[data-testid="agent-row"]')).toHaveLength(1));
    expect(wrapper.find('[data-testid="agent-disconnected"]').exists())
      .toBe(false);
    expect(document.activeElement)
      .toBe(wrapper.get('#agents-title').element);
    wrapper.unmount();
  });

  it('refreshes exactly once after a successful DELETE', async () => {
    let gets = 0;
    let deletes = 0;
    agentHandler = () => {
      gets += 1;
      return { data: { grants: gets === 1 ? [grant] : [] } };
    };
    deleteHandler = (event) => {
      deletes += 1;
      setResponseStatus(event, 204);
      return null;
    };
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
    await nextTick();
    document.body
      .querySelector<HTMLButtonElement>('[data-action="agent-revoke-confirm"]')!
      .click();
    await flushPromises();
    await flushPromises();
    expect(deletes).toBe(1);
    expect(gets).toBe(2);
    expect(wrapper.find('[data-testid="agent-row"]').exists()).toBe(false);
  });

  it(
    'preserves the row on unavailable revoke and prevents rapid '
    + 'double-submit',
    async () => {
      let deletes = 0;
      deleteHandler = (event) => {
        deletes += 1;
        return new Promise((resolve) => {
          setTimeout(() => {
            setResponseStatus(event, 500);
            resolve({ error: { code: 'other', message: 'raw' } });
          }, 5);
        });
      };
      const wrapper = await mountSuspended(ConnectedAgents);
      await flushPromises();
      await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
      const confirm = document.body.querySelector<HTMLButtonElement>(
        '[data-action="agent-revoke-confirm"]',
      )!;
      confirm.click();
      confirm.click();
      await new Promise((resolve) => setTimeout(resolve, 10));
      await flushPromises();
      await flushPromises();
      expect(deletes).toBe(1);
      expect(wrapper.find('[data-testid="agent-row"]').exists()).toBe(true);
      const dialog = document.body.querySelector('[role="alertdialog"]')!;
      expect(dialog.querySelector('[role="alert"]')?.textContent)
        .toContain('That didn\'t work. Try again.');
      expect(wrapper.find('[data-testid="agents-error"]').exists())
        .toBe(false);
      wrapper.unmount();
    },
  );

  it('keeps a pending revoke pending when the language changes', async () => {
    setSiteLocale('vi');
    let release: () => void = () => {};
    let deletes = 0;
    deleteHandler = () => new Promise((resolve) => {
      deletes += 1;
      release = () => resolve(null);
    });
    const wrapper = await mountSuspended(ConnectedAgents, {
      attachTo: document.body,
    });
    await flushPromises();
    await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
    document.body.querySelector<HTMLButtonElement>(
      '[data-action="agent-revoke-confirm"]',
    )!.click();
    await flushPromises();

    const english = document.body.querySelector<HTMLButtonElement>(
      '[role="alertdialog"] [aria-label="English"]',
    )!;
    english.dispatchEvent(new Event('pointerdown', { bubbles: true }));
    english.click();
    await flushPromises();

    const confirm = document.body.querySelector<HTMLButtonElement>(
      '[data-action="agent-revoke-confirm"]',
    )!;
    expect(deletes).toBe(1);
    expect(agentRequests).toBe(1);
    expect(confirm.disabled).toBe(true);
    expect(document.body.querySelector('[role="alertdialog"]')?.textContent)
      .toContain('Revoke access');

    release();
    await flushPromises();
    await flushPromises();
    wrapper.unmount();
  });

  it('navigates to login for an exact revoke session failure', async () => {
    deleteHandler = (event) => {
      setResponseStatus(event, 401);
      return { error: { code: 'session_required', message: 'secret' } };
    };
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
    await nextTick();
    document.body
      .querySelector<HTMLButtonElement>('[data-action="agent-revoke-confirm"]')!
      .click();
    await flushPromises();
    await vi.waitFor(() => {
      expect(navigateTo).toHaveBeenCalledWith(
        '/login?next=%2Fapp%2Fsettings%2Fsessions');
    });
  });

  it(
    'navigates to login when the post-success refresh loses the ' + 'session',
    async () => {
      let deletes = 0;
      agentHandler = () => {
        return { data: { grants: [grant] } };
      };
      deleteHandler = (event) => {
        deletes += 1;
        setResponseStatus(event, 204);
        return null;
      };
      const wrapper = await mountSuspended(ConnectedAgents);
      await flushPromises();
      failAgentAfterFirst = true;
      await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
      document.body
        .querySelector<HTMLButtonElement>(
          '[data-action="agent-revoke-confirm"]',
        )!
        .click();
      await flushPromises();
      await flushPromises();
      expect(deletes).toBe(1);
      expect(agentRequests).toBe(2);
      await vi.waitFor(() => {
        expect(navigateTo).toHaveBeenCalledWith(
          '/login?next=%2Fapp%2Fsettings%2Fsessions');
      });
    },
  );

  it('lists and revokes a grant that also holds project scopes', async () => {
    const projectScopeGrant = {
      ...grant,
      scopes: [
        'resumes:read',
        'resumes:write',
        'projects:read',
        'projects:write',
      ],
    };
    let gets = 0;
    let deletes = 0;
    agentHandler = () => {
      gets += 1;
      return { data: { grants: gets === 1 ? [projectScopeGrant] : [] } };
    };
    deleteHandler = (event) => {
      deletes += 1;
      setResponseStatus(event, 204);
      return null;
    };
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    expect(wrapper.find('[data-testid="agents-error"]').exists()).toBe(false);
    expect(wrapper.findAll('[data-testid="agent-row"]')).toHaveLength(1);
    expect(wrapper.get('[data-testid="agent-row"] h3').text()).toBe(
      `${grant.clientName} (client.example)`,
    );
    expect(
      wrapper
        .findAll('[data-testid="agent-row"] [data-slot="badge"]')
        .map((badge) => badge.text()),
    ).toEqual([
      'Read resumes',
      'Write resumes',
      'Read projects',
      'Write projects',
    ]);

    await wrapper.get('[data-testid="agent-revoke"]').trigger('click');
    await nextTick();
    document.body
      .querySelector<HTMLButtonElement>('[data-action="agent-revoke-confirm"]')!
      .click();
    await flushPromises();
    await flushPromises();
    expect(deletes).toBe(1);
    expect(gets).toBe(2);
    expect(wrapper.find('[data-testid="agent-row"]').exists()).toBe(false);
  });

  it('names project scopes in Vietnamese', async () => {
    setSiteLocale('vi');
    registerCommon([{
      ...grant,
      scopes: [
        'resumes:read',
        'resumes:write',
        'projects:read',
        'projects:write',
      ],
    }]);
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    expect(
      wrapper
        .findAll('[data-testid="agent-row"] [data-slot="badge"]')
        .map((badge) => badge.text()),
    ).toEqual(['Đọc CV', 'Chỉnh sửa CV', 'Đọc dự án', 'Chỉnh sửa dự án']);
  });

  it('integrates after password settings', async () => {
    const wrapper = await mountSuspended(SessionsPage);
    await flushPromises();
    expect(wrapper.text()).toContain('Signed-in devices');
    const agents = wrapper.get('[data-testid="connected-agents"]').element;
    const password = wrapper.get('[data-testid="password-settings"]').element;
    expect(
      password.compareDocumentPosition(agents)
      & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it('disables revoke before the CSRF token is available', async () => {
    const wrapper = await mountSuspended(ConnectedAgents);
    await flushPromises();
    meHandler = () => ({
      data: {
        ...me.data,
        csrfToken: null,
      },
    });
    await refreshNuxtData();
    await flushPromises();
    expect(wrapper.vm.csrfToken).toBe(null);
    expect(wrapper.get('[data-testid="agent-revoke"]').element.disabled).toBe(
      true,
    );
  });
});

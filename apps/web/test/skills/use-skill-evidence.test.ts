import { flushPromises } from '@vue/test-utils';
import { effectScope, type ComputedRef } from 'vue';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { useSkillEvidence } from '../../app/composables/useSkillEvidence';
import type { AuthState } from '../../app/composables/useAuth';
import {
  evidence,
  fakeApi,
  fakeAuth,
  ok,
  rateLimited,
  skill,
  unavailable,
} from './fixtures';

async function setup(
  results: ReturnType<typeof ok>[],
  initial: AuthState = 'authenticated',
) {
  const api = fakeApi();
  for (const result of results) api.read.mockResolvedValueOnce(result);
  const session = fakeAuth(initial);
  const navigate = vi.fn();
  const scope = effectScope();
  const state = scope.run(() => useSkillEvidence({
    api,
    auth: {
      ...session.auth,
      authState: session.state as unknown as ComputedRef<AuthState>,
    },
    navigate,
  }))!;
  await flushPromises();
  return { api, navigate, scope, session, state };
}

describe('useSkillEvidence', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('reads once when the session is ready', async () => {
    const { api, session, state } = await setup([ok()], 'loading');
    expect(state.view.value).toBe('loading');
    expect(api.read).not.toHaveBeenCalled();

    session.state.value = 'authenticated';
    await flushPromises();
    session.state.value = 'loading';
    await flushPromises();
    session.state.value = 'authenticated';
    await flushPromises();

    expect(state.view.value).toBe('ready');
    expect(api.read).toHaveBeenCalledTimes(1);
    expect(state.announcement.value).toBeNull();
  });

  it('filters by resume and state without another read', async () => {
    const { api, state } = await setup([ok()]);

    state.setResume('r2');
    expect(state.skills.value.map((item) => item.key)).toEqual(['kafka']);
    expect(state.counts.value)
      .toEqual({ all: 1, github: 0, project: 0, none: 1 });
    expect(state.announcement.value).toEqual({ kind: 'showing', count: 1 });

    state.setFilter('github');
    expect(state.skills.value).toEqual([]);
    expect(state.announcement.value).toEqual({ kind: 'showing', count: 0 });
    expect(api.read).toHaveBeenCalledTimes(1);
  });

  it('keeps the list during a reload and announces the end', async () => {
    const { api, state } = await setup([ok()]);
    let finish: (result: ReturnType<typeof ok>) => void = () => {};
    api.read.mockReturnValueOnce(new Promise((resolve) => {
      finish = resolve;
    }));

    const done = state.reload();
    expect(state.view.value).toBe('ready');
    expect(state.reloading.value).toBe(true);
    finish(ok());

    expect(await done).toBe(true);
    expect(state.reloading.value).toBe(false);
    expect(state.announcement.value).toEqual({ kind: 'reloaded' });
  });

  it('keeps a choice that still exists after a reload', async () => {
    const { state } = await setup([ok(), ok()]);
    state.setResume('r2');
    state.setFilter('none');

    await state.reload();

    expect(state.resumeId.value).toBe('r2');
    expect(state.filter.value).toBe('none');
  });

  it('returns to All resumes and All when a choice is gone', async () => {
    const { state } = await setup([ok(), ok(evidence({
      evidenceAvailable: false,
      resumes: [{ id: 'r1', title: 'Backend 2026', lng: 'en' }],
      skills: [skill({ evidence: 'project' })],
    }))]);
    state.setResume('r2');
    state.setFilter('github');

    await state.reload();

    expect(state.resumeId.value).toBeNull();
    expect(state.filter.value).toBe('all');
  });

  it('keeps the list and reports a failed reload', async () => {
    const { state } = await setup([ok(), unavailable]);

    expect(await state.reload()).toBe(false);

    expect(state.view.value).toBe('ready');
    expect(state.failure.value).toBe('unavailable');
    expect(state.skills.value).toHaveLength(2);
  });

  it('recovers from a failed first read', async () => {
    const { state } = await setup([unavailable, ok()]);
    expect(state.view.value).toBe('failed');

    expect(await state.reload()).toBe(true);

    expect(state.view.value).toBe('ready');
    expect(state.failure.value).toBeNull();
  });

  it('refuses a new read until Retry-After passes', async () => {
    vi.useFakeTimers();
    const { api, state } = await setup([rateLimited(30), ok()]);

    expect(state.failure.value).toBe('rate-limited');
    expect(state.blocked.value).toBe(true);
    expect(await state.reload()).toBe(false);
    expect(api.read).toHaveBeenCalledTimes(1);

    vi.advanceTimersByTime(30_000);

    expect(state.blocked.value).toBe(false);
    expect(await state.reload()).toBe(true);
  });

  it('does not block without Retry-After', async () => {
    const { state } = await setup([rateLimited(null)]);
    expect(state.blocked.value).toBe(false);
  });

  it('sends a lost session to sign in and back', async () => {
    const { navigate, session } = await setup([
      { kind: 'failed', failure: 'session-lost' },
    ]);

    expect(session.refresh).toHaveBeenCalledTimes(1);
    expect(navigate).toHaveBeenCalledTimes(1);
    expect(navigate).toHaveBeenCalledWith('/login?next=%2Fapp%2Fskills');
  });

  it('returns to the address it left', async () => {
    const navigate = vi.fn();
    const api = fakeApi();
    api.read.mockResolvedValue({ kind: 'failed', failure: 'session-lost' });
    const session = fakeAuth();
    effectScope().run(() => useSkillEvidence({
      api,
      auth: {
        ...session.auth,
        authState: session.state as unknown as ComputedRef<AuthState>,
      },
      navigate,
      returnPath: () => '/app/skills?evidence=none',
    }));
    await flushPromises();

    expect(navigate).toHaveBeenCalledWith(
      '/login?next=%2Fapp%2Fskills%3Fevidence%3Dnone');
  });

  it('leaves when the session ends elsewhere', async () => {
    const { navigate, session } = await setup([ok()]);

    session.state.value = 'anonymous';
    await flushPromises();

    expect(navigate).toHaveBeenCalledWith('/login?next=%2Fapp%2Fskills');
  });

  it('reads again after the session check failed', async () => {
    const { api, session, state } = await setup([ok()], 'error');
    expect(state.view.value).toBe('failed');
    session.refresh.mockImplementationOnce(async () => {
      session.state.value = 'authenticated';
    });

    expect(await state.reload()).toBe(true);

    expect(api.read).toHaveBeenCalledTimes(1);
    expect(state.view.value).toBe('ready');
  });
});

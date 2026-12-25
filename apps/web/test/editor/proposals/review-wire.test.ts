import { CURRENT_VERSION } from '@aboutme/schema/released';
import { describe, expect, it, vi } from 'vitest';

import { parseSummary } from '../../../app/editor/resumeApiParsing';
import {
  createRealtimeController,
  type RealtimeEventSource,
} from '../../../app/realtime/controller';
import { ownerProposalDecision } from '../../../app/realtime/owner';
import { createProposalSignal } from '../../../app/realtime/proposalSignal';
import { acceptedFixture } from '../fixture';

function source() {
  const listeners = new Map<string, (e: MessageEvent<string>) => void>();
  const events: RealtimeEventSource = {
    onopen: null,
    onerror: null,
    addEventListener: (type, listener) => listeners.set(type, listener),
    removeEventListener: () => {},
    close: () => {},
  };
  return {
    events,
    emit: (type: string, data: unknown) =>
      listeners.get(type)?.({ data: JSON.stringify(data) } as
        MessageEvent<string>),
  };
}

describe('owner proposal frames', () => {
  it('accepts only the frame of its own resume or project', () => {
    expect(ownerProposalDecision({ resume_id: 'r1' }, 'resume_id', 'r1'))
      .toBe('accept');
    expect(ownerProposalDecision({ resume_id: 'r2' }, 'resume_id', 'r1'))
      .toBe('ignore');
    expect(ownerProposalDecision({ project_id: 'p1' }, 'resume_id', 'r1'))
      .toBe('ignore');
    expect(ownerProposalDecision({}, 'resume_id', 'r1')).toBe('unknown');
    expect(ownerProposalDecision(
      { resume_id: 'r1', project_id: 'p1' }, 'resume_id', 'r1',
    )).toBe('unknown');
  });

  it('refetches on a matching frame and on every reconnect', () => {
    const stream = source();
    const signal = createProposalSignal();
    const unknown = vi.fn();
    const controller = createRealtimeController({
      url: '/api/v1/events',
      eventSourceFactory: () => stream.events,
      refetch: async () => ({ kind: 'unchanged' }),
      onRevision: () => 'ignore',
      onUnknownVersion: unknown,
      proposals: {
        decide: (value) => ownerProposalDecision(value, 'resume_id', 'r1'),
        refetch: signal.notify,
      },
    });
    controller.start();
    stream.events.onopen?.(new Event('open'));
    stream.emit('proposals', { version: 1, resume_id: 'r1' });
    stream.emit('proposals', { version: 1, resume_id: 'r2' });
    expect(signal.frames.value).toBe(2);
    stream.emit('proposals', { version: 2, resume_id: 'r1' });
    expect(unknown).toHaveBeenCalledOnce();
    controller.stop();
  });
});

describe('review fields of a summary', () => {
  const { metadata } = acceptedFixture();
  const value = {
    ...metadata, revision: '1', schemaVersion: CURRENT_VERSION,
  };

  it('keeps the setting and the pending count', () => {
    expect(parseSummary({
      ...value, reviewEnabled: false, pendingChangeCount: 2,
    })).toMatchObject({ reviewEnabled: false, pendingChangeCount: 2 });
  });

  it('keeps assistant review and feedback apart', () => {
    expect(parseSummary({
      ...value, reviewEnabled: true, feedbackEnabled: false,
    })).toMatchObject({ reviewEnabled: true, feedbackEnabled: false });
    expect(parseSummary({ ...value, feedbackEnabled: null }))
      .toMatchObject({ feedbackEnabled: null });
    expect(() => parseSummary({ ...value, feedbackEnabled: 'yes' })).toThrow();
  });

  it('refuses a bad count', () => {
    expect(() => parseSummary({ ...value, pendingChangeCount: -1 })).toThrow();
  });
});

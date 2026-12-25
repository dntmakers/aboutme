import { readdirSync, readFileSync } from 'node:fs';

import type { Resume } from '@aboutme/schema';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type { AttemptResult } from '../../app/editor/attempt';
import type { AtomicCommandIntent } from '../../app/editor/commands';
import { parseRevision } from '../../app/editor/revision';
import type { AcceptedResume, ResumeSnapshot } from '../../app/editor/types';
import { startingResume } from './fake-resume-server';
import { openEditor, type OpenEditor } from './held-write-editor';

const FIXTURES = 'test/editor/fixtures/queue';

interface Values {
  readonly title?: string;
  readonly fullName?: string;
  readonly headline?: string;
  readonly revision?: string;
  readonly entries?: Readonly<Record<string, string | null>>;
}

interface Answer {
  readonly kind:
    | 'normal'
    | 'lost'
    | 'unreachable'
    | 'serverError'
    | 'rateLimited'
    | 'invalid'
    | 'sessionLost'
    | 'keyReused';
  readonly retryAfterMs?: number;
  readonly change?: Values;
}

interface Check {
  readonly state?: string;
  readonly queued?: number;
  readonly conflicts?: number;
  readonly alert?: boolean;
  readonly sent?: number;
  readonly keys?: number;
  readonly ifMatch?: readonly string[];
  readonly gaps?: readonly number[];
  readonly log?: readonly ('read' | 'write')[];
  readonly shown?: Values;
  readonly server?: Values;
}

type Step
  = | { readonly edit: AtomicCommandIntent }
    | { readonly pass: number }
    | { readonly answers: readonly Answer[] }
    | { readonly reads: readonly { readonly kind: 'failed' }[] }
    | { readonly change: Values }
    | { readonly offline: boolean }
    | { readonly retry: true }
    | { readonly choose: 'latest' | 'mine' }
    | { readonly signIn: 'same' | 'other' }
    | { readonly restart: true }
    | { readonly check: Check; readonly only?: 'app' | 'web' };

interface Fixture {
  readonly start: Required<Values>;
  readonly cases: readonly {
    readonly name: string;
    readonly steps: readonly Step[];
  }[];
}

const FAILURES: Partial<Record<Answer['kind'], AttemptResult>> = {
  serverError: { kind: 'unknown', reason: 'server' },
  invalid: {
    kind: 'validation-rejected',
    issues: [{ path: 'personalDetails', code: 'invalid' }],
  },
  sessionLost: { kind: 'session-lost' },
  keyReused: { kind: 'idempotency-reuse' },
};

const STATES: Readonly<Record<string, string>> = {
  'dirty': 'unsaved',
  'session-lost': 'sessionLost',
};

function firstAccepted(start: Required<Values>): AcceptedResume {
  const base = startingResume();
  return {
    ...base,
    revision: parseRevision(start.revision),
    metadata: { ...base.metadata, title: start.title },
    document: {
      ...base.document,
      personalDetails: {
        ...base.document.personalDetails,
        fullName: start.fullName,
        headline: start.headline,
      },
      content: {
        work: {
          sectionType: 'work',
          entries: Object.entries(start.entries).map(([id, jobTitle]) => ({
            id,
            jobTitle: jobTitle!,
          })),
        },
      },
    },
  };
}

function changed(document: Resume, values: Values): Resume {
  const { entries = {}, fullName, headline } = values;
  const work = document.content.work;
  if (work?.sectionType !== 'work') throw new Error('no work section');
  return {
    ...document,
    personalDetails: {
      ...document.personalDetails,
      ...(fullName === undefined ? {} : { fullName }),
      ...(headline === undefined ? {} : { headline }),
    },
    content: {
      ...document.content,
      work: {
        ...work,
        entries: work.entries.flatMap((entry) => {
          const jobTitle = entries[entry.id];
          if (jobTitle === null) return [];
          return [jobTitle === undefined ? entry : { ...entry, jobTitle }];
        }),
      },
    },
  };
}

function valuesOf(
  from: ResumeSnapshot & { readonly revision?: string },
  wanted: Values,
): Values {
  const { personalDetails, content } = from.document;
  const all: Required<Values> = {
    title: from.metadata.title,
    fullName: personalDetails.fullName,
    headline: personalDetails.headline ?? '',
    revision: from.revision ?? '',
    entries: Object.fromEntries((content.work?.entries ?? []).map((entry) => [
      entry.id,
      'jobTitle' in entry ? entry.jobTitle ?? null : null,
    ])),
  };
  return Object.fromEntries(
    Object.entries(all).filter(([key]) => key in wanted),
  );
}

class Page {
  private readonly log: ('read' | 'write')[] = [];
  private readonly closed: OpenEditor[] = [];
  private offline = false;
  private editor: OpenEditor;

  constructor(start: Required<Values>) {
    this.editor = this.open(firstAccepted(start));
  }

  private open(initial: AcceptedResume): OpenEditor {
    const editor = openEditor(initial);
    const { dispatch, read } = editor.server.api;
    const answerWrite = dispatch.getMockImplementation()!;
    const answerRead = read.getMockImplementation()!;
    dispatch.mockImplementation((attempt) => {
      this.log.push('write');
      return answerWrite(attempt);
    });
    read.mockImplementation(async () => {
      this.log.push('read');
      return this.offline
        ? { kind: 'failed', reason: 'network' }
        : answerRead();
    });
    return editor;
  }

  private get sent() {
    return [...this.closed, this.editor].flatMap(({ server }) => server.sent);
  }

  async take(step: Step): Promise<void> {
    const { actions, server } = this.editor;
    if ('edit' in step) {
      this.editor.edit(step.edit);
    } else if ('pass' in step) {
      await vi.advanceTimersByTimeAsync(step.pass);
    } else if ('answers' in step) {
      step.answers.forEach((answer) => this.plan(answer));
    } else if ('reads' in step) {
      step.reads.forEach(() =>
        server.failNextRead({ kind: 'failed', reason: 'network' }));
    } else if ('change' in step) {
      server.otherWriter((document) => changed(document, step.change));
    } else if ('offline' in step) {
      this.offline = step.offline;
      server.loseEveryResponse(step.offline ? { applied: false } : undefined);
    } else if ('retry' in step) {
      await this.start(actions.retry(this.editor.record().attempt!.command.id));
    } else if ('choose' in step) {
      const conflict = this.editor.record().conflicts[0]!.id;
      await this.start(step.choose === 'mine'
        ? actions.applyMine(conflict, { kind: 'field' })
        : actions.acceptLatest(conflict));
    } else if ('signIn' in step) {
      this.editor.userId.value = step.signIn === 'same' ? 'owner-1' : 'owner-2';
      await this.start(actions.resumeAfterAuth());
    } else if ('restart' in step) {
      actions.stop();
      this.closed.push(this.editor);
      this.editor = this.open(server.stored);
    } else if ('check' in step) {
      if (step.only !== 'app') this.check(step.check);
    } else {
      throw new Error(`unknown step ${JSON.stringify(step)}`);
    }
  }

  private async start(action: Promise<void>): Promise<void> {
    void action;
    await vi.advanceTimersByTimeAsync(0);
  }

  private plan(answer: Answer): void {
    const { server } = this.editor;
    server.beforeNextWrite(() => {
      const { change, kind } = answer;
      if (change !== undefined) {
        server.otherWriter((document) => changed(document, change));
      }
      if (kind === 'normal') return;
      if (kind === 'lost' || kind === 'unreachable') {
        server.loseNextResponse({ applied: kind === 'lost' });
        return;
      }
      server.failNextWrite(kind === 'rateLimited'
        ? { kind: 'rate-limited', retryAfterMs: answer.retryAfterMs! }
        : FAILURES[kind]!);
    });
  }

  private check(wanted: Check): void {
    const { id, server, store } = this.editor;
    const record = this.editor.record();
    const state = store.saveStateFor(id);
    const sent = this.sent;
    const { attempt } = record;
    const seen: Required<Check> = {
      state: STATES[state] ?? state,
      queued: record.pending.length + (attempt === null ? 0 : 1),
      conflicts: record.conflicts.length,
      alert: attempt?.kind === 'unknown' && attempt.alert === true,
      sent: sent.length,
      keys: new Set(sent.map((write) => write.attempt.idempotencyKey)).size,
      ifMatch: sent.map((write) =>
        write.attempt.ifMatch!.replaceAll(/[^0-9]/g, '')),
      gaps: sent.slice(1).map(({ at }, index) => at - sent[index]!.at),
      log: this.log,
      shown: valuesOf(record.current, wanted.shown ?? {}),
      server: valuesOf(server.stored, wanted.server ?? {}),
    };
    for (const key of Object.keys(wanted)) expect(seen).toHaveProperty(key);
    expect(seen).toMatchObject(wanted);
    if (wanted.shown !== undefined) expect(seen.shown).toEqual(wanted.shown);
    if (wanted.server !== undefined) expect(seen.server).toEqual(wanted.server);
  }

  close(): void {
    this.editor.actions.stop();
  }
}

const files = readdirSync(FIXTURES)
  .filter((name) => name.endsWith('.json'))
  .sort();

beforeEach(() => {
  vi.useFakeTimers();
  vi.setSystemTime(0);
});

afterEach(() => {
  vi.useRealTimers();
});

it('finds the shared cases', () => {
  expect(files.length).toBeGreaterThanOrEqual(10);
});

describe.each(files)('%s', (file) => {
  const fixture = JSON.parse(
    readFileSync(`${FIXTURES}/${file}`, 'utf8'),
  ) as Fixture;

  it.each(fixture.cases)('$name', async ({ steps }) => {
    const page = new Page(fixture.start);
    for (const step of steps) await page.take(step);
    page.close();
  });
});

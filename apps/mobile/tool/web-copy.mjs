import { readFileSync } from 'node:fs';
import { registerHooks } from 'node:module';

registerHooks({
  resolve(specifier, context, next) {
    try {
      return next(specifier, context);
    } catch (error) {
      if (!specifier.startsWith('.')) throw error;
      return next(`${specifier}.ts`, context);
    }
  },
});

const catalogRoot = new URL('../../web/app/i18n/', import.meta.url);
const messageRoot = new URL('../lib/l10n/', import.meta.url);

const catalogs = [
  {
    prefix: 'shell',
    file: 'shell.ts',
    name: 'shellCopy',
    only: [
      'primaryNavigation', 'resumes', 'projects', 'views', 'settings',
      'localeLabel', 'logout',
    ],
  },
  { prefix: 'state', file: 'workspace.ts', name: 'workspaceCopy' },
  {
    prefix: 'list',
    file: 'resume-list.ts',
    name: 'resumeListCopy',
    skip: ['waitingAuth', 'sessionLost', 'relativeTime.date'],
  },
  {
    prefix: 'create',
    file: 'resume-create.ts',
    name: 'resumeCreateCopy',
    only: [
      'title', 'titleRequired', 'cap', 'createFailed', 'retryLater', 'creating',
      'uncertain', 'refreshList', 'abandon', 'resumeLanguage',
      'blankLanguageHint', 'language',
    ],
  },
  {
    prefix: 'editor',
    file: 'editor-shell.ts',
    name: 'editorShellCopy',
    skip: [
      'localeLabel', 'resizePanel', 'toggleOutline', 'document', 'structure',
      'design', 'templates', 'photo', 'sessionLostTitle',
      'sessionLostDescription', 'discardAndSignIn', 'openSignIn',
      'resumeAfterSignIn', 'sessionCheckTitle', 'sessionCheckDescription',
      'unknownWriteDescription', 'photoLoading', 'photoUnavailable', 'zoomFit',
      'zoomReset', 'zoomAnnounce', 'issueFor',
    ],
    codes: {
      conflictControl: [
        'apply-field', 'select-entry', 'recreate-entry', 'reopen-entry-order',
        'reopen-placement', 'reopen-crop', 'confirm-deletion', 'review-photo',
      ],
    },
  },
  {
    prefix: 'fields',
    file: 'editor-fields.ts',
    name: 'editorFieldsCopy',
    skip: [
      'entryCard.collapse', 'entryCard.expand', 'projectLinks.languageName',
    ],
  },
  {
    prefix: 'sections',
    file: 'editor-sections.ts',
    name: 'editorSectionsCopy',
    only: ['entry', 'sectionTypes'],
  },
  {
    prefix: 'controls',
    file: 'editor-controls.ts',
    name: 'editorControlsCopy',
    root: 'controls',
    only: [
      'addSection', 'addSectionTitle', 'cropInvalid', 'cropPosition',
      'customSectionInvalidId', 'deletePhotoDescription', 'deletePhotoTitle',
      'deleteSectionTitle', 'deleteSectionDescription', 'entryOrderChanged',
      'imageInvalid', 'imageLarge', 'imageType', 'noPhoto', 'opaquePhoto',
      'photoChanged', 'photoChangedCrop', 'photoPrecondition', 'photoPreview',
      'photoPreviewLoading', 'photoPreviewUnavailable',
      'photoRequestAttention', 'photoRequestUnknown', 'photoRetry',
      'photoStatusBusy', 'photoStatusRateLimited', 'photoUploadHint',
      'photoUploading', 'reopenCrop', 'reopenOrder', 'reopenPlacement',
      'sectionChanged', 'sectionCreateDuplicate', 'sectionMissing',
      'sectionPlacementChanged', 'sections', 'entryOrder', 'sectionName',
      'moveUp', 'moveDown', 'moveMain', 'moveSidebar', 'moveStart',
      'deleteSection', 'sectionType', 'column', 'main', 'sidebar', 'create',
      'cancel', 'deletePhoto', 'uploadPhoto', 'replacePhoto', 'photo',
      'cropPhoto', 'saveCrop', 'clearCrop', 'zoom',
    ],
  },
  {
    prefix: 'richText',
    file: 'editor-controls.ts',
    name: 'editorControlsCopy',
    root: 'richText',
  },
  {
    prefix: 'publish',
    file: 'publish.ts',
    name: 'publishCopy',
    skip: [
      'currentPassword', 'passwordAction', 'providerContinue', 'providerStart',
      'providerRetryAction', 'providerLink', 'providerReturn', 'providerRetry',
      'wrongPassword', 'reauthRateLimited', 'reauthUnavailable',
      'secondFactorIntro', 'secondFactorLink', 'secondFactorContinue',
      'secondFactorIncomplete', 'preview', 'failed.provider_disabled',
      'failed.provider_unavailable', 'failed.csrf_rejected',
      'blocked.partial-template', 'sessionLost', 'blocked.session-lost',
    ],
  },
  {
    prefix: 'history',
    file: 'editor-history.ts',
    name: 'editorHistoryCopy',
    skip: ['viewOnly', 'previewLabel', 'showing', 'backToEditing'],
  },
  {
    prefix: 'views',
    file: 'views.ts',
    name: 'viewsDetailCopy',
    skip: [
      'backToViews', 'headlineCount', 'headlineRest', 'chartDay', 'axisDay',
      'fullDay', 'monthName', 'realCount', 'count', 'previewLine',
    ],
  },
  {
    prefix: 'views',
    file: 'views.ts',
    name: 'viewsIndexCopy',
    only: ['emptyDescription'],
  },
  {
    prefix: 'projects',
    file: 'projects.ts',
    name: 'projectsCopy',
    skip: [
      'breadcrumb', 'technologiesHint', 'reauth', 'reauthIntro',
      'noReauthMethod', 'saveBar', 'save', 'saveFirst', 'leaveTitle', 'stay',
      'leave', 'languageName', 'languageChip', 'notLinked', 'sessionLost',
    ],
  },
  {
    prefix: 'devices',
    file: 'settings.ts',
    name: 'settingsCopy',
    only: [
      'devices', 'unknownDevice', 'userAgent', 'currentDevice', 'lastSeen',
      'logOut', 'logOutEverywhere', 'revokeFailed', 'logOutEverywhereFailed',
      'genericError',
    ],
  },
  {
    prefix: 'agents',
    file: 'agent-settings.ts',
    name: 'agentSettingsCopy',
    skip: ['localeLabel'],
  },
  {
    prefix: 'privacy',
    file: 'privacy-settings.ts',
    name: 'privacySettingsCopy',
    only: [
      'title', 'exportTitle', 'deleteTitle', 'deleteDescription',
      'deleteAction', 'deleteDialogTitle', 'deletionDisclosure',
      'deleteConfirmInput', 'cancel', 'checking', 'deleteError',
    ],
    codes: {
      deleteError: [
        'session-required', 'account-changed', 'rate-limited', 'unavailable',
      ],
    },
  },
  {
    prefix: 'evidence',
    file: 'project-evidence.ts',
    name: 'projectEvidenceCopy',
    only: ['section', 'labels', 'checked', 'ruleFailed', 'gone'],
  },
];

const zeroBased = new Set(['sectionsEntry']);

const counts = [1, 2, 7];

const pascal = (part) =>
  part
    .split(/[^A-Za-z0-9]+/)
    .filter(Boolean)
    .map((word) => word[0].toUpperCase() + word.slice(1))
    .join('');

const keyOf = (prefix, path) => prefix + path.split('.').map(pascal).join('');

const listed = (list, path) =>
  list.some((item) => path === item || path.startsWith(`${item}.`));

function closingBrace(text, open) {
  let depth = 0;
  for (let at = open; at < text.length; at += 1) {
    if (text[at] === '{') depth += 1;
    if (text[at] === '}') depth -= 1;
    if (depth === 0) return at;
  }
  throw new Error('unbalanced message');
}

function plural(text, count) {
  const forms = new Map();
  for (let at = 0; at < text.length;) {
    const open = text.indexOf('{', at);
    if (open < 0) break;
    const close = closingBrace(text, open);
    forms.set(text.slice(at, open).trim(), text.slice(open + 1, close));
    at = close + 1;
  }
  return forms.get(`=${count}`) ?? forms.get('other');
}

function render(message, values) {
  let output = '';
  for (let at = 0; at < message.length; at += 1) {
    if (message[at] !== '{') {
      output += message[at];
      if (message.startsWith('\'\'', at)) at += 1;
      continue;
    }
    const close = closingBrace(message, at);
    const [name, kind, ...rest] = message.slice(at + 1, close).split(',');
    const value = values[name.trim()];
    output += kind === undefined
      ? value
      : render(plural(rest.join(','), value), values);
    at = close;
  }
  return output;
}

function samples(key, placeholders) {
  const names = Object.keys(placeholders);
  return counts.map((count) => {
    const values = Object.fromEntries(
      names.map((name) => [
        name,
        placeholders[name].type === 'int' ? count : `<${name}>`,
      ]),
    );
    const given = names.map((name) =>
      zeroBased.has(key) && typeof values[name] === 'number'
        ? values[name] - 1
        : values[name]);
    return { values, given };
  });
}

function* leaves(catalog, copy, path = '') {
  if (path !== '') {
    if (catalog.skip !== undefined && listed(catalog.skip, path)) return;
    if (
      catalog.only !== undefined
      && !listed(catalog.only, path)
      && !catalog.only.some((item) => item.startsWith(`${path}.`))
    ) {
      return;
    }
  }
  const key = keyOf(catalog.prefix, path);
  const codes = catalog.codes?.[path];
  if (codes !== undefined) {
    for (const code of codes) yield [key + pascal(code), copy(code)];
  } else if (typeof copy === 'string' || typeof copy === 'function') {
    yield [key, copy];
  } else {
    for (const part of Object.keys(copy)) {
      if (part === '') continue;
      yield* leaves(catalog, copy[part], path === '' ? part : `${path}.${part}`);
    }
  }
}

const readMessages = (locale) =>
  JSON.parse(readFileSync(new URL(`app_${locale}.arb`, messageRoot), 'utf8'));

function differs(key, message, source, placeholders) {
  if (typeof source === 'string') return render(message, {}) !== source;
  return samples(key, placeholders).some(
    ({ values, given }) => render(message, values) !== source(...given),
  );
}

async function main() {
  const template = readMessages('vi');
  let compared = 0;
  let stale = 0;
  for (const locale of ['vi', 'en']) {
    const messages = readMessages(locale);
    for (const catalog of catalogs) {
      const module = await import(new URL(catalog.file, catalogRoot).href);
      const copy = module[catalog.name][locale];
      const root = catalog.root === undefined ? copy : copy[catalog.root];
      for (const [key, source] of leaves(catalog, root)) {
        if (messages[key] === undefined) continue;
        compared += 1;
        const placeholders = template[`@${key}`]?.placeholders ?? {};
        if (!differs(key, messages[key], source, placeholders)) continue;
        stale += 1;
        console.error(`differs from the web: ${locale} ${key}`);
      }
    }
  }
  console.log(`compared ${compared} messages with the web`);
  return stale === 0 && compared > 0 ? 0 : 1;
}

process.exitCode = await main();

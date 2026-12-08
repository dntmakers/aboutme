export const WORKER_ALLOWED_PACKAGES = [
  '@lucide/vue',
  '@vue/reactivity',
  '@vue/runtime-core',
  '@vue/runtime-dom',
  '@vue/server-renderer',
  '@vue/shared',
  'ajv',
  'ajv-formats',
  'vue',
] as const;

interface GuardModuleInfo {
  id: string;
  importers?: readonly string[];
  dynamicImporters?: readonly string[];
}

interface GuardContext {
  getModuleIds?: () => Iterable<string>;
  getModuleInfo?: (id: string) => GuardModuleInfo | null;
}

interface GuardBundleItem {
  type: string;
  moduleIds?: readonly string[];
}

export function extractNodeModulesPackage(
  moduleId: string,
): string | undefined {
  const cleaned = moduleId
    .replace(/^\0/u, '')
    .split(/[?#]/u, 1)[0]
    ?.replaceAll('\\', '/');
  if (cleaned === undefined) return undefined;
  const marker = '/node_modules/';
  let start = cleaned.lastIndexOf(marker);
  if (start !== -1) {
    start += marker.length;
  } else if (cleaned.startsWith('node_modules/')) {
    start = 'node_modules/'.length;
  } else {
    return undefined;
  }
  const rest = cleaned.slice(start);
  if (rest.length === 0) return '<invalid>';
  const parts = rest.split('/');
  const first = parts[0] ?? '';
  if (first.startsWith('@')) {
    const second = parts[1];
    return second === undefined || second.length === 0
      ? first
      : `${first}/${second}`;
  }
  return first;
}

function resolveImporter(
  context: GuardContext,
  id: string,
  recorded: Map<string, string>,
): string {
  const info = context.getModuleInfo?.(id);
  const importer = info?.importers?.[0]
    ?? info?.dynamicImporters?.[0]
    ?? recorded.get(id);
  return importer !== undefined && importer.length > 0 ? importer : '<entry>';
}

export function workerDependencyGuardPlugin(
  workerName: string,
  allowedPackages: readonly string[],
) {
  const allowed = new Set(allowedPackages);
  const recorded = new Map<string, string>();

  const checkIds = (
    context: GuardContext,
    ids: Iterable<string>,
  ): void => {
    for (const id of ids) {
      const pkg = extractNodeModulesPackage(id);
      if (pkg === undefined || allowed.has(pkg)) continue;
      const importer = resolveImporter(context, id, recorded);
      throw new Error(
        `${workerName} bundled disallowed package "${pkg}" `
        + `(imported by ${importer})`,
      );
    }
  };

  return {
    name: 'worker-dependency-guard',
    buildStart() {
      recorded.clear();
    },
    moduleParsed(info: GuardModuleInfo) {
      const importer = info.importers?.[0] ?? info.dynamicImporters?.[0] ?? '';
      if (!recorded.has(info.id) || importer.length > 0) {
        recorded.set(info.id, importer);
      }
    },
    buildEnd(this: GuardContext, error?: Error) {
      if (error !== undefined) return;
      checkIds(this, recorded.keys());
      if (this.getModuleIds !== undefined) {
        checkIds(this, this.getModuleIds());
      }
    },
    generateBundle(
      this: GuardContext,
      _options: unknown,
      bundle: Record<string, GuardBundleItem>,
    ) {
      for (const item of Object.values(bundle)) {
        if (item.moduleIds !== undefined) {
          checkIds(this, item.moduleIds);
        }
      }
    },
  };
}

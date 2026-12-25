import { PanelsTopLeft } from '@lucide/vue';
import { computed, type ComputedRef } from 'vue';

import { defaultSectionNames } from '../components/editor/sectionTypes';
import { iconFor } from '../components/resume/icons';
import type { EditorShellCopy } from '../i18n/editor-shell';
import type { ResumeRecord } from '../stores/resumes';

export function useEditorOutline(
  document: ComputedRef<ResumeRecord['current']['document']>,
  copy: ComputedRef<EditorShellCopy>,
) {
  return computed(() => {
    const placement = document.value.customization.layout.sections;
    return [
      {
        key: 'personal',
        label: copy.value.personalDetails,
        iconKey: 'user',
        icon: iconFor('user') ?? PanelsTopLeft,
      },
      ...[...placement.main, ...placement.sidebar].flatMap((key) => {
        const section = document.value.content[key];
        return section === undefined
          ? []
          : [
              {
                key,
                label:
                  section.displayName
                  ?? defaultSectionNames[section.sectionType],
                iconKey: section.iconKey ?? '',
                icon: iconFor(section.iconKey ?? '') ?? PanelsTopLeft,
              },
            ];
      }),
    ];
  });
}

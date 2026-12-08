import {
  externalizeNuxtBootstrap,
  stripNuxtDevErrorBadge,
} from '../utils/cspExternalize';

export default defineNitroPlugin((nitro) => {
  if (import.meta.dev) {
    // Nuxt 4.7 (nuxt/nuxt#36918) injects an inline dev badge script.
    nitro.hooks.hook('render:html', (html) => {
      html.head = stripNuxtDevErrorBadge(html.head);
    });
  }
  nitro.hooks.hook('render:response', (response, context) => {
    if (typeof response.body !== 'string') return;
    const runtimeConfig = useRuntimeConfig(context.event);
    response.body = externalizeNuxtBootstrap(response.body, {
      app: runtimeConfig.app,
      public: runtimeConfig.public,
    });
  });
});

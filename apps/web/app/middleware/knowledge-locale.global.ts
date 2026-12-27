import { knowledgeLocale } from '../knowledge/paths';

export default defineNuxtRouteMiddleware((to, from) => {
  if (import.meta.server) return;
  const language = knowledgeLocale(from.path);
  if (language === null || knowledgeLocale(to.path) !== null) return;
  useLocale().setLocale(language);
});

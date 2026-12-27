export function useFeedbackLink(open: () => void): void {
  const route = useRoute();
  if (route.query.panel !== 'feedback') return;
  open();
  const { panel: _panel, ...query } = route.query;
  void useRouter().replace({ query });
}

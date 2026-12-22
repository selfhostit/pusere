/**
 * Runs load each time the app comes back on screen: a phone cuts the live connection
 * while the app is in the background, so what changed meanwhile has to be read again.
 * Returns a function that stops it.
 * Its requests need `requestKey: null`, or PocketBase cancels one still running.
 */
export function onShown(load: () => void): () => void {
  const listener = () => {
    if (document.visibilityState === 'visible') load();
  };
  document.addEventListener('visibilitychange', listener);
  return () => document.removeEventListener('visibilitychange', listener);
}

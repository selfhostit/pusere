import { pb } from './pb';

/**
 * Downloads a file from an API route that streams it, like /api/app/export.zip. The
 * browser fetches it itself (so a large file never sits in this page's memory),
 * signed in with a short-lived file token.
 */
export async function download(path: string, params: Record<string, string> = {}) {
  const token = await pb.files.getToken();
  const q = new URLSearchParams({ ...params, token });
  const a = document.createElement('a');
  a.href = `${path}?${q}`;
  a.download = '';
  document.body.append(a);
  a.click();
  a.remove();
}

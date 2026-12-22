// The asks of the last day, to and from the signed-in person: the Ask button on each
// card and the requests above every screen share them.
import { showPerson } from '../../lib/events';
import { locate } from '../../lib/locate';
import { errorMessage, pb } from '../../lib/pb';
import { session } from '../../lib/session.svelte';
import { onShown } from '../../lib/shown';
import { askFromUrl, isOpen, latest, type Ask } from './asks';

class Asks {
  all = $state<Ask[]>([]);
  now = $state(new Date());
  /** The ask being answered, or the person being asked. */
  busy = $state('');
  error = $state('');
  #started = false;
  #me = $derived(session.user?.id ?? '');

  /** Asks for your location that can still be answered. */
  incoming = $derived(this.all.filter((a) => a.to === this.#me && isOpen(a, this.now)));

  /** Loads the asks and follows changes; safe to call from every component. */
  start() {
    if (this.#started) return;
    this.#started = true;
    this.#load()
      .then(() => this.#answerFromNotification())
      .catch((err) => {
        this.#started = false;
        this.error = errorMessage(err);
      });
    onShown(() => this.#load().catch(() => {}));
    pb.collection<Ask>('asks').subscribe('*', ({ action, record }) => {
      const before = this.all.find((a) => a.id === record.id);
      this.all = this.all.filter((a) => a.id !== record.id);
      if (action !== 'delete') this.all = [record, ...this.all];
      // your ask was answered with a location: show them on the map
      if (record.from === this.#me && record.status === 'shared' && before?.status === 'open') {
        showPerson(record.to);
      }
    });
    setInterval(() => (this.now = new Date()), 30_000);
  }

  /** Your newest ask to someone, if any. */
  mine(to: string): Ask | undefined {
    return latest(this.all, this.#me, to);
  }

  async ask(to: string) {
    await this.#run(to, () => pb.send<Ask>('/api/app/asks', { method: 'POST', body: { to } }));
  }

  async answer(ask: Ask, share: boolean) {
    await this.#run(ask.id, async () => {
      const body = share ? { share, ...(await locate()) } : { share };
      return pb.send<Ask>(`/api/app/asks/${ask.id}/answer`, { method: 'POST', body });
    });
  }

  async #run(busy: string, send: () => Promise<Ask>) {
    this.busy = busy;
    this.error = '';
    try {
      const ask = await send();
      this.all = [ask, ...this.all.filter((a) => a.id !== ask.id)];
    } catch (err) {
      // the phone's own message when it couldn't find where it is
      this.error = err instanceof Error && !('status' in err) ? err.message : errorMessage(err);
    } finally {
      this.busy = '';
    }
  }

  async #load() {
    const since = new Date(Date.now() - 24 * 3600 * 1000).toISOString().replace('T', ' ');
    this.all = await pb.collection<Ask>('asks').getFullList({
      filter: pb.filter('created >= {:since}', { since }),
      sort: '-created',
      requestKey: null,
    });
    this.now = new Date();
  }

  // a tap on Share or Not now in the notification opens the app with ?ask=…&action=…
  #answerFromNotification() {
    const fromUrl = askFromUrl(location.search);
    if (!fromUrl) return;
    history.replaceState(null, '', location.pathname + location.hash);
    const ask = this.all.find((a) => a.id === fromUrl.id);
    if (!ask || !isOpen(ask)) return;
    if (fromUrl.action === 'share') this.answer(ask, true);
    else if (fromUrl.action === 'decline') this.answer(ask, false);
  }
}

export const asks = new Asks();

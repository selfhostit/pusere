// The days of your history that others asked for or that you shared: the requests above
// every screen and the list in Settings share them.
import { timeZone } from '../../lib/days';
import { errorMessage, pb } from '../../lib/pb';
import { session } from '../../lib/session.svelte';
import { onShown } from '../../lib/shown';
import type { DayShare } from './history';

class DayShares {
  all = $state<DayShare[]>([]);
  now = $state(new Date());
  busy = $state(false);
  error = $state('');
  #started = false;

  /** Asks for one of your days that can still be answered. */
  asked = $derived(this.all.filter((s) => this.#open(s)));
  shared = $derived(this.all.filter((s) => s.status === 'shared'));

  /** Loads them and follows changes; safe to call from every component. */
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
    pb.collection<DayShare>('day_shares').subscribe('*', ({ action, record }) => {
      if (record.owner !== session.user?.id) return;
      this.all = this.all.filter((s) => s.id !== record.id);
      if (action !== 'delete') this.all = [record, ...this.all];
    });
    setInterval(() => (this.now = new Date()), 60_000);
  }

  answer(s: DayShare, share: boolean) {
    return this.#send(s, 'answer', { share, tz: timeZone() });
  }

  /** Takes a shared day back. */
  revoke(s: DayShare) {
    return this.#send(s, 'revoke');
  }

  async #send(s: DayShare, action: 'answer' | 'revoke', body?: Record<string, unknown>) {
    this.busy = true;
    this.error = '';
    try {
      const url = `/api/app/day-shares/${s.id}/${action}`;
      const res = await pb.send<DayShare>(url, { method: 'POST', body });
      this.all = [res, ...this.all.filter((x) => x.id !== s.id)];
    } catch (err) {
      this.error = errorMessage(err);
    } finally {
      this.busy = false;
    }
  }

  #open(s: DayShare): boolean {
    return s.status === 'open' && new Date(s.expires.replace(' ', 'T')) > this.now;
  }

  async #load() {
    const me = session.user?.id ?? '';
    this.all = await pb.collection<DayShare>('day_shares').getFullList({
      filter: pb.filter('owner = {:me}', { me }),
      sort: '-day',
      requestKey: null,
    });
    this.now = new Date();
  }

  // Share or Not now on the notification opens the app with ?day-share=…&action=…
  #answerFromNotification() {
    const q = new URLSearchParams(location.search);
    const id = q.get('day-share');
    if (!id) return;
    history.replaceState(null, '', location.pathname + location.hash);
    const s = this.all.find((x) => x.id === id);
    const action = q.get('action');
    if (s && this.#open(s) && (action === 'share' || action === 'decline')) {
      this.answer(s, action === 'share');
    }
  }
}

export const dayShares = new DayShares();

<script lang="ts">
  import { tick } from 'svelte';
  import QRCode from 'qrcode';
  import { errorMessage, pb } from '../../lib/pb';
  import { isAndroid } from '../../lib/platform';

  // Setting up a phone, one step after the other, until its first location arrives.
  // The apps come first: the setup holds the phone's token, which the server gives
  // only once, so nothing should send you away from this page after it is made.

  interface Setup {
    id: string;
    name: string;
    url: string;
    token: string;
    link: string;
  }

  let { reported, onclose }: { reported: (id: string) => boolean; onclose: () => void } = $props();

  let name = $state('');
  let setup = $state<Setup | null>(null);
  let qr = $state('');
  let busy = $state(false);
  let error = $state('');
  let load = $state<HTMLElement>();

  const here = isAndroid(navigator.userAgent);
  const connected = $derived(setup !== null && reported(setup.id));

  async function add(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      const made = await pb.send<Setup>('/api/app/devices', { method: 'POST', body: { name } });
      qr = await QRCode.toDataURL(made.link, { margin: 1, width: 240 });
      setup = made;
      await tick();
      load?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  function close() {
    if (setup && !connected && !confirm('Close the setup? Its code is only shown now.')) return;
    onclose();
  }
</script>

{#snippet step(n: number, title: string)}
  <h3 class="flex items-center gap-2 font-medium">
    <span
      class="flex size-6 shrink-0 items-center justify-center rounded-full bg-brand-600 text-xs font-bold text-white"
    >
      {n}
    </span>
    {title}
  </h3>
{/snippet}

{#snippet away(href: string, label: string)}
  <a
    class="text-brand-600 underline dark:text-brand-400"
    {href}
    target="_blank"
    rel="noopener noreferrer"
  >
    {label}
  </a>
{/snippet}

<ol class="flex flex-col gap-5 text-sm">
  <li class="flex flex-col gap-2">
    {@render step(1, 'Install two apps on the phone')}
    <p>
      <b>Tailscale</b> reaches your server from anywhere:
      {@render away(
        'https://play.google.com/store/apps/details?id=com.tailscale.ipn',
        'Google Play',
      )}. Sign in, then turn on <b>Always-on VPN</b> for it in Android's VPN settings.
    </p>
    <p>
      <b>OwnTracks</b> reports the location:
      {@render away(
        'https://play.google.com/store/apps/details?id=org.owntracks.android',
        'Google Play',
      )} or
      {@render away('https://f-droid.org/packages/org.owntracks.android/', 'F-Droid')}. Open it once
      and allow the location <b>all the time</b>, with <b>precise location</b> on.
    </p>
  </li>

  <li class="flex flex-col gap-2">
    {@render step(2, 'Let OwnTracks take a setup')}
    <p>
      In OwnTracks, open <b>Preferences</b> › <b>Remote Control</b> and turn on
      <b>Allow external configuration</b>. Older versions than 2.6 don't have this switch and don't
      need it.
    </p>
  </li>

  <li class="flex flex-col gap-2">
    {@render step(3, 'Add the phone')}
    {#if !setup}
      <form class="flex gap-2" onsubmit={add}>
        <input
          placeholder="Phone name, e.g. Pixel"
          bind:value={name}
          required
          maxlength="60"
          aria-label="Phone name"
        />
        <button class="btn-primary shrink-0" disabled={busy}>Add phone</button>
      </form>
    {:else}
      <div
        bind:this={load}
        class="flex flex-col items-center gap-3 rounded-lg bg-zinc-50 p-3 dark:bg-zinc-950"
      >
        {#if here}
          <a class="btn-primary w-full" href={setup.link}>Open in OwnTracks</a>
          <details class="w-full">
            <summary class="cursor-pointer text-zinc-500">{setup.name} is another phone</summary>
            <p class="my-2">Scan this with its camera.</p>
            <img
              class="mx-auto"
              src={qr}
              alt="OwnTracks setup code for {setup.name}"
              width="240"
              height="240"
            />
          </details>
        {:else}
          <p>Scan this with the camera of <b>{setup.name}</b>. It is only shown now.</p>
          <img src={qr} alt="OwnTracks setup code for {setup.name}" width="240" height="240" />
        {/if}
        <p class="w-full">
          In OwnTracks, tap <b>Apply</b> to save it. You can then turn
          <b>Allow external configuration</b> off again.
        </p>
        <details class="w-full">
          <summary class="cursor-pointer text-zinc-500">Set it up by hand</summary>
          <dl class="mt-2 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 break-all">
            <dt class="text-zinc-500">Mode</dt>
            <dd>HTTP</dd>
            <dt class="text-zinc-500">URL</dt>
            <dd>{setup.url}</dd>
            <dt class="text-zinc-500">Username</dt>
            <dd>{setup.id}</dd>
            <dt class="text-zinc-500">Password</dt>
            <dd class="font-mono">{setup.token}</dd>
          </dl>
        </details>
      </div>
    {/if}
    {#if error}<p class="text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
  </li>

  {#if setup}
    <li class="flex flex-col gap-2">
      {@render step(4, 'Keep it running')}
      <p>
        In Android's settings for OwnTracks, set the battery use to <b>Unrestricted</b>. Some makes
        stop background apps anyway: see
        {@render away('https://dontkillmyapp.com/', 'dontkillmyapp.com')} for yours.
      </p>
    </li>

    <li class="flex flex-col gap-2">
      {@render step(5, 'Send the first location')}
      <p>On the OwnTracks map, tap <b>Report Location</b>, the arrow at the top.</p>
      <div role="status">
        {#if connected}
          <p class="rounded-lg bg-green-600/10 p-3 font-medium text-green-800 dark:text-green-300">
            It works: {setup.name} is reporting. On the phone, turn on notifications in Pusere too, so
            Ask can reach it.
          </p>
        {:else}
          <p class="rounded-lg bg-zinc-100 p-3 text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300">
            Waiting for the first location from {setup.name}…
          </p>
        {/if}
      </div>
      {#if !connected}
        <details>
          <summary class="cursor-pointer text-zinc-500">Nothing arrives?</summary>
          <ul class="mt-2 flex list-disc flex-col gap-1 pl-5">
            <li>Tailscale is connected on the phone.</li>
            <li>
              OwnTracks' <b>Status</b> screen says what went wrong. <b>HTTP code 401</b> means the setup
              wasn't applied: remove the phone here and add it again.
            </li>
            <li>You haven't paused with recording off, under Privacy.</li>
          </ul>
        </details>
      {/if}
    </li>
  {/if}
</ol>

<button class="{connected ? 'btn-primary' : 'btn-secondary'} text-sm" onclick={close}>
  {connected ? 'Done' : setup ? 'Close' : 'Cancel'}
</button>

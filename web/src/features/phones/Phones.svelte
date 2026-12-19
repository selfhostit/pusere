<script lang="ts">
  import { onMount } from 'svelte';
  import type { RecordModel } from 'pocketbase';
  import QRCode from 'qrcode';
  import { errorMessage, pb } from '../../lib/pb';
  import { lastSeen } from '../../lib/time';

  interface Device extends RecordModel {
    name: string;
    last_seen: string;
    battery: number;
    charging: boolean;
  }

  interface Setup {
    id: string;
    name: string;
    url: string;
    token: string;
    link: string;
  }

  let devices = $state<Device[]>([]);
  let name = $state('');
  let setup = $state<Setup | null>(null);
  let qr = $state('');
  let busy = $state(false);
  let error = $state('');

  const collection = pb.collection<Device>('devices');

  onMount(() => {
    collection
      .getFullList({ sort: 'created' })
      .then((d) => (devices = d))
      .catch((err) => (error = errorMessage(err)));
    // a phone's first report updates its "last seen" here
    const unsubscribe = collection.subscribe('*', ({ action, record }) => {
      devices = devices.filter((d) => d.id !== record.id);
      if (action !== 'delete') devices = [...devices, record];
    });
    return () => unsubscribe.then((stop) => stop());
  });

  async function add(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      setup = await pb.send<Setup>('/api/app/devices', { method: 'POST', body: { name } });
      qr = await QRCode.toDataURL(setup.link, { margin: 1, width: 240 });
      name = '';
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  async function remove(device: Device) {
    if (!confirm(`Remove ${device.name}? It stops sharing its location.`)) return;
    try {
      await collection.delete(device.id);
      devices = devices.filter((d) => d.id !== device.id);
    } catch (err) {
      error = errorMessage(err);
    }
  }
</script>

<section class="card flex flex-col gap-3">
  <h2 class="font-semibold">Your phones</h2>
  <ul class="divide-y divide-zinc-200 dark:divide-zinc-800">
    {#each devices as device (device.id)}
      <li class="flex items-center gap-3 py-2">
        <div class="flex-1">
          <p>{device.name}</p>
          <p class="text-xs text-zinc-500">
            {lastSeen(device.last_seen)}{#if device.last_seen && device.battery > 0}
              · {device.battery}%{device.charging ? ', charging' : ''}{/if}
          </p>
        </div>
        <button class="btn-secondary px-3 py-1 text-sm" onclick={() => remove(device)}>
          Remove
        </button>
      </li>
    {:else}
      <li class="py-2 text-sm text-zinc-500">
        Add your phone so Pusere can show where you are. It reports with OwnTracks.
      </li>
    {/each}
  </ul>

  {#if setup}
    <div class="flex flex-col items-center gap-2 rounded-lg bg-zinc-50 p-3 dark:bg-zinc-900">
      <p class="text-sm">
        On <b>{setup.name}</b>, install OwnTracks and Tailscale, then open this link on the phone or
        scan the code with its camera. It is only shown now.
      </p>
      <img src={qr} alt="OwnTracks setup code for {setup.name}" width="240" height="240" />
      <a class="btn-primary" href={setup.link}>Open in OwnTracks</a>
      <details class="w-full text-sm">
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
      <button class="btn-secondary text-sm" onclick={() => (setup = null)}>Done</button>
    </div>
  {:else}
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
  {/if}
  {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
</section>

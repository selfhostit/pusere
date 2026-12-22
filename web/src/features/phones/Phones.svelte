<script lang="ts">
  import { onMount } from 'svelte';
  import type { RecordModel } from 'pocketbase';
  import { errorMessage, pb } from '../../lib/pb';
  import { onShown } from '../../lib/shown';
  import { lastSeen } from '../../lib/time';
  import PhoneSetup from './PhoneSetup.svelte';

  interface Device extends RecordModel {
    name: string;
    last_seen: string;
    battery: number;
    charging: boolean;
  }

  let devices = $state<Device[]>([]);
  let adding = $state(false);
  let error = $state('');

  const collection = pb.collection<Device>('devices');

  onMount(() => {
    const load = () =>
      collection.getFullList({ sort: 'created', requestKey: null }).then((d) => (devices = d));
    load().catch((err) => (error = errorMessage(err)));
    // coming back from OwnTracks, its first report may have been missed
    const stopShown = onShown(() => load().catch(() => {}));
    // a phone's first report updates its "last seen" here
    const unsubscribe = collection.subscribe('*', ({ action, record }) => {
      devices = devices.filter((d) => d.id !== record.id);
      if (action !== 'delete') devices = [...devices, record];
    });
    return () => {
      stopShown();
      unsubscribe.then((stop) => stop());
    };
  });

  const reported = (id: string) => devices.some((d) => d.id === id && !!d.last_seen);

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
            {lastSeen(device.last_seen)}{#if device.last_seen && device.battery > 0}{' '}· {device.battery}%{device.charging
                ? ', charging'
                : ''}{/if}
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

  {#if adding}
    <PhoneSetup {reported} onclose={() => (adding = false)} />
  {:else}
    <button class="btn-primary" onclick={() => (adding = true)}>Add a phone</button>
  {/if}
  {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
</section>

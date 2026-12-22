<script lang="ts">
  import { settings } from '../features';
  import { install } from '../lib/install.svelte';
  import { pb } from '../lib/pb';
  import Account from './Account.svelte';
  import Notifications from './Notifications.svelte';

  const version = pb
    .send<{ version: string }>('/api/app/info', {})
    .then((i) => i.version)
    .catch(() => '');
</script>

<main
  class="mx-auto flex max-w-md flex-col gap-4 px-4 pt-[max(1.5rem,env(safe-area-inset-top))] pb-8"
>
  <h1 class="text-2xl font-bold tracking-tight">Settings</h1>

  {#if install.canPrompt}
    <section class="card flex items-center justify-between gap-4">
      <p>Install this app for quick access from your home screen.</p>
      <button class="btn-primary shrink-0" onclick={() => install.install()}>Install</button>
    </section>
  {:else if install.needsIosSteps}
    <section class="card">
      <p>To install this app, tap <b>Share</b> in Safari, then <b>Add to Home Screen</b>.</p>
    </section>
  {/if}

  <Notifications />

  {#each settings as Section, i (i)}
    <Section />
  {/each}

  <Account />

  {#await version then v}
    {#if v}<p class="text-center text-xs text-zinc-500">Version {v}</p>{/if}
  {/await}
</main>

<script lang="ts">
  import { personActions, requests, screens } from '../features';
  import { session } from '../lib/session.svelte';
  import People from './People.svelte';
  import Settings from './Settings.svelte';
  import Tabs from './Tabs.svelte';

  // The signed-in app: one screen at a time, the tabs under it, and questions that wait
  // for an answer above it, whichever screen is open.
  let { route }: { route: string } = $props();

  const people = $derived(route === '#/people' && session.isOwner);
  const settings = $derived(people || route === '#/settings');
  const address = $derived(settings ? '#/settings' : screens[route] ? route : '#/');
  const screen = $derived(settings ? null : screens[address]());
</script>

<div class="flex h-dvh flex-col">
  <div
    class="pointer-events-none fixed inset-x-0 top-0 z-20 mx-auto flex max-w-md flex-col gap-2 px-3 pt-[max(0.75rem,env(safe-area-inset-top))]"
  >
    {#each requests as Request, i (i)}
      <Request />
    {/each}
  </div>

  <!-- the screen scrolls, not the page, so the tabs stay put -->
  <div class="min-h-0 flex-1 overflow-y-auto">
    {#if people}
      <People />
    {:else if settings}
      <Settings />
    {:else if screen}
      {#await screen then { default: Screen }}
        <Screen {personActions} />
      {:catch}
        <main class="mx-auto flex h-full max-w-sm flex-col items-center justify-center gap-4 px-6">
          <p class="text-center" role="alert">
            Could not open this screen. Check the connection to your server.
          </p>
          <button class="btn-secondary" onclick={() => location.reload()}>Try again</button>
        </main>
      {/await}
    {/if}
  </div>

  <Tabs route={address} />
</div>

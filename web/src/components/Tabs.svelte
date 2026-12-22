<script lang="ts">
  let { route }: { route: string } = $props();

  // line icons on a 24px grid, like the other selfhostit apps
  const tabs = [
    {
      href: '#/',
      label: 'Now',
      icon: 'M12 21s-7-6.2-7-11.5a7 7 0 0 1 14 0C19 14.8 12 21 12 21Zm0-9a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z',
    },
    {
      href: '#/history',
      label: 'History',
      icon: 'M12 7v5l3 2m6-2a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z',
    },
    {
      href: '#/settings',
      label: 'Settings',
      icon: 'M4 7h10m4 0h2M4 17h2m4 0h10M16 9a2 2 0 1 0 0-4 2 2 0 0 0 0 4ZM8 19a2 2 0 1 0 0-4 2 2 0 0 0 0 4Z',
    },
  ];
</script>

<nav
  class="shrink-0 border-t border-zinc-200 bg-white pb-[env(safe-area-inset-bottom)] dark:border-zinc-800 dark:bg-zinc-950"
>
  <div class="mx-auto grid max-w-md grid-cols-3">
    {#each tabs as t (t.href)}
      {@const current = route === t.href}
      <a
        href={t.href}
        class="flex flex-col items-center gap-0.5 py-2.5 text-xs font-medium {current
          ? 'text-brand-600 dark:text-brand-400'
          : 'text-zinc-500 dark:text-zinc-400'}"
        aria-current={current ? 'page' : undefined}
      >
        <svg
          viewBox="0 0 24 24"
          class="size-6"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path d={t.icon} />
        </svg>
        {t.label}
      </a>
    {/each}
  </div>
</nav>

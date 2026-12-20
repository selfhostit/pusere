<script lang="ts">
  import { onMount } from 'svelte';
  import { errorMessage, pb } from '../../lib/pb';
  import {
    addedText,
    canCancel,
    canUndo,
    importStatus,
    percent,
    undoQuestion,
    type ImportRecord,
  } from './imports';

  let imports = $state<ImportRecord[]>([]);
  let busy = $state('');
  let error = $state('');
  const collection = pb.collection<ImportRecord>('imports');

  onMount(() => {
    collection
      .getFullList({ sort: '-created' })
      .then((list) => (imports = list))
      .catch((err) => (error = errorMessage(err)));
    const unsubscribe = collection.subscribe('*', ({ action, record }) => {
      imports = imports.filter((i) => i.id !== record.id);
      if (action !== 'delete') {
        imports = [record, ...imports].sort((a, b) => b.created.localeCompare(a.created));
      }
    });
    return () => {
      unsubscribe.then((stop) => stop());
    };
  });

  async function upload(e: Event & { currentTarget: HTMLInputElement }) {
    const input = e.currentTarget;
    const file = input.files?.[0];
    if (!file) return;
    busy = 'upload';
    error = '';
    try {
      const res = await fetch('/api/app/imports', {
        method: 'POST',
        body: file,
        headers: { Authorization: pb.authStore.token, 'X-File-Name': file.name },
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Could not send the file.');
      }
      const rec: ImportRecord = await res.json();
      imports = [rec, ...imports.filter((i) => i.id !== rec.id)];
    } catch (err) {
      error = err instanceof Error ? err.message : 'Could not send the file.';
    } finally {
      busy = '';
      input.value = '';
    }
  }

  async function act(i: ImportRecord, action: 'confirm' | 'cancel' | 'undo') {
    if (action === 'undo' && !confirm(undoQuestion(i))) return;
    busy = i.id;
    error = '';
    try {
      await pb.send(`/api/app/imports/${i.id}/${action}`, { method: 'POST' });
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = '';
    }
  }
</script>

<div class="flex flex-col gap-2">
  <span>Import a location history</span>
  <p class="text-sm text-zinc-500">
    On Android, open Google Maps, then Settings, Personal content, Export Timeline data. For older
    history, go to takeout.google.com and choose Location History. A Pusere export zip works too.
    The file is deleted from the server once it has been read, and importing the same file twice
    adds nothing twice.
  </p>
  <input
    type="file"
    accept=".json,.zip"
    aria-label="File to import"
    disabled={busy === 'upload'}
    onchange={upload}
  />
  {#if busy === 'upload'}<p class="text-sm text-zinc-500">Sending the file…</p>{/if}

  {#if imports.length > 0}
    <ul class="flex flex-col gap-2">
      {#each imports as i (i.id)}
        <li class="flex flex-col gap-2 rounded-lg bg-zinc-500/10 p-3">
          <span class="text-sm font-medium break-all">{i.file_name}</span>
          {#if i.status === 'running'}
            <progress class="w-full" max="100" value={percent(i)}></progress>
          {/if}
          <span class="text-sm" class:text-red-600={i.status === 'failed'}>{importStatus(i)}</span>
          {#if i.status === 'failed' && canUndo(i)}
            <span class="text-sm text-zinc-500">{addedText(i)}</span>
          {/if}
          <div class="flex gap-2">
            {#if i.status === 'preview'}
              <button
                class="btn-primary"
                disabled={busy === i.id}
                onclick={() => act(i, 'confirm')}
              >
                Import
              </button>
            {/if}
            {#if canCancel(i)}
              <button
                class="btn-secondary"
                disabled={busy === i.id}
                onclick={() => act(i, 'cancel')}
              >
                Cancel
              </button>
            {/if}
            {#if canUndo(i)}
              <button class="btn-secondary" disabled={busy === i.id} onclick={() => act(i, 'undo')}>
                Undo
              </button>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  {/if}

  {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
</div>

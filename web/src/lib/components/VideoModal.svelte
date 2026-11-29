<script lang="ts">
  import { onMount } from 'svelte';
  import { displayTitle } from '../filters';
  import type { VideoView } from '../types';
  import { safeVideoUrls } from '../youtube';

  interface Props {
    video: VideoView;
    onclose: () => void;
  }

  let { video, onclose }: Props = $props();

  let dialog = $state<HTMLDivElement | null>(null);
  let closeButton = $state<HTMLButtonElement | null>(null);
  let localFile = $state(false);

  const title = $derived(displayTitle(video));
  const urls = $derived(safeVideoUrls(video));
  const couldEmbed = $derived(
    video.metadata.available && video.metadata.embeddable && urls.embedUrl !== null
  );
  const canEmbed = $derived(couldEmbed && !localFile);

  onMount(() => {
    localFile = window.location.protocol === 'file:';
    const previousFocus =
      document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    closeButton?.focus();

    return () => {
      document.body.style.overflow = previousOverflow;
      previousFocus?.focus();
    };
  });

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      event.preventDefault();
      onclose();
      return;
    }

    if (event.key !== 'Tab' || !dialog) return;

    const focusable = Array.from(
      dialog.querySelectorAll<HTMLElement>(
        'a[href], button:not([disabled]), iframe, [tabindex]:not([tabindex="-1"])'
      )
    ).filter((element) => element.getClientRects().length > 0);

    if (focusable.length === 0) return;

    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<div
  class="fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-6"
  data-testid="video-modal"
>
  <button
    type="button"
    tabindex="-1"
    aria-label="Close video (backdrop)"
    onclick={onclose}
    class="absolute inset-0 h-full w-full cursor-default bg-black/75 backdrop-blur-sm"
  ></button>

  <div
    bind:this={dialog}
    role="dialog"
    aria-modal="true"
    aria-labelledby="video-dialog-title"
    class="relative z-10 max-h-[calc(100dvh-1.5rem)] w-full max-w-3xl overflow-y-auto rounded-xl border border-slate-200 bg-white shadow-2xl sm:max-h-[calc(100dvh-3rem)] dark:border-white/10 dark:bg-[#14171c]"
  >
    <div
      class="flex items-start justify-between gap-3 border-b border-slate-200 p-4 dark:border-white/10"
    >
      <div class="min-w-0">
        <h2 id="video-dialog-title" class="line-clamp-2 text-base font-semibold leading-snug">
          {title}
        </h2>
        <p class="mt-1 truncate text-xs text-slate-500 dark:text-slate-400">
          {#if video.metadata.available}
            {video.metadata.channel || 'Unknown channel'}
          {:else}
            Metadata unavailable
          {/if}
        </p>
      </div>
      <button
        bind:this={closeButton}
        type="button"
        onclick={onclose}
        aria-label="Close video"
        class="shrink-0 rounded-lg border border-slate-200 px-3 py-2 text-sm text-slate-600 hover:bg-slate-100 dark:border-white/15 dark:text-slate-300 dark:hover:bg-white/10"
      >
        <span aria-hidden="true">✕</span>
      </button>
    </div>

    {#if canEmbed && urls.embedUrl}
      <div class="relative aspect-video bg-black">
        <iframe
          src={urls.embedUrl}
          title={`YouTube player: ${title}`}
          allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
          referrerpolicy="strict-origin-when-cross-origin"
          allowfullscreen
          class="absolute inset-0 h-full w-full border-0"
        ></iframe>
      </div>
    {:else}
      <div
        data-testid="embed-unavailable"
        class="flex min-h-40 flex-col items-center justify-center gap-2 bg-slate-100 px-6 py-10 text-center dark:bg-white/5"
      >
        <p class="text-sm font-medium">Embedding is unavailable for this video.</p>
        <p class="max-w-md text-xs text-slate-500 dark:text-slate-400">
          {#if localFile && couldEmbed}
            <span data-testid="local-file-notice">
              Embedded playback is unavailable when this page is opened directly from disk.
            </span>
          {:else if !video.metadata.available}
            The metadata could not be loaded, so the player cannot be shown.
          {:else}
            The video owner has disabled embedding, or the player URL is unavailable.
          {/if}
          You can still watch it on YouTube.
        </p>
      </div>
    {/if}

    <div class="flex flex-wrap items-center justify-between gap-3 p-4">
      {#if urls.watchUrl}
        <a
          href={urls.watchUrl}
          target="_blank"
          rel="noopener noreferrer"
          data-testid="modal-watch-link"
          class="inline-flex min-h-10 items-center rounded-lg bg-sky-600 px-4 py-2 text-sm font-semibold text-white hover:bg-sky-500"
        >
          Open on YouTube <span aria-hidden="true">↗</span>
        </a>
      {:else}
        <span class="text-sm text-slate-500">YouTube link unavailable for this entry.</span>
      {/if}
      <span class="font-mono text-xs text-slate-400 dark:text-slate-500">{video.id}</span>
    </div>

    {#if video.tags.length > 0}
      <ul class="flex flex-wrap gap-1.5 px-4 pb-4" aria-label="Tags">
        {#each video.tags as tag}
          <li
            class="rounded-full bg-slate-100 px-2 py-0.5 text-xs text-slate-600 dark:bg-white/10 dark:text-slate-300"
          >
            {tag}
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</div>

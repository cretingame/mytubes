<script lang="ts">
  import { displayTitle } from '$lib/filters';
  import type { VideoView } from '$lib/types';
  import { safeThumbnailUrl, safeVideoUrls } from '$lib/youtube';

  interface Props {
    video: VideoView;
    onopen: (video: VideoView, trigger: HTMLElement) => void;
  }

  let { video, onopen }: Props = $props();

  let thumbnailFailed = $state(false);

  const thumbnail = $derived(safeThumbnailUrl(video.metadata.thumbnailUrl));
  const showThumbnail = $derived(thumbnail !== null && !thumbnailFailed);
  const title = $derived(displayTitle(video));
  const isShort = $derived(video.metadata.type === 'short');
  const urls = $derived(safeVideoUrls(video));

  function open(event: MouseEvent & { currentTarget: HTMLButtonElement }) {
    onopen(video, event.currentTarget);
  }
</script>

<article
  class="group overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm transition-shadow hover:shadow-md motion-reduce:transition-none dark:border-white/10 dark:bg-white/5 dark:hover:bg-white/10"
  data-testid={video.metadata.available ? 'video-card' : 'metadata-unavailable-card'}
>
  <button
    type="button"
    onclick={open}
    aria-label={`Play ${title}${isShort ? ' (Short)' : ''}`}
    class="block w-full cursor-pointer text-left"
  >
    <div
      class="relative overflow-hidden bg-slate-200 dark:bg-slate-800 {isShort
        ? 'aspect-[9/16]'
        : 'aspect-video'}"
    >
      {#if showThumbnail}
        <img
          src={thumbnail as string}
          alt={`Thumbnail for ${title}`}
          loading="lazy"
          decoding="async"
          onerror={() => (thumbnailFailed = true)}
          class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-[1.02] motion-reduce:transition-none motion-reduce:group-hover:scale-100"
        />
      {:else}
        <div
          data-testid="thumbnail-fallback"
          class="flex h-full w-full items-center justify-center bg-gradient-to-br from-slate-700 to-slate-900 p-4 text-center"
        >
          <span class="break-all font-mono text-xs tracking-wide text-slate-300">{video.id}</span>
        </div>
      {/if}

      {#if video.metadata.durationLabel}
        <span
          data-testid="duration-badge"
          class="absolute bottom-2 right-2 rounded bg-black/80 px-1.5 py-0.5 font-mono text-[11px] font-medium text-white"
        >
          {video.metadata.durationLabel}
        </span>
      {/if}

      {#if isShort}
        <span
          data-testid="shorts-badge"
          class="absolute left-2 top-2 rounded bg-rose-600/90 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white"
        >
          Shorts
        </span>
      {/if}

      {#if video.favorite}
        <span
          class="absolute right-2 top-2 rounded bg-black/60 px-1.5 py-0.5 text-xs text-amber-300"
          title="Favourite"
        >
          <span aria-hidden="true">★</span><span class="sr-only">Favourite</span>
        </span>
      {/if}
    </div>

    <div class="p-3">
      <h3
        class="line-clamp-2 text-sm font-semibold leading-snug text-slate-900 dark:text-slate-100"
      >
        {title}
      </h3>

      {#if !video.metadata.available}
        <p
          data-testid="metadata-unavailable"
          class="mt-1 text-xs text-amber-600 dark:text-amber-400"
        >
          Metadata unavailable
        </p>
      {:else if video.metadata.channel}
        <p class="mt-1 truncate text-xs text-slate-500 dark:text-slate-400">
          {video.metadata.channel}
        </p>
      {/if}

      {#if video.tags.length > 0}
        <ul class="mt-2 flex flex-wrap gap-1" aria-label="Tags">
          {#each video.tags.slice(0, 3) as tag}
            <li
              class="rounded-full bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-600 dark:bg-white/10 dark:text-slate-300"
            >
              {tag}
            </li>
          {/each}
          {#if video.tags.length > 3}
            <li class="px-1 py-0.5 text-[10px] text-slate-500 dark:text-slate-400">
              +{video.tags.length - 3}
            </li>
          {/if}
        </ul>
      {/if}
    </div>
  </button>

  <div
    class="flex items-center justify-between gap-2 border-t border-slate-100 px-3 py-2 dark:border-white/10"
  >
    {#if urls.watchUrl}
      <a
        href={urls.watchUrl}
        target="_blank"
        rel="noopener noreferrer"
        class="rounded text-xs font-medium text-sky-700 hover:underline dark:text-sky-400"
      >
        Open on YouTube <span aria-hidden="true">↗</span>
      </a>
    {:else}
      <span class="text-xs text-slate-400">YouTube link unavailable</span>
    {/if}
    <span class="truncate font-mono text-[10px] text-slate-400 dark:text-slate-500">
      {video.id}
    </span>
  </div>
</article>

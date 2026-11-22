<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { onMount, untrack } from 'svelte';
  import { fetchHealth, fetchTags, fetchVideos } from '$lib/api';
  import VideoCard from '$lib/components/VideoCard.svelte';
  import VideoModal from '$lib/components/VideoModal.svelte';
  import {
    PILLS,
    filterVideos,
    filtersForPill,
    filtersFromSearchParams,
    filtersToQueryString,
    pillFromFilters,
    sortVideos,
    type Filters
  } from '$lib/filters';
  import type { VideoView } from '$lib/types';
  import { deriveViewState } from '$lib/view-state';

  const SKELETON_ITEMS = [0, 1, 2, 3, 4, 5];

  let filters = $derived(filtersFromSearchParams(page.url.searchParams));
  const initialQ = untrack(() => filters.q);

  let draftQ = $state(initialQ);
  let lastUrlQ = $state<string | null>(initialQ);
  let videos = $state<VideoView[]>([]);
  let tags = $state<string[]>([]);
  let totalCount = $state<number | null>(null);
  let status = $state<'loading' | 'ready' | 'error'>('loading');
  let errorMessage = $state('');
  let hasLoaded = $state(false);
  let retryKey = $state(0);
  let selected = $state<{ video: VideoView; trigger: HTMLElement | null } | null>(null);
  let theme = $state<'dark' | 'light'>('dark');

  let requestSequence = 0;

  let activePill = $derived(pillFromFilters(filters));
  let visibleVideos = $derived(sortVideos(filterVideos(videos, filters), filters.sort));
  let viewState = $derived(
    deriveViewState({
      status,
      hasLoaded,
      totalCount,
      visibleCount: visibleVideos.length,
      filters
    })
  );

  async function updateFilters(patch: Partial<Filters>) {
    const next = { ...filters, ...patch };
    const target = `${page.url.pathname}${filtersToQueryString(next)}`;
    if (target === `${page.url.pathname}${page.url.search}`) return;
    await goto(target, { replaceState: true, noScroll: true, keepFocus: true });
  }

  // Keep the input in sync with shareable/back-forward navigation.
  $effect(() => {
    const urlQ = filters.q;
    if (urlQ !== lastUrlQ) {
      lastUrlQ = urlQ;
      draftQ = urlQ;
    }
  });

  // Debounce typing before writing the search term to the URL.
  $effect(() => {
    const value = draftQ;
    if (value === filters.q) return;
    const timer = setTimeout(() => void updateFilters({ q: value }), 250);
    return () => clearTimeout(timer);
  });

  // Fetch the list whenever the shareable filter state changes.
  $effect(() => {
    const currentFilters = filters;
    const attempt = retryKey;
    void attempt;

    const sequence = ++requestSequence;
    const controller = new AbortController();
    status = 'loading';
    errorMessage = '';

    void (async () => {
      try {
        const result = await fetchVideos(currentFilters, controller.signal);
        if (sequence !== requestSequence || controller.signal.aborted) return;
        videos = result.videos;
        hasLoaded = true;
        status = 'ready';
      } catch (error) {
        if (sequence !== requestSequence || controller.signal.aborted) return;
        errorMessage = error instanceof Error ? error.message : 'Unexpected error';
        status = 'error';
      }
    })();

    return () => controller.abort();
  });

  // Tag options and the total count are supplementary; failures do not block the list.
  $effect(() => {
    const attempt = retryKey;
    void attempt;

    const controller = new AbortController();
    void (async () => {
      const [tagResult, healthResult] = await Promise.allSettled([
        fetchTags(controller.signal),
        fetchHealth(controller.signal)
      ]);
      if (controller.signal.aborted) return;
      if (tagResult.status === 'fulfilled') tags = tagResult.value;
      if (healthResult.status === 'fulfilled') totalCount = healthResult.value.videos;
    })();

    return () => controller.abort();
  });

  onMount(() => {
    theme = document.documentElement.classList.contains('dark') ? 'dark' : 'light';
  });

  function toggleTheme() {
    theme = theme === 'dark' ? 'light' : 'dark';
    document.documentElement.classList.toggle('dark', theme === 'dark');
    document.documentElement.style.colorScheme = theme;
    try {
      localStorage.setItem('mytube-theme', theme);
    } catch {
      // Storage may be disabled; the choice still applies to this page view.
    }
  }

  function openVideo(video: VideoView, trigger: HTMLElement) {
    selected = { video, trigger };
  }

  function closeVideo() {
    const trigger = selected?.trigger;
    selected = null;
    trigger?.focus();
  }

  function retry() {
    retryKey += 1;
  }
</script>

<svelte:head>
  <title>MyTube — Personal video library</title>
</svelte:head>

<header
  class="sticky top-0 z-30 border-b border-slate-200 bg-white/90 backdrop-blur-sm dark:border-white/10 dark:bg-[#0b0d10]/90"
>
  <div class="mx-auto flex max-w-7xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
    <div class="flex items-baseline gap-3">
      <h1 class="text-lg font-semibold tracking-tight">MyTube</h1>
      <span class="hidden text-xs text-slate-500 sm:inline dark:text-slate-400">
        Personal video library
      </span>
    </div>
    <button
      type="button"
      onclick={toggleTheme}
      aria-label={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
      title={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
      data-testid="theme-toggle"
      class="inline-flex min-h-10 min-w-10 items-center justify-center rounded-lg border border-slate-200 px-3 text-base text-slate-600 hover:bg-slate-100 dark:border-white/15 dark:text-slate-300 dark:hover:bg-white/10"
    >
      <span aria-hidden="true">{theme === 'dark' ? '☀' : '☾'}</span>
    </button>
  </div>
</header>

<main class="mx-auto max-w-7xl px-4 pb-16 pt-5 sm:px-6">
  <section aria-label="Search and filter videos" class="space-y-3">
    <div class="flex flex-col gap-2 sm:flex-row sm:items-center">
      <div class="relative flex-1">
        <label for="video-search" class="sr-only">Search by title, channel or tag</label>
        <input
          id="video-search"
          type="search"
          autocomplete="off"
          placeholder="Search title, channel or tag"
          value={draftQ}
          oninput={(event) => (draftQ = event.currentTarget.value)}
          data-testid="search-input"
          class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2.5 text-sm text-slate-900 placeholder:text-slate-400 focus:border-sky-500 dark:border-white/15 dark:bg-white/5 dark:text-slate-100 dark:placeholder:text-slate-500"
        />
      </div>

      <div class="flex gap-2">
        <label for="tag-filter" class="sr-only">Filter by tag</label>
        <select
          id="tag-filter"
          value={filters.tag}
          onchange={(event) => void updateFilters({ tag: event.currentTarget.value })}
          data-testid="tag-filter"
          class="min-h-10 min-w-0 flex-1 rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm sm:flex-none dark:border-white/15 dark:bg-white/5"
        >
          <option value="">All tags</option>
          {#each tags as tag}
            <option value={tag}>{tag}</option>
          {/each}
        </select>

        <label for="sort-select" class="sr-only">Sort videos</label>
        <select
          id="sort-select"
          value={filters.sort}
          onchange={(event) =>
            void updateFilters({
              sort: event.currentTarget.value === 'title' ? 'title' : 'recent'
            })}
          data-testid="sort-select"
          class="min-h-10 min-w-0 flex-1 rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm sm:flex-none dark:border-white/15 dark:bg-white/5"
        >
          <option value="recent">YAML order</option>
          <option value="title">Title</option>
        </select>
      </div>
    </div>

    <div role="group" aria-label="Filter by type or favourites" class="flex flex-wrap gap-2">
      {#each PILLS as item (item.key)}
        <button
          type="button"
          aria-pressed={activePill === item.key}
          onclick={() => void updateFilters(filtersForPill(filters, item.key))}
          data-testid="filter-{item.key}"
          class="min-h-9 rounded-full border px-3 text-xs font-medium transition-colors motion-reduce:transition-none {activePill ===
          item.key
            ? 'border-sky-600 bg-sky-600 text-white'
            : 'border-slate-300 bg-white text-slate-600 hover:bg-slate-100 dark:border-white/15 dark:bg-white/5 dark:text-slate-300 dark:hover:bg-white/10'}"
        >
          {item.label}
        </button>
      {/each}
    </div>
  </section>

  <p
    class="mt-4 min-h-5 text-xs text-slate-500 dark:text-slate-400"
    aria-live="polite"
    data-testid="result-count"
  >
    {#if status === 'loading' && hasLoaded}
      Updating…
    {:else if status === 'ready'}
      {visibleVideos.length}
      {visibleVideos.length === 1 ? 'video' : 'videos'}
    {/if}
  </p>

  {#if viewState === 'loading'}
    <div
      data-testid="loading-skeleton"
      class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
      aria-label="Loading videos"
    >
      {#each SKELETON_ITEMS as item}
        <div class="overflow-hidden rounded-xl border border-slate-200 dark:border-white/10">
          <div
            class="aspect-video animate-pulse bg-slate-200 motion-reduce:animate-none dark:bg-white/10"
          ></div>
          <div class="space-y-2 p-3">
            <div
              class="h-4 w-4/5 animate-pulse rounded bg-slate-200 motion-reduce:animate-none dark:bg-white/10"
            ></div>
            <div
              class="h-3 w-2/5 animate-pulse rounded bg-slate-200 motion-reduce:animate-none dark:bg-white/10"
            ></div>
          </div>
        </div>
      {/each}
    </div>
  {:else if viewState === 'error'}
    <div
      data-testid="api-error"
      role="alert"
      class="mt-4 max-w-lg rounded-xl border border-red-300 bg-red-50 p-5 dark:border-red-500/30 dark:bg-red-500/10"
    >
      <h2 class="text-base font-semibold text-red-800 dark:text-red-300">
        Couldn't load your library
      </h2>
      <p class="mt-2 text-sm text-red-700 dark:text-red-200">{errorMessage}</p>
      <button
        type="button"
        onclick={retry}
        data-testid="retry-button"
        class="mt-4 min-h-10 rounded-lg bg-red-700 px-4 py-2 text-sm font-semibold text-white hover:bg-red-600"
      >
        Retry
      </button>
    </div>
  {:else if viewState === 'empty' || viewState === 'no-results'}
    <div
      data-testid={viewState === 'empty' ? 'empty-collection' : 'no-results'}
      class="mt-4 max-w-lg rounded-xl border border-dashed border-slate-300 px-5 py-12 text-center dark:border-white/15"
    >
      <h2 class="text-base font-semibold">
        {viewState === 'empty' ? 'Your library is empty' : 'No videos match these filters'}
      </h2>
      <p class="mt-2 text-sm text-slate-500 dark:text-slate-400">
        {#if viewState === 'empty'}
          Add video IDs to your YAML collection file to see them here. The collection is managed
          outside this website.
        {:else}
          Try another search term, tag or filter.
        {/if}
      </p>
    </div>
    {#if status === 'error'}
      <div
        data-testid="api-error"
        role="alert"
        class="mt-4 flex flex-wrap items-center gap-3 rounded-lg border border-red-300 bg-red-50 p-3 text-sm dark:border-red-500/30 dark:bg-red-500/10"
      >
        <span class="text-red-700 dark:text-red-200">{errorMessage}</span>
        <button
          type="button"
          onclick={retry}
          data-testid="retry-button"
          class="min-h-9 rounded-lg bg-red-700 px-3 py-1.5 text-xs font-semibold text-white hover:bg-red-600"
        >
          Retry
        </button>
      </div>
    {/if}
  {:else}
    {#if status === 'error'}
      <div
        data-testid="api-error"
        role="alert"
        class="mb-4 flex flex-wrap items-center gap-3 rounded-lg border border-red-300 bg-red-50 p-3 text-sm dark:border-red-500/30 dark:bg-red-500/10"
      >
        <span class="text-red-700 dark:text-red-200">
          {errorMessage} Showing the last loaded videos.
        </span>
        <button
          type="button"
          onclick={retry}
          data-testid="retry-button"
          class="min-h-9 rounded-lg bg-red-700 px-3 py-1.5 text-xs font-semibold text-white hover:bg-red-600"
        >
          Retry
        </button>
      </div>
    {/if}
    <div
      data-testid="video-grid"
      class="grid grid-cols-1 items-start gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
    >
      {#each visibleVideos as video (video.id)}
        <VideoCard {video} onopen={openVideo} />
      {/each}
    </div>
  {/if}
</main>

{#if selected}
  <VideoModal video={selected.video} onclose={closeVideo} />
{/if}

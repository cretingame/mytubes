<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { embeddedSnapshot } from './lib/embedded-snapshot';
  import VideoCard from './lib/components/VideoCard.svelte';
  import VideoModal from './lib/components/VideoModal.svelte';
  import {
    PILLS,
    filterVideos,
    filtersForPill,
    pillFromFilters,
    sortVideos,
    type Filters
  } from './lib/filters';
  import { filtersFromHash, hashForFilters, locationWithoutHash } from './lib/hash-filters';
  import type { VideoView } from './lib/types';
  import { deriveViewState } from './lib/view-state';

  const allVideos: VideoView[] = embeddedSnapshot.ok ? embeddedSnapshot.snapshot.videos : [];
  const allTags: string[] = embeddedSnapshot.ok ? embeddedSnapshot.snapshot.tags : [];
  const errorMessage = embeddedSnapshot.ok ? '' : embeddedSnapshot.error;
  const generatedAt = embeddedSnapshot.ok ? embeddedSnapshot.snapshot.generatedAt : '';

  let filters = $state<Filters>(
    filtersFromHash(typeof window === 'undefined' ? '' : window.location.hash)
  );
  let draftQ = $state(untrack(() => filters.q));
  let lastUrlQ = $state(untrack(() => filters.q));
  let selected = $state<{ video: VideoView; trigger: HTMLElement | null } | null>(null);
  let theme = $state<'dark' | 'light'>('dark');

  let activePill = $derived(pillFromFilters(filters));
  let visibleVideos = $derived(sortVideos(filterVideos(allVideos, filters), filters.sort));
  let viewState = $derived(
    deriveViewState({
      hasError: !embeddedSnapshot.ok,
      totalCount: allVideos.length,
      visibleCount: visibleVideos.length,
      filters
    })
  );

  function writeHash(next: Filters, replace: boolean) {
    if (typeof window === 'undefined') return;
    const hash = hashForFilters(next);
    if (window.location.hash === hash) return;
    const url = `${locationWithoutHash()}${hash}`;
    try {
      if (replace) window.history.replaceState(null, '', url);
      else window.history.pushState(null, '', url);
    } catch {
      // Some browsers restrict history APIs for file:// URLs.
      window.location.hash = hash;
    }
  }

  function updateFilters(patch: Partial<Filters>, replace = false) {
    const next = { ...filters, ...patch };
    filters = next;
    writeHash(next, replace);
  }

  // Keep the input in sync with back/forward navigation.
  $effect(() => {
    const urlQ = filters.q;
    if (urlQ !== lastUrlQ) {
      lastUrlQ = urlQ;
      draftQ = urlQ;
    }
  });

  // Debounce typing before writing the shareable hash state.
  $effect(() => {
    const value = draftQ;
    if (value === filters.q) return;
    const timer = setTimeout(() => updateFilters({ q: value }, true), 250);
    return () => clearTimeout(timer);
  });

  onMount(() => {
    theme = document.documentElement.classList.contains('dark') ? 'dark' : 'light';

    const syncFromHash = () => {
      filters = filtersFromHash(window.location.hash);
      draftQ = filters.q;
    };
    window.addEventListener('hashchange', syncFromHash);
    return () => window.removeEventListener('hashchange', syncFromHash);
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
</script>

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
          {#each allTags as tag}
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
    {#if viewState === 'ready'}
      {visibleVideos.length}
      {visibleVideos.length === 1 ? 'video' : 'videos'}
    {/if}
  </p>

  {#if viewState === 'error'}
    <div
      data-testid="snapshot-error"
      role="alert"
      class="mt-4 max-w-lg rounded-xl border border-red-300 bg-red-50 p-5 dark:border-red-500/30 dark:bg-red-500/10"
    >
      <h2 class="text-base font-semibold text-red-800 dark:text-red-300">
        This page has no collection data
      </h2>
      <p class="mt-2 text-sm text-red-700 dark:text-red-200">{errorMessage}</p>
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
          Add video IDs to your YAML collection and regenerate this page. The collection is managed
          outside this website.
        {:else}
          Try another search term, tag or filter.
        {/if}
      </p>
    </div>
  {:else}
    <div
      data-testid="video-grid"
      class="grid grid-cols-1 items-start gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
    >
      {#each visibleVideos as video (video.id)}
        <VideoCard {video} onopen={openVideo} />
      {/each}
    </div>
  {/if}

  {#if generatedAt}
    <p class="mt-10 text-xs text-slate-400 dark:text-slate-500">
      Static snapshot generated {generatedAt}. Update the YAML collection and regenerate the page.
    </p>
  {/if}
</main>

{#if selected}
  <VideoModal video={selected.video} onclose={closeVideo} />
{/if}

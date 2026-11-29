// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

const { video } = vi.hoisted(() => ({
  video: {
    id: 'eeeeeeeeeee',
    favorite: true,
    tags: ['music'],
    metadata: {
      available: true,
      title: 'Integration video',
      channel: 'Integration channel',
      thumbnailUrl: '',
      durationSeconds: 0,
      durationLabel: '',
      type: 'short',
      watchUrl: 'https://www.youtube.com/watch?v=eeeeeeeeeee',
      embedUrl: 'https://www.youtube-nocookie.com/embed/eeeeeeeeeee',
      embeddable: true
    }
  }
}));

vi.mock('./lib/embedded-snapshot', () => ({
  embeddedSnapshot: {
    ok: true,
    snapshot: {
      generatedAt: '2026-11-29T12:00:00Z',
      provider: 'oembed',
      videos: [video],
      tags: ['music']
    }
  }
}));

import App from './App.svelte';

afterEach(() => {
  cleanup();
  window.location.hash = '';
});

describe('App', () => {
  it('renders the embedded collection and opens a video modal', async () => {
    render(App);

    expect(screen.getByText('Integration video')).toBeInTheDocument();
    expect(screen.getByTestId('result-count')).toHaveTextContent('1 video');
    expect(screen.getByTestId('tag-filter')).toHaveTextContent('music');

    await fireEvent.click(screen.getByRole('button', { name: 'Play Integration video (Short)' }));
    expect(screen.getByTestId('video-modal')).toBeInTheDocument();
    expect(screen.getByTestId('modal-watch-link')).toHaveAttribute(
      'href',
      'https://www.youtube.com/watch?v=eeeeeeeeeee'
    );
  });

  it('filters the embedded collection without an API', async () => {
    render(App);

    await fireEvent.click(screen.getByTestId('filter-videos'));
    await waitFor(() => {
      expect(screen.getByTestId('no-results')).toBeInTheDocument();
    });
    expect(window.location.hash).toBe('#type=video');
  });
});

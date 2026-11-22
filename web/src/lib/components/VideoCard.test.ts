// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { makeVideo } from '../test-fixtures';
import VideoCard from './VideoCard.svelte';

afterEach(cleanup);

describe('VideoCard', () => {
  it('renders available metadata, thumbnail, duration, favourite and YouTube link', () => {
    const video = makeVideo('dQw4w9WgXcQ', { favorite: true, tags: ['music'] });
    render(VideoCard, { props: { video, onopen: vi.fn() } });

    expect(screen.getByTestId('video-card')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'A video' })).toBeInTheDocument();
    expect(screen.getByText('A channel')).toBeInTheDocument();
    expect(screen.getByTestId('duration-badge')).toHaveTextContent('3:32');
    expect(screen.getByText('Favourite')).toBeInTheDocument();
    expect(screen.getByAltText('Thumbnail for A video')).toHaveAttribute(
      'src',
      video.metadata.thumbnailUrl
    );
    const link = screen.getByRole('link', { name: /Open on YouTube/ });
    expect(link).toHaveAttribute('href', video.metadata.watchUrl);
    expect(link).toHaveAttribute('rel', 'noopener noreferrer');
  });

  it('shows the ID and a link when metadata is unavailable', () => {
    const video = makeVideo(
      'ccccccccccc',
      {},
      { available: false, title: '', channel: '', thumbnailUrl: '' }
    );
    render(VideoCard, { props: { video, onopen: vi.fn() } });

    expect(screen.getByTestId('metadata-unavailable-card')).toBeInTheDocument();
    expect(screen.getByTestId('metadata-unavailable')).toHaveTextContent('Metadata unavailable');
    expect(screen.getByRole('heading', { name: 'ccccccccccc' })).toBeInTheDocument();
    expect(screen.getByTestId('thumbnail-fallback')).toHaveTextContent('ccccccccccc');
    expect(screen.getByRole('link', { name: /Open on YouTube/ })).toHaveAttribute(
      'href',
      'https://www.youtube.com/watch?v=ccccccccccc'
    );
  });

  it('uses a portrait badge and treatment for Shorts', () => {
    const video = makeVideo('bbbbbbbbbbb', {}, { type: 'short' });
    render(VideoCard, { props: { video, onopen: vi.fn() } });
    expect(screen.getByTestId('shorts-badge')).toHaveTextContent('Shorts');
    expect(screen.getByRole('button', { name: /Play .* \(Short\)/ })).toBeInTheDocument();
  });

  it('opens the focused video view with the trigger element', async () => {
    const onopen = vi.fn();
    const video = makeVideo();
    render(VideoCard, { props: { video, onopen } });

    await fireEvent.click(screen.getByRole('button', { name: /Play/ }));
    expect(onopen).toHaveBeenCalledTimes(1);
    expect(onopen.mock.calls[0][0]).toEqual(video);
    expect(onopen.mock.calls[0][1]).toBeInstanceOf(HTMLElement);
  });
});

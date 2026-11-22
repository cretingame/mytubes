// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { makeVideo } from '../test-fixtures';
import VideoModal from './VideoModal.svelte';

afterEach(cleanup);

describe('VideoModal', () => {
  it('embeds an available, embeddable video and keeps the YouTube link', () => {
    const video = makeVideo();
    render(VideoModal, { props: { video, onclose: vi.fn() } });

    const dialog = screen.getByRole('dialog');
    expect(dialog).toHaveAttribute('aria-modal', 'true');
    const iframe = screen.getByTitle(`YouTube player: ${video.metadata.title}`);
    expect(iframe).toHaveAttribute('src', video.metadata.embedUrl);
    expect(screen.queryByTestId('embed-unavailable')).not.toBeInTheDocument();
    expect(screen.getByTestId('modal-watch-link')).toHaveAttribute('href', video.metadata.watchUrl);
  });

  it('offers the YouTube link when metadata is unavailable', () => {
    const video = makeVideo('ccccccccccc', {}, { available: false, title: '' });
    render(VideoModal, { props: { video, onclose: vi.fn() } });

    expect(screen.getByTestId('embed-unavailable')).toHaveTextContent(
      'Embedding is unavailable for this video.'
    );
    expect(screen.queryByTitle(/YouTube player/)).not.toBeInTheDocument();
    expect(screen.getByTestId('modal-watch-link')).toHaveAttribute(
      'href',
      'https://www.youtube.com/watch?v=ccccccccccc'
    );
  });

  it('does not embed a video that disallows embedding', () => {
    const video = makeVideo('ddddddddddd', {}, { embeddable: false });
    render(VideoModal, { props: { video, onclose: vi.fn() } });
    expect(screen.getByTestId('embed-unavailable')).toBeInTheDocument();
  });

  it('closes via the close button, Escape and the backdrop', async () => {
    const onclose = vi.fn();
    render(VideoModal, { props: { video: makeVideo(), onclose } });

    await fireEvent.click(screen.getByRole('button', { name: 'Close video' }));
    expect(onclose).toHaveBeenCalledTimes(1);

    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(onclose).toHaveBeenCalledTimes(2);

    await fireEvent.click(screen.getByRole('button', { name: 'Close video (backdrop)' }));
    expect(onclose).toHaveBeenCalledTimes(3);
  });
});

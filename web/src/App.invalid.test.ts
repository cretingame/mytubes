// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('./lib/embedded-snapshot', () => ({
  embeddedSnapshot: {
    ok: false,
    error: 'This page has no valid collection data. Regenerate it from videos.yaml.'
  }
}));

import App from './App.svelte';

afterEach(cleanup);

describe('App with an invalid snapshot', () => {
  it('shows an actionable error instead of an empty grid', () => {
    render(App);
    expect(screen.getByTestId('snapshot-error')).toHaveTextContent(
      'Regenerate it from videos.yaml'
    );
    expect(screen.queryByTestId('video-grid')).not.toBeInTheDocument();
  });
});

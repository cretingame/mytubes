import rawSnapshot from './generated/collection.json';
import { loadSnapshot } from './snapshot';

/** The collection is inlined into index.html at build time; no API is used. */
export const embeddedSnapshot = loadSnapshot(rawSnapshot);

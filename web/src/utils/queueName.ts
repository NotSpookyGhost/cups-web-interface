/**
 * Longest queue name CUPS accepts. The limit is in bytes of UTF-8, so a name
 * in a non-Latin script reaches it sooner: most such characters take 2 to 4
 * bytes each.
 */
export const MAX_QUEUE_NAME_BYTES = 127;

/** Number of bytes a queue name takes in UTF-8, which is what CUPS counts. */
export function queueNameBytes(value: string): number {
  return new TextEncoder().encode(value).length;
}

/**
 * Replaces exactly the characters CUPS refuses in a queue name with an
 * underscore: the ASCII space and control characters, and / \ ? ' " #.
 * Everything else is kept, including letters of any language and spaces
 * outside ASCII (such as the full-width space), which CUPS allows.
 */
export function sanitizeQueueName(value: string): string {
  let out = '';
  for (const ch of value) {
    const code = ch.codePointAt(0) ?? 0;
    const refused = code <= 0x20 || code === 0x7f || '/\\?\'"#'.includes(ch);
    out += refused ? '_' : ch;
  }
  return out;
}

/** Shortens a name to at most maxBytes of UTF-8 without splitting a character. */
export function truncateQueueName(value: string, maxBytes: number = MAX_QUEUE_NAME_BYTES): string {
  let out = '';
  let bytes = 0;
  for (const ch of value) {
    const size = queueNameBytes(ch);
    if (bytes + size > maxBytes) break;
    out += ch;
    bytes += size;
  }
  return out;
}

/**
 * Explains why CUPS would refuse a name, or returns null if it is fine.
 * Mirrors the server's check so the reason can be shown before sending.
 */
export function queueNameProblem(name: string): string | null {
  if (!name) return 'Enter a queue name.';
  if (name.startsWith('-')) return 'A queue name can\'t start with "-".';
  const bytes = queueNameBytes(name);
  if (bytes > MAX_QUEUE_NAME_BYTES) {
    return `This name is ${bytes} bytes long; CUPS allows ${MAX_QUEUE_NAME_BYTES}. Letters outside the basic Latin alphabet take 2 to 4 bytes each, so shorten the name.`;
  }
  return null;
}

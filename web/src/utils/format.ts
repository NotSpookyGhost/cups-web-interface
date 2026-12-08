export function formatBytes(bytes: number, decimals = 1): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const dm = decimals < 0 ? 0 : decimals;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
}

export function formatAlert(alert: string): { label: string; severity: 'warning' | 'error' | 'info' } {
  switch (alert) {
    case 'media-empty-report':
    case 'media-empty':
    case 'paper-out':
      return { label: 'Paper Out / Tray Empty', severity: 'error' };
    case 'media-jam':
    case 'paper-jam':
      return { label: 'Paper Jam', severity: 'error' };
    case 'toner-low-warning':
    case 'low-toner':
      return { label: 'Low Toner / Ink', severity: 'warning' };
    case 'toner-empty':
      return { label: 'Toner Empty', severity: 'error' };
    case 'filter-failed':
      return { label: 'Driver Filter Failed', severity: 'error' };
    case 'door-open':
      return { label: 'Cover / Door Open', severity: 'warning' };
    case 'offline':
      return { label: 'Printer Offline', severity: 'error' };
    default:
      return { label: alert.replace(/-/g, ' '), severity: 'info' };
  }
}

/**
 * Splits a CUPS log timestamp ("09/Dec/2026:09:58:27 +1100") into the time
 * and a short date, so a narrow column can show the time in full. The time is
 * taken from the text as CUPS wrote it (already local time); the UTC offset
 * is left out. Returns null for text in any other form.
 */
export function splitLogTimestamp(raw: string): { time: string; date: string } | null {
  const m = /^(\d{1,2})\/([A-Za-z]{3})\/(\d{4}):(\d{2}:\d{2}:\d{2})/.exec(raw.trim());
  if (!m) return null;
  return { time: m[4], date: `${Number(m[1])} ${m[2]} ${m[3]}` };
}

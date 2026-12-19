/** "Last seen" for a phone: when OwnTracks last reported, in words. */
export function lastSeen(at: string, now: Date = new Date()): string {
  if (!at) return 'Not set up yet';
  const seconds = (now.getTime() - new Date(at.replace(' ', 'T')).getTime()) / 1000;
  if (seconds < 90) return 'Seen just now';
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return `Seen ${minutes} min ago`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `Seen ${hours} h ago`;
  const days = Math.round(hours / 24);
  return `Seen ${days} day${days === 1 ? '' : 's'} ago`;
}

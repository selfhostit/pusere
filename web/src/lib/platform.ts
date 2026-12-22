/** Whether the browser runs on an iPhone or iPad, where installing goes through Safari's Share menu. */
export function isIos(userAgent: string, maxTouchPoints = 0): boolean {
  // iPads report themselves as Macs, but Macs have no touch screen
  return (
    /iphone|ipad|ipod/i.test(userAgent) || (/macintosh/i.test(userAgent) && maxTouchPoints > 1)
  );
}

/** Whether the browser runs on an Android phone, where OwnTracks can be opened from here. */
export function isAndroid(userAgent: string): boolean {
  return /android/i.test(userAgent);
}

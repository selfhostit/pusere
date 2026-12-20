// One fresh location from this device, for answering an Ask. The browser asks
// permission the first time.

export interface Fix {
  lat: number;
  lon: number;
  accuracy: number;
}

export function locate(): Promise<Fix> {
  return new Promise((resolve, reject) => {
    if (!('geolocation' in navigator)) {
      reject(new Error("This browser can't share a location."));
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (p) =>
        resolve({ lat: p.coords.latitude, lon: p.coords.longitude, accuracy: p.coords.accuracy }),
      (err) =>
        reject(
          new Error(
            err.code === err.PERMISSION_DENIED
              ? 'Location is blocked for this app. Allow it in the browser settings, then try again.'
              : 'Could not get a location. Try again outside or with location turned on.',
          ),
        ),
      { enableHighAccuracy: true, timeout: 30_000, maximumAge: 0 },
    );
  });
}

import type { RecordModel } from 'pocketbase';

/** Someone's newest location (the positions collection). */
export interface Position extends RecordModel {
  user: string;
  at: string;
  lat: number;
  lon: number;
  accuracy: number;
  battery: number;
  charging: boolean;
}

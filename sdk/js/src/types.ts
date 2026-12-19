export type StoreMagnetStatus =
  | "cached"
  | "downloaded"
  | "downloading"
  | "failed"
  | "invalid"
  | "processing"
  | "queued"
  | "unknown"
  | "uploading";

export type StoreNewzStatus =
  | "cached"
  | "downloaded"
  | "downloading"
  | "failed"
  | "invalid"
  | "processing"
  | "queued"
  | "unknown";

export type StoreTorzStatus =
  | "cached"
  | "downloaded"
  | "downloading"
  | "failed"
  | "invalid"
  | "processing"
  | "queued"
  | "unknown"
  | "uploading";

export type StoreUserSubscriptionStatus = "expired" | "premium" | "trial";

export type StremThruStoreMagnetMedia = {
  episode?: number;
  imdbId: string;
  season?: number;
  type: "movie" | "series";
};

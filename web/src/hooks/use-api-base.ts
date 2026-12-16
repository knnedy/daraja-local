import { useSyncExternalStore } from "react";
import { DEFAULT_BASE, getApiBase } from "@/lib/api-origin";

const subscribeNoop = () => () => {};

/** The origin apps call, such as http://127.0.0.1:7060. */
export function useApiBase(): string {
  return useSyncExternalStore(subscribeNoop, getApiBase, () => DEFAULT_BASE);
}

/** The base without its scheme, for display. */
export function useApiHost(): string {
  return useApiBase().replace(/^https?:\/\//, "");
}

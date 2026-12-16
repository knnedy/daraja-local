import { create } from "zustand";

/** running → updating → restarting → back (page reloads) or lost; stopped after Quit. */
export type AppPhase = "running" | "updating" | "restarting" | "lost" | "stopped";

interface AppState {
  phase: AppPhase;
  error: string | null;
  set: (s: Partial<Pick<AppState, "phase" | "error">>) => void;
}

export const useAppStore = create<AppState>()((set) => ({
  phase: "running",
  error: null,
  set: (s) => set(s),
}));

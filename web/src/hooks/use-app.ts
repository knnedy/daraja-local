import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { useAppStore } from "@/store/app";

const HOUR = 3_600_000;
const BACK_WITHIN = 60_000;

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
const pause = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** Waits for the updated server; false when it doesn't come back in time. */
async function backAs(old: string): Promise<boolean> {
  for (const until = Date.now() + BACK_WITHIN; Date.now() < until; await pause(400)) {
    const up = await api.app.status().catch(() => null);
    if (up && up.version !== old) return true;
  }
  return false;
}

/** The running emulator's version, and updating or quitting it from the dashboard. */
export function useApp() {
  const qc = useQueryClient();
  const { phase, error, set } = useAppStore();
  // The server asks GitHub at most daily; an open tab hears about it within the hour.
  const { data } = useQuery({
    queryKey: queryKeys.app,
    queryFn: () => api.app.status(),
    staleTime: HOUR,
    retry: false,
    refetchInterval: (q) =>
      phase === "updating" ? 500 : phase !== "running" ? false : q.state.data?.checking ? 1000 : HOUR,
  });
  const checks = useMutation({
    mutationFn: (on: boolean) => api.app.setCheck(on),
    onSuccess: (s) => qc.setQueryData(queryKeys.app, s),
  });

  async function update() {
    if (!data || phase !== "running") return;
    set({ phase: "updating", error: null });
    try {
      await api.app.update();
    } catch (e) {
      set({ phase: "running", error: message(e) });
      return;
    }
    set({ phase: "restarting" });
    if (await backAs(data.version)) window.location.reload();
    else set({ phase: "lost" });
  }

  async function quit() {
    try {
      await api.app.quit();
      set({ phase: "stopped" });
    } catch (e) {
      set({ error: message(e) });
    }
  }

  return { status: data, phase, error, update, quit, setCheck: checks.mutate, isSettingCheck: checks.isPending };
}

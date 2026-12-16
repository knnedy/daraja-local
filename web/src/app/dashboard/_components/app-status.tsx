"use client";

import { Popover } from "@base-ui/react/popover";
import { createPortal } from "react-dom";
import { Check, Copy, Download, ExternalLink, Loader2, Power } from "lucide-react";
import { LoadingMark } from "@/components/loading-mark";
import { Button, buttonVariants } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { useApiPort } from "@/hooks/use-api-port";
import { useApp } from "@/hooks/use-app";
import { useCopy } from "@/hooks/use-copy";
import { relativeTime } from "@/lib/format";
import type { AppStatus as Status } from "@/lib/types/app";
import { cn } from "@/lib/utils";

const releaseUrl = (version: string) => `https://github.com/knnedy/daraja-local/releases/tag/v${version}`;

const cardClass =
  "flex w-full items-center gap-2.5 rounded-lg border border-sidebar-border bg-sidebar-accent/60 px-2.5 py-2 text-left group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:border-0 group-data-[collapsible=icon]:bg-transparent group-data-[collapsible=icon]:p-0";

function LiveDot({ update }: { update?: boolean }) {
  return (
    <span className="relative flex size-2 shrink-0">
      <span className="absolute inline-flex size-full animate-ping rounded-full bg-green-2 opacity-50 motion-reduce:hidden" />
      <span className="relative inline-flex size-2 rounded-full bg-green-2" />
      {update && (
        <span className="absolute -top-1 -right-1 hidden size-1.5 rounded-full bg-amber ring-2 ring-sidebar group-data-[collapsible=icon]:block" />
      )}
    </span>
  );
}

function Address({ version }: { version?: string }) {
  const port = useApiPort();
  return (
    <span className="block truncate font-mono text-[11px] leading-tight text-muted-foreground">
      127.0.0.1:{port}
      {version && <span className="text-muted-foreground/70"> · v{version}</span>}
    </span>
  );
}

/** Where the emulator runs and its version; opens updates and Quit. */
export function AppStatus() {
  const { status, phase, error, update, quit, setCheck, isSettingCheck } = useApp();

  if (!status?.managed) {
    return (
      <div className={cardClass}>
        <LiveDot />
        <span className="min-w-0 group-data-[collapsible=icon]:hidden">
          <span className="block truncate text-[12px] leading-tight font-medium text-foreground">Emulator running</span>
          <Address version={status?.version} />
        </span>
      </div>
    );
  }

  const updating = phase === "updating";
  return (
    <>
      <Popover.Root>
        <Popover.Trigger
          aria-label={`Daraja Local ${status.version}${status.update ? ", update available" : ""}`}
          className={cn(
            cardClass,
            "cursor-pointer transition-colors duration-150 hover:bg-sidebar-accent focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none data-popup-open:bg-sidebar-accent",
          )}>
          <LiveDot update={status.update} />
          <span className="min-w-0 flex-1 group-data-[collapsible=icon]:hidden">
            <span
              className={cn(
                "block truncate text-[12px] leading-tight font-medium",
                status.update ? "text-amber" : "text-foreground",
              )}>
              {!status.update ? "Emulator running" : updating ? "Updating…" : `Update to ${status.latest}`}
            </span>
            <Address version={status.version} />
          </span>
        </Popover.Trigger>
        <Popover.Portal>
          <Popover.Positioner side="top" align="start" sideOffset={8} className="z-50 outline-none">
            <Popover.Popup className="w-[min(18rem,calc(100vw-1rem))] origin-(--transform-origin) rounded-xl border border-border bg-popover p-1 text-popover-foreground shadow-[0_12px_32px_-8px_oklch(0_0_0/0.18),0_2px_6px_oklch(0_0_0/0.06)] transition-[opacity,scale] duration-150 ease-out data-ending-style:scale-[0.97] data-ending-style:opacity-0 data-starting-style:scale-[0.97] data-starting-style:opacity-0 motion-reduce:transition-none">
              <div className="px-2.5 pt-2 pb-2.5">
                <Popover.Title className="text-[13px] font-semibold">
                  {updating
                    ? `Updating to ${status.latest}`
                    : status.update
                      ? `Daraja Local ${status.latest} is out`
                      : `Daraja Local ${status.version}`}
                </Popover.Title>
                {updating ? (
                  <Updating progress={status.progress} />
                ) : status.update ? (
                  <Offer status={status} onUpdate={update} />
                ) : (
                  <p className="mt-0.5 text-[12px] text-pretty text-muted-foreground">{versionNote(status)}</p>
                )}
                {error && (
                  <p role="alert" className="mt-2 rounded-md bg-destructive/10 px-2.5 py-1.5 text-[12px] wrap-anywhere text-destructive">
                    That didn&apos;t work, and nothing was changed: {error}
                  </p>
                )}
              </div>
              <hr className="mx-1.5 my-1 border-border" />
              <label className="flex h-8 cursor-pointer items-center gap-2.5 rounded-md px-2.5 text-[13px] hover:bg-muted">
                <span className="flex-1">Check for updates daily</span>
                <Switch size="sm" checked={status.check} disabled={isSettingCheck} onCheckedChange={(on) => setCheck(on)} />
              </label>
              <hr className="mx-1.5 my-1 border-border" />
              <Button
                variant="ghost"
                onClick={quit}
                disabled={updating}
                className="h-8 w-full justify-start gap-2.5 px-2.5 text-[13px] font-normal [&_svg]:text-muted-foreground">
                <Power aria-hidden />
                Quit Daraja Local
              </Button>
            </Popover.Popup>
          </Popover.Positioner>
        </Popover.Portal>
      </Popover.Root>
      <PhaseScreen phase={phase} />
    </>
  );
}

function versionNote(s: Status) {
  if (!s.check) return "Daily update checks are off.";
  if (s.checking) return "Checking for updates…";
  if (s.checkedAt) return `You're on the latest version. Checked ${relativeTime(s.checkedAt)}.`;
  return "You're on the latest version.";
}

function Offer({ status, onUpdate }: { status: Status; onUpdate: () => void }) {
  const { copied, copy } = useCopy();
  const latest = status.latest ?? "";
  const news = (
    <a href={releaseUrl(latest)} target="_blank" rel="noreferrer" className={buttonVariants({ variant: "ghost", size: "sm" })}>
      What&apos;s new
      <ExternalLink aria-hidden />
    </a>
  );
  if (status.canInstall) {
    return (
      <>
        <p className="mt-0.5 text-[12px] text-muted-foreground">You have {status.version}. Your projects are kept.</p>
        <div className="mt-2.5 flex gap-1.5">
          <Button size="sm" onClick={onUpdate}>
            <Download aria-hidden />
            Update and restart
          </Button>
          {news}
        </div>
      </>
    );
  }
  const command = status.command ?? "";
  return (
    <>
      <p className="mt-0.5 text-[12px] text-pretty text-muted-foreground">
        You have {status.version}. It&apos;s installed in a system folder, so updating needs administrator rights. Run
        this in a terminal, then start Daraja Local again:
      </p>
      <div className="mt-2 flex items-center rounded-md border border-border bg-muted/50 py-0.5 pr-0.5 pl-2.5">
        <code translate="no" className="flex-1 font-mono text-[12px]">
          {command}
        </code>
        <Button size="icon-sm" variant="ghost" onClick={() => copy(command)} aria-label="Copy the command">
          {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
        </Button>
        <span role="status" className="sr-only">
          {copied ? "Copied" : ""}
        </span>
      </div>
      <div className="mt-1.5 -ml-2.5">{news}</div>
    </>
  );
}

function Updating({ progress }: { progress?: { done: number; total: number } }) {
  const share = progress?.total ? Math.min(1, progress.done / progress.total) : 0;
  const mb = (n: number) => (n / 1_048_576).toFixed(1);
  return (
    <>
      <p className="mt-1 flex items-center gap-1.5 text-[12px] text-muted-foreground tabular-nums">
        <Loader2 aria-hidden className="size-3.5 motion-safe:animate-spin" />
        {progress?.total ? `Downloading ${mb(progress.done)} of ${mb(progress.total)} MB` : "Downloading…"}
      </p>
      <div
        role="progressbar"
        aria-label="Download"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(share * 100)}
        className="mt-2 h-1 overflow-hidden rounded-full bg-muted">
        <div
          className="h-full origin-left bg-green transition-transform duration-300 ease-out motion-reduce:transition-none"
          style={{ transform: `scaleX(${share})` }}
        />
      </div>
      <p className="mt-2 text-[12px] text-pretty text-muted-foreground">
        Daraja Local restarts by itself and this page comes back.
      </p>
    </>
  );
}

/** Covers the whole page while the server restarts, or once it has stopped. */
function PhaseScreen({ phase }: { phase: string }) {
  if (phase === "running" || phase === "updating") return null;
  return createPortal(<PhaseContent phase={phase} />, document.body);
}

function PhaseContent({ phase }: { phase: string }) {
  if (phase === "restarting") {
    return <LoadingMark label="Restarting Daraja Local…" className="fixed inset-0 z-100 bg-background" />;
  }
  return (
    <div className="fixed inset-0 z-100 flex items-center justify-center bg-background px-4">
      <div className="max-w-sm text-center">
        <h2 className="text-[15px] font-semibold">
          {phase === "stopped" ? "Daraja Local has stopped" : "Daraja Local didn't come back"}
        </h2>
        <p className="mt-1.5 text-[13px] text-pretty text-muted-foreground">
          {phase === "stopped"
            ? "You can close this tab. Start it again from your apps menu or with daraja-local in a terminal."
            : "The update was installed, but the new version hasn't answered yet. Start daraja-local again, then reload this page."}
        </p>
        {phase === "lost" && (
          <Button size="sm" variant="outline" className="mt-4" onClick={() => window.location.reload()}>
            Reload
          </Button>
        )}
      </div>
    </div>
  );
}

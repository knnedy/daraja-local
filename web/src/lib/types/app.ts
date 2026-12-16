/** The running emulator, as GET /api/app reports it. */
export type AppStatus = {
  version: string;
  latest?: string;
  update: boolean;
  canInstall: boolean;
  command?: string;
  check: boolean;
  checkedAt?: string;
  checking?: boolean;
  progress?: { done: number; total: number };
  /** False for development and source builds, which can't update or quit from here. */
  managed: boolean;
};

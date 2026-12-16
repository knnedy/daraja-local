export const DEFAULT_BASE = "http://127.0.0.1:7060";

// Address apps use to reach Daraja Local. In dev, NEXT_PUBLIC_API_URL points at the Go
// server; in the embedded build it's the address this dashboard was opened on.
export function getApiBase(): string {
  try {
    return new URL(process.env.NEXT_PUBLIC_API_URL || window.location.href).origin;
  } catch {
    return DEFAULT_BASE;
  }
}

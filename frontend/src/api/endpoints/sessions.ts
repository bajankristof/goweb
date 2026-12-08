import { request, requestJSON } from "../client";
import type { Session } from "../types";

export type ListSessionsOptions = {
  signal?: AbortSignal;
};

export async function listSessions({
  signal,
}: ListSessionsOptions = {}): Promise<Session[]> {
  const res = await requestJSON<{ sessions: Session[] }>("/api/v1/sessions", {
    signal,
  });
  return res.sessions;
}

export type RevokeSessionOptions = {
  signal?: AbortSignal;
};

export async function revokeSession(
  id: string,
  { signal }: RevokeSessionOptions = {},
): Promise<void> {
  await request(`/api/v1/sessions/${encodeURIComponent(id)}`, {
    method: "DELETE",
    signal,
  });
}

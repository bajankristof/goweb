import type { QueryClient } from "@tanstack/react-query";
import { type LoaderFunctionArgs, redirect } from "react-router";

import { APIError } from "../api";
import { currentUserQuery } from "./useCurrentUser";

export function requireSignIn(queryClient: QueryClient) {
  return async ({ request }: LoaderFunctionArgs) => {
    try {
      await queryClient.ensureQueryData(currentUserQuery);
    } catch (err) {
      if (err instanceof APIError && err.status === 401) {
        const url = new URL(request.url);
        const returnTo = url.pathname + url.search;
        throw redirect(
          returnTo === "/"
            ? "/signin"
            : `/signin?${new URLSearchParams({ return_to: returnTo })}`,
        );
      }
      throw err;
    }
    return null;
  };
}

export function rejectSignedIn(queryClient: QueryClient) {
  return async () => {
    try {
      await queryClient.ensureQueryData(currentUserQuery);
    } catch (err) {
      if (err instanceof APIError && err.status === 401) {
        return null;
      }
      throw err;
    }
    throw redirect("/");
  };
}

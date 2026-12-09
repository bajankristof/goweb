import { Card } from "@goweb/ui";
import type { QueryClient } from "@tanstack/react-query";
import { useSearchParams } from "react-router";

import { rejectSignedIn } from "#hooks/guards";
import useWellKnownInfo, { wellKnownInfoQuery } from "#hooks/useWellKnownInfo";
import SignInButton from "./components/SignInButton";

export function signInLoader(queryClient: QueryClient) {
  const guard = rejectSignedIn(queryClient);
  return async () => {
    await guard();
    await queryClient.ensureQueryData(wellKnownInfoQuery);
    return null;
  };
}

const ERROR_MESSAGES: Record<string, string> = {
  EXPIRED: "Your sign-in timed out, please try again.",
  DENIED: "Sign-in was cancelled or refused by your identity provider.",
  NOT_ALLOWED: "This account isn't allowed to sign in.",
  EMAIL_EXISTS: "An account with this email already exists. Sign in the way you did before.",
  FAILED: "Sign-in failed.",
};

function signInURL(provider: string, returnTo: string | null) {
  const path = `/auth/signin/${encodeURIComponent(provider)}`;
  return returnTo
    ? `${path}?${new URLSearchParams({ return_to: returnTo })}`
    : path;
}

function renderButton(provider: string, returnTo: string | null) {
  const onSignIn = () => {
    window.location.href = signInURL(provider, returnTo);
  };

  return (
    <SignInButton key={provider} provider={provider} onSignIn={onSignIn} />
  );
}

export default function SignIn() {
  const { data: info } = useWellKnownInfo();
  const [searchParams] = useSearchParams();
  if (!info) {
    return null;
  }

  const error = searchParams.get("error");
  const errorMessage = error
    ? (ERROR_MESSAGES[error] ?? ERROR_MESSAGES.FAILED)
    : null;

  return (
    <main className="flex min-h-dvh items-center justify-center p-4">
      <Card className="flex w-full max-w-sm flex-col gap-3 rounded-3xl p-8">
        <header className="mb-3 flex flex-col items-center gap-3 text-center">
          <span className="size-3 rounded-full bg-primary shadow-[0_0_16px] shadow-primary/70" />
          <h1 className="font-semibold text-2xl tracking-tight">
            Welcome to Goweb
          </h1>
          <p className="text-muted-foreground text-sm">Sign in to continue</p>
        </header>
        {errorMessage && (
          <p
            role="alert"
            className="rounded-lg bg-destructive/10 px-3 py-2 text-center text-destructive text-sm"
          >
            {errorMessage}
          </p>
        )}
        {info.auth.providers.map((provider) =>
          renderButton(provider, searchParams.get("return_to")),
        )}
      </Card>
    </main>
  );
}

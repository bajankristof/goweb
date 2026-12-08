import type { QueryClient } from "@tanstack/react-query";
import { useSearchParams } from "react-router";

import { rejectSignedIn } from "#hooks/guards";
import useWellKnownInfo, { wellKnownInfoQuery } from "#hooks/useWellKnownInfo";
import SignInButton from "./components/SignInButton";
import classes from "./index.module.scss";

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
    <main className={`${classes.SignIn} container-fluid`}>
      <article>
        <h1>Goweb</h1>
        {errorMessage && <p role="alert">{errorMessage}</p>}
        {info.auth.providers.map((provider) =>
          renderButton(provider, searchParams.get("return_to")),
        )}
      </article>
    </main>
  );
}

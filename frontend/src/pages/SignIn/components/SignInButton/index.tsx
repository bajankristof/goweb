import type { ElementType } from "react";
import { FaFingerprint } from "react-icons/fa6";
import {
  SiApple,
  SiAuthelia,
  SiAuthentik,
  SiFacebook,
  SiGithub,
  SiKeycloak,
  SiOkta,
} from "react-icons/si";

import IconDex from "../IconDex";
import IconGoogle from "../IconGoogle";
import IconPocketId from "../IconPocketId";
import classes from "./index.module.scss";

export type SignInButtonProps = {
  provider: string;
  onSignIn: () => void;
};

type Config = {
  name: string;
  Icon: ElementType;
};

const CONFIG: Record<string, Config> = {
  apple: { name: "Apple", Icon: SiApple },
  authelia: { name: "Authelia", Icon: SiAuthelia },
  authentik: { name: "Authentik", Icon: SiAuthentik },
  dex: { name: "dex", Icon: IconDex },
  facebook: { name: "Facebook", Icon: SiFacebook },
  github: { name: "GitHub", Icon: SiGithub },
  google: { name: "Google", Icon: IconGoogle },
  keycloak: { name: "Keycloak", Icon: SiKeycloak },
  okta: { name: "Okta", Icon: SiOkta },
  pocketid: { name: "Pocket ID", Icon: IconPocketId },
};

const FALLBACK: Config = { name: "", Icon: FaFingerprint };

export default function SignInButton({
  provider,
  onSignIn,
}: SignInButtonProps) {
  const { name, Icon } = CONFIG[provider] ?? { ...FALLBACK, name: provider };

  return (
    <button
      type="button"
      className={`${classes.SignInButton} ${classes[provider] ?? classes.any}`}
      onClick={onSignIn}
    >
      <Icon aria-hidden="true" />
      <span>Sign in with {name}</span>
    </button>
  );
}

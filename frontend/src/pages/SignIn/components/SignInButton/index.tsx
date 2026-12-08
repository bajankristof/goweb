import { Button, cn } from "@goweb/ui";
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

export type SignInButtonProps = {
  provider: string;
  onSignIn: () => void;
};

type Config = {
  name: string;
  Icon: ElementType;
  className?: string;
};

const CONFIG: Record<string, Config> = {
  apple: { name: "Apple", Icon: SiApple, className: "[&_svg]:mb-1" },
  authelia: {
    name: "Authelia",
    Icon: SiAuthelia,
    className: "[&_svg]:fill-[#3f51b4]",
  },
  authentik: {
    name: "Authentik",
    Icon: SiAuthentik,
    className: "[&_svg]:fill-[#fd4b2d]",
  },
  dex: { name: "dex", Icon: IconDex },
  facebook: {
    name: "Facebook",
    Icon: SiFacebook,
    className: "[&_svg]:fill-[#1877f2]",
  },
  github: { name: "GitHub", Icon: SiGithub },
  google: {
    name: "Google",
    Icon: IconGoogle,
    className: "font-['Google_Sans',Roboto,Arial,sans-serif]",
  },
  keycloak: { name: "Keycloak", Icon: SiKeycloak },
  okta: { name: "Okta", Icon: SiOkta, className: "[&_svg]:fill-[#007bbf]" },
  pocketid: { name: "Pocket ID", Icon: IconPocketId },
};

const FALLBACK: Config = { name: "", Icon: FaFingerprint };

export default function SignInButton({
  provider,
  onSignIn,
}: SignInButtonProps) {
  const { name, Icon, className } = CONFIG[provider] ?? {
    ...FALLBACK,
    name: provider,
  };

  return (
    <Button
      variant="outline"
      className={cn(
        "h-11 w-full gap-2 rounded-xl [&_svg]:size-5 [&_svg]:fill-current",
        className,
      )}
      onClick={onSignIn}
    >
      <Icon aria-hidden="true" />
      <span>Sign in with {name}</span>
    </Button>
  );
}

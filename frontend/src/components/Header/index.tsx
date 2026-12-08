import { Button, Menu } from "@goweb/ui";
import { FaUser } from "react-icons/fa6";
import { NavLink } from "react-router";

import useSignOut from "#hooks/useSignOut";

export default function Header() {
  const signOut = useSignOut();

  return (
    <header className="sticky top-0 z-40 p-3">
      <nav className="glass mx-auto flex max-w-7xl items-center gap-1 rounded-2xl bg-card px-3 py-2">
        <span className="mr-3 flex items-center gap-2 font-semibold tracking-tight">
          <span className="size-2.5 rounded-full bg-primary shadow-[0_0_12px] shadow-primary/60" />
          Goweb
        </span>
        <NavLink
          to="/"
          className="rounded-lg px-3 py-1.5 font-medium text-muted-foreground text-sm transition-colors hover:text-foreground aria-[current=page]:bg-accent aria-[current=page]:text-foreground"
        >
          Home
        </NavLink>
        <Menu.Root>
          <Menu.Trigger
            render={
              <Button
                variant="ghost"
                aria-label="Account menu"
                className="ml-auto size-9 rounded-full p-0"
              />
            }
          >
            <FaUser aria-hidden="true" />
          </Menu.Trigger>
          <Menu.Content>
            <Menu.Item
              onClick={() => signOut.mutate()}
              disabled={signOut.isPending}
            >
              Sign Out
            </Menu.Item>
          </Menu.Content>
        </Menu.Root>
      </nav>
    </header>
  );
}

import { Menu as BaseMenu } from "@base-ui/react/menu";

import { cn } from "./cn";

export type MenuContentProps = Omit<BaseMenu.Popup.Props, "className"> & {
  className?: string;
  align?: BaseMenu.Positioner.Props["align"];
  side?: BaseMenu.Positioner.Props["side"];
  sideOffset?: number;
};

function Content({
  className,
  align = "end",
  side = "bottom",
  sideOffset = 4,
  ...props
}: MenuContentProps) {
  return (
    <BaseMenu.Portal>
      <BaseMenu.Positioner
        className="z-50"
        align={align}
        side={side}
        sideOffset={sideOffset}
      >
        <BaseMenu.Popup
          className={cn(
            "glass min-w-44 origin-(--transform-origin) rounded-xl bg-popover p-1 text-popover-foreground outline-none transition-[opacity,scale] data-ending-style:scale-95 data-starting-style:scale-95 data-ending-style:opacity-0 data-starting-style:opacity-0",
            className,
          )}
          {...props}
        />
      </BaseMenu.Positioner>
    </BaseMenu.Portal>
  );
}

export type MenuItemProps = Omit<BaseMenu.Item.Props, "className"> & {
  className?: string;
};

function Item({ className, ...props }: MenuItemProps) {
  return (
    <BaseMenu.Item
      className={cn(
        "flex select-none items-center gap-2 rounded-lg px-2.5 py-1.5 text-sm outline-none data-disabled:opacity-50 data-highlighted:bg-accent data-highlighted:text-accent-foreground",
        className,
      )}
      {...props}
    />
  );
}

export const Menu = {
  Root: BaseMenu.Root,
  Trigger: BaseMenu.Trigger,
  Content,
  Item,
};

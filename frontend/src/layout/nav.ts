import type { SVGProps } from "react";
import { IconChannels, IconDashboard, IconKey, IconMerchants, IconRouting, IconTransactions, IconUsers } from "../components/icons";

export interface NavItem {
  to: string;
  key: string;
  icon: (p: SVGProps<SVGSVGElement>) => JSX.Element;
  end?: boolean;
}

export interface NavSection {
  labelKey: string;
  items: NavItem[];
}

// Single source of truth for navigation: Sidebar renders it grouped, App
// flattens it to resolve the Header's current-page name from the route.
export const NAV_SECTIONS: NavSection[] = [
  { labelKey: "navOverview", items: [{ to: "/", key: "dashboard", icon: IconDashboard, end: true }] },
  {
    labelKey: "navBusiness",
    items: [
      { to: "/merchants", key: "merchants", icon: IconMerchants },
      { to: "/api-keys", key: "apiKeys", icon: IconKey },
    ],
  },
  {
    labelKey: "navRouting",
    items: [
      { to: "/channels", key: "channels", icon: IconChannels },
      { to: "/routing-rules", key: "routingRules", icon: IconRouting },
    ],
  },
  { labelKey: "navOperations", items: [{ to: "/transactions", key: "transactions", icon: IconTransactions }] },
  {
    labelKey: "navAdministration",
    items: [
      { to: "/users", key: "adminUsersNav", icon: IconUsers },
      { to: "/admin-keys", key: "adminKeysNav", icon: IconKey },
    ],
  },
];

export const NAV_ITEMS: NavItem[] = NAV_SECTIONS.flatMap((s) => s.items);

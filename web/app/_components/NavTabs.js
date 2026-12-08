"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import styles from "./NavTabs.module.css";

const TABS = [
  { label: "Friends", href: "/friends" },
  { label: "Messages", href: "/chat" },
  { label: "Servers", href: "/servers", isDisabled: true },
];

export default function NavTabs() {
  const pathname = usePathname();

  return (
    <nav aria-label="Main">
      <ul className={styles.tabs}>
        {TABS.map((tab) => (
          <li key={tab.href}>
            <Tab
              label={tab.label}
              href={tab.href}
              isDisabled={tab.isDisabled}
              isActive={pathname === tab.href}
            />
          </li>
        ))}
      </ul>
    </nav>
  );
}

function Tab({ label, href, isDisabled = false, isActive = false }) {
  if (isDisabled) {
    return (
      <span className={`${styles.tab} ${styles.disabled}`} aria-disabled="true">
        {label}
      </span>
    );
  }

  return (
    <Link href={href} className={styles.tab} aria-current={isActive ? "page" : undefined}>
      {label}
    </Link>
  );
}
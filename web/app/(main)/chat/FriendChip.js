import Link from "next/link";
import Avatar from "@/app/_components/Avatar";
import UnreadBadge from "@/app/_components/UnreadBadge";
import styles from "./FriendChip.module.css";

export default function FriendChip({ username, name, isOnline, unreadCount }) {
  const chipClassName = isOnline ? styles.chip : `${styles.chip} ${styles.offline}`;

  return (
    <Link href={`/chat?u=${username}`} className={chipClassName}>
      <Avatar size="tiny" />
      <span className={styles.name}>{name}</span>
      <UnreadBadge count={unreadCount} />
    </Link>
  );
}

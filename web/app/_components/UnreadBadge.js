import styles from "./UnreadBadge.module.css";

export default function UnreadBadge({ count }) {
  if (count <= 0) {
    return null;
  }

  return (
    <span className={styles.badge} aria-label={`${count} unread messages`}>
      {count}
    </span>
  );
}

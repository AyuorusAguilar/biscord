import Avatar from "./Avatar";
import UnreadBadge from "./UnreadBadge";
import styles from "./FriendCard.module.css";

export default function FriendCard({ name, status, isOnline = false, unreadCount = 0 }) {
  const statusText = isOnline ? status : "Offline";
  const cardClassName = isOnline ? styles.card : `${styles.card} ${styles.offline}`;

  return (
    <article className={cardClassName}>
      <Avatar />
      <div className={styles.info}>
        <h3 className={styles.name}>{name}</h3>
        <p className={styles.status}>{statusText}</p>
      </div>
      <UnreadBadge count={unreadCount} />
    </article>
  );
}

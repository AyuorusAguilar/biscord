import Avatar from "./Avatar";
import Button from "./Button";
import styles from "./FriendRequestCard.module.css";

export default function FriendRequestCard({ name, username }) {
  return (
    <article className={styles.card}>
      <Avatar />
      <div className={styles.info}>
        <h3 className={styles.name}>{name}</h3>
        <p className={styles.message}>@{username} wants to be your friend</p>
        <div className={styles.actions}>
          <Button size="small">Accept</Button>
          <Button size="small" variant="secondary">
            Decline
          </Button>
        </div>
      </div>
    </article>
  );
}
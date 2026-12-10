import Avatar from "./Avatar";
import styles from "./UserCard.module.css";

export default function UserCard({ name, status }) {
  return (
    <div className={styles.card}>
      <Avatar />
      <div className={styles.info}>
        <p className={styles.name}>{name}</p>
        <p className={styles.status}>{status}</p>
      </div>
    </div>
  );
}